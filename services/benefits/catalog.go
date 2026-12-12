package benefits

import (
	"context"
	"errors"
	"net/url"
	"strconv"
	"strings"
	"time"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/pagination"

	"app/models"
)

// ErrInvalidFilter indica un filtro con un valor no permitido.
var ErrInvalidFilter = errors.New("filtro del catálogo no válido")

var allowedTypes = map[string]bool{
	models.BenefitPercentage:     true,
	models.BenefitFixedAmount:    true,
	models.BenefitPreferredPrice: true,
	models.BenefitPromotion:      true,
	models.BenefitFree:           true,
	models.BenefitCourtesy:       true,
}

var allowedAvailability = map[string]bool{
	"":            true,
	"disponibles": true,
	"con_stock":   true,
}

// Filters agrupa los criterios de búsqueda del catálogo.
type Filters struct {
	Query        string `json:"q"`
	Category     int64  `json:"category"`
	Merchant     int64  `json:"merchant"`
	City         string `json:"city"`
	Type         string `json:"type"`
	Availability string `json:"availability"`
}

// NewFilters valida los parámetros recibidos contra las listas permitidas.
func NewFilters(values url.Values) (Filters, error) {
	filters := Filters{
		Query:        strings.TrimSpace(values.Get("q")),
		City:         strings.TrimSpace(values.Get("city")),
		Type:         values.Get("type"),
		Availability: values.Get("availability"),
	}

	if !allowedTypes[filters.Type] && filters.Type != "" {
		return Filters{}, ErrInvalidFilter
	}
	if !allowedAvailability[filters.Availability] {
		return Filters{}, ErrInvalidFilter
	}

	category, err := optionalID(values.Get("category"))
	if err != nil {
		return Filters{}, err
	}
	merchant, err := optionalID(values.Get("merchant"))
	if err != nil {
		return Filters{}, err
	}

	filters.Category = category
	filters.Merchant = merchant

	return filters, nil
}

// Search devuelve solo los beneficios publicados, vigentes y visibles que
// cumplen todos los filtros indicados.
func Search(ctx context.Context, filters Filters) ([]models.Benefit, error) {
	query, err := Query(ctx, filters)
	if err != nil {
		return nil, err
	}

	return query.Get(ctx)
}

// Page devuelve una página estable del catálogo.
func Page(ctx context.Context, filters Filters, cursor string, size int) ([]models.Benefit, *pagination.CursorPaginator[int64], error) {
	query, err := Query(ctx, filters)
	if err != nil {
		return nil, nil, err
	}

	idsQuery := query.Select("id").OrderByDesc("id")

	page := pagination.Page{Size: size}
	if parsed, parseErr := pagination.ParseCursor(cursor); parseErr == nil && !parsed.IsZero() {
		page.Cursor = parsed
	}

	rowPage, err := idsQuery.CursorPaginate[int64](ctx, page)
	if err != nil {
		return nil, nil, err
	}
	if len(rowPage.Items()) == 0 {
		return []models.Benefit{}, rowPage, nil
	}

	loaded, err := model.Query[models.Benefit]().
		WhereIn("id", rowPage.Items()).
		With("merchant", "category").
		Get(ctx)
	if err != nil {
		return nil, nil, err
	}

	byID := make(map[int64]models.Benefit, len(loaded))
	for _, benefit := range loaded {
		byID[benefit.ID] = benefit
	}

	ordered := make([]models.Benefit, 0, len(rowPage.Items()))
	for _, id := range rowPage.Items() {
		if benefit, ok := byID[id]; ok {
			ordered = append(ordered, benefit)
		}
	}

	return ordered, rowPage, nil
}

// Query arma la consulta del catálogo con todos los filtros aplicados.
func Query(ctx context.Context, filters Filters) (*model.Builder[models.Benefit], error) {
	now := date.Now(ctx)

	query := model.Query[models.Benefit]().
		WhereEq("status", models.BenefitPublished).
		Where("starts_at", "<=", now).
		Where("ends_at", ">", now).
		WhereHas("merchant", func(merchant *model.Builder[models.Merchant]) *model.Builder[models.Merchant] {
			return merchant.WhereEq("status", models.MerchantActive)
		}).
		With("merchant", "category").
		OrderByDesc("is_featured").
		OrderByDesc("created_at")

	if filters.Type != "" {
		query = query.WhereEq("type", filters.Type)
	}
	if filters.Category > 0 {
		query = query.WhereEq("category_id", filters.Category)
	}
	if filters.Merchant > 0 {
		query = query.WhereEq("merchant_id", filters.Merchant)
	}
	if filters.City != "" {
		branchIDs, err := db.Table("merchant_branches").WhereEq("city", filters.City).Pluck[int64](ctx, "id")
		if err != nil {
			return nil, err
		}

		benefitIDs, err := db.Table("benefit_branch").WhereIn("branch_id", branchIDs).Pluck[int64](ctx, "benefit_id")
		if err != nil {
			return nil, err
		}
		if len(benefitIDs) == 0 {
			query = query.WhereEq("id", int64(0))
		} else {
			query = query.WhereIn("id", benefitIDs)
		}
	}
	if filters.Query != "" {
		pattern := "%" + filters.Query + "%"
		query = query.WhereGroup(func(group *model.Builder[models.Benefit]) *model.Builder[models.Benefit] {
			return group.
				WhereLike("title", pattern, false).
				OrWhereHas("merchant", func(merchant *model.Builder[models.Merchant]) *model.Builder[models.Merchant] {
					return merchant.WhereLike("name", pattern, false)
				})
		})
	}
	if filters.Availability == "con_stock" {
		query = query.WhereGroup(func(group *model.Builder[models.Benefit]) *model.Builder[models.Benefit] {
			return group.WhereNull("stock").OrWhere("stock", ">", 0)
		})
	}

	return query, nil
}

// Visible indica si un beneficio puede mostrarse como disponible ahora.
func Visible(benefit *models.Benefit, merchantActive bool, now time.Time) bool {
	return !benefit.StartsAt.After(now) && benefit.IsAvailable(merchantActive, now)
}

func optionalID(raw string) (int64, error) {
	raw = strings.TrimSpace(raw)
	if raw == "" {
		return 0, nil
	}

	id, err := strconv.ParseInt(raw, 10, 64)
	if err != nil || id <= 0 {
		return 0, ErrInvalidFilter
	}

	return id, nil
}
