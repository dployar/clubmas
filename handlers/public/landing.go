package public

import (
	"fmt"
	"net/http"
	"os"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/head"
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/models"
	"app/services"
	"app/services/avatars"
	"app/services/benefits"
	"app/services/site"
)

type CategoryCard struct {
	Category models.Category
	Benefits int
}

type LandingData struct {
	PlatformURL      string
	Settings         site.Landing
	Categories       []CategoryCard
	Featured         *models.Benefit
	Merchants        []models.Merchant
	Status           string
	LeadKind         string
	Pricing          site.Pricing
	TurnstileSiteKey string
}

// Home renderiza la landing pública.
func Home(r *web.Request) *web.Response {
	settings, err := site.LoadLanding(r)
	if err != nil {
		return web.Fail(err)
	}

	applyHead(r, "/", settings)
	head.Merge(r, head.Head{Schemas: []head.Schema{site.SoftwareApplicationSchema(site.OfficialURL)}})

	categories, err := availableCategories(r)
	if err != nil {
		return web.Fail(err)
	}

	featured, err := featuredBenefit(r, settings)
	if err != nil {
		return web.Fail(err)
	}

	merchants, err := model.Query[models.Merchant]().
		WhereEq("status", models.MerchantActive).
		OrderBy("name").
		Limit(6).
		Get(r)
	if err != nil {
		return web.Fail(err)
	}

	status := ""
	if value, ok := r.Session().Get("status").(string); ok {
		status = value
	}
	leadKind := ""
	if value, ok := r.Session().Get("lead_kind").(string); ok {
		leadKind = value
	}

	return web.View("public.home", LandingData{
		PlatformURL:      platformBase(r),
		Settings:         settings,
		Categories:       categories,
		Featured:         featured,
		Merchants:        merchants,
		Status:           status,
		LeadKind:         leadKind,
		Pricing:          site.CommercialPricing(),
		TurnstileSiteKey: os.Getenv("TURNSTILE_SITE_KEY"),
	})
}

// MerchantShow renderiza la página pública de un comercio.
func MerchantShow(r *web.Request) *web.Response {
	merchant, err := model.FromRoute[models.Merchant](r, "merchant")
	if err != nil {
		return web.Fail(err)
	}
	if !merchant.IsActive() {
		return web.Abort(http.StatusNotFound)
	}

	head.Merge(r, head.Head{
		Title:       merchant.Name,
		Canonical:   head.CanonicalURL(fmt.Sprintf("%s/merchants/%d", site.OfficialURL, merchant.ID)),
		Description: merchant.Description,
		Type:        "website",
	})

	branches, err := model.Query[models.MerchantBranch]().WhereEq("merchant_id", merchant.ID).OrderBy("name").Get(r)
	if err != nil {
		return web.Fail(err)
	}

	available, err := visibleBenefits(r).WhereEq("merchant_id", merchant.ID).Get(r)
	if err != nil {
		return web.Fail(err)
	}

	return web.View("public.merchant", struct {
		PlatformURL string
		Merchant    models.Merchant
		Branches    []models.MerchantBranch
		Benefits    []models.Benefit
		Avatar      avatars.Avatar
	}{
		platformBase(r),
		merchant,
		branches,
		available,
		services.From(r).Avatars().Build(avatars.Target{
			Kind: avatars.KindMerchant,
			ID:   merchant.ID,
			Name: merchant.Name,
		}, avatars.PublicIDOf(merchant.AvatarPublicID)),
	})
}

// BenefitShow renderiza la página pública de un beneficio.
func BenefitShow(r *web.Request) *web.Response {
	benefit, err := model.FromRoute[models.Benefit](r, "benefit")
	if err != nil {
		return web.Fail(err)
	}

	benefit, err = model.Query[models.Benefit]().
		WhereEq("id", benefit.ID).
		With("merchant", "category").
		First(r)
	if err != nil {
		return web.Fail(err)
	}

	merchantActive := benefit.Merchant != nil && benefit.Merchant.IsActive()
	if !benefits.Visible(&benefit, merchantActive, date.Now(r)) {
		return web.Abort(http.StatusNotFound)
	}

	head.Merge(r, head.Head{
		Title:       benefit.Title,
		Canonical:   head.CanonicalURL(fmt.Sprintf("%s/benefits/%d", site.OfficialURL, benefit.ID)),
		Description: benefit.Description,
		Type:        "article",
	})

	links, err := model.Query[models.BenefitBranch]().WhereEq("benefit_id", benefit.ID).With("branch").Get(r)
	if err != nil {
		return web.Fail(err)
	}

	branches := make([]models.MerchantBranch, 0, len(links))
	for _, link := range links {
		if link.Branch != nil {
			branches = append(branches, *link.Branch)
		}
	}

	return web.View("public.benefit", struct {
		PlatformURL string
		Benefit     models.Benefit
		Branches    []models.MerchantBranch
	}{platformBase(r), benefit, branches})
}

func availableCategories(r *web.Request) ([]CategoryCard, error) {
	categories, err := model.Query[models.Category]().OrderBy("sort_order").Get(r)
	if err != nil {
		return nil, err
	}

	type categoryCount struct {
		CategoryID int64 `json:"category_id"`
		Total      int   `json:"total"`
	}

	counts, err := visibleBenefits(r).
		Select("category_id").
		SelectRaw("count(*) as total").
		GroupBy("category_id").
		Get[categoryCount](r)
	if err != nil {
		return nil, err
	}

	benefitsByCategory := make(map[int64]int, len(counts))
	for _, count := range counts {
		benefitsByCategory[count.CategoryID] = count.Total
	}

	cards := make([]CategoryCard, 0, len(categories))
	for _, category := range categories {
		count := benefitsByCategory[category.ID]
		if count == 0 {
			continue
		}

		cards = append(cards, CategoryCard{Category: category, Benefits: count})
	}

	return cards, nil
}

func featuredBenefit(r *web.Request, settings site.Landing) (*models.Benefit, error) {
	if settings.FeaturedBenefitID == 0 {
		return nil, nil
	}

	benefit, err := visibleBenefits(r).
		WhereEq("id", settings.FeaturedBenefitID).
		With("merchant", "category").
		First(r)
	if err != nil {
		if db.IsNotFound(err) {
			return nil, nil
		}
		return nil, err
	}

	return &benefit, nil
}

func visibleBenefits(r *web.Request) *model.Builder[models.Benefit] {
	now := date.Now(r)

	return model.Query[models.Benefit]().
		WhereEq("status", models.BenefitPublished).
		Where("starts_at", "<=", now).
		Where("ends_at", ">", now).
		WhereHas("merchant", func(merchant *model.Builder[models.Merchant]) *model.Builder[models.Merchant] {
			return merchant.WhereEq("status", models.MerchantActive)
		})
}
