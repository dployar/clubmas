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
	Category     int64  `json:"categoria"`
	Merchant     int64  `json:"comercio"`
	City         string `json:"ciudad"`
	Type         string `json:"tipo"`
	Availability string `json:"disponibilidad"`
}

// NewFilters valida los parámetros recibidos contra las listas permitidas.
func NewFilters(values url.Values) (Filters, error) {
	filters := Filters{
		Query:        strings.TrimSpace(values.Get("q")),
		City:         strings.TrimSpace(values.Get("ciudad")),
		Type:         values.Get("tipo"),
		Availability: values.Get("disponibilidad"),
	}

	if !allowedTypes[filters.Type] && filters.Type != "" {
		return Filters{}, ErrInvalidFilter
	}
	if !allowedAvailability[filters.Availability] {
		return Filters{}, ErrInvalidFilter
	}

	category, err := optionalID(values.Get("categoria"))
	if err != nil {
		return Filters{}, err
	}
	merchant, err := optionalID(values.Get("comercio"))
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
			return []models.Benefit{}, nil
		}

		query = query.WhereIn("id", benefitIDs)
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

	return query.Get(ctx)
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
