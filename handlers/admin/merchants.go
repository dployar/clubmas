package admin

import (
	"strings"

	"go.laravel.com/db"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/models"
	"app/services"
	"app/services/avatars"
	"app/services/merchants"
	pagehelpers "app/services/pagination"
	"app/services/tenancy"
)

type MerchantForm struct {
	Name         string      `json:"name"`
	Slug         string      `json:"slug" transform:"lowercase"`
	Description  string      `json:"description"`
	ContactPhone string      `json:"contact_phone"`
	ContactEmail string      `json:"contact_email"`
	Status       string      `json:"status"`
	Logo         *web.Upload `json:"logo"`
}

func (f *MerchantForm) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Name, rule.Required, rule.Max(255)),
		rule.Field(&f.Slug, rule.Required, rule.AlphaDash, rule.Max(255)),
		rule.Field(&f.Description, rule.Required),
		rule.Field(&f.ContactEmail, rule.Email),
		rule.Field(&f.Status, rule.In(models.MerchantActive, models.MerchantInactive)),
		rule.Field(&f.Logo, rule.Image, rule.Max(2048)),
	)
}

func MerchantsIndex(r *web.Request) *web.Response {
	page := pagehelpers.Page(r, 0, r.URL.Query().Get("cursor"))

	rowPage, err := model.Query[models.Merchant]().
		Select("id", "name").
		OrderBy("name").
		OrderBy("id").
		CursorPaginate[pagehelpers.IDRow](r, page)
	if err != nil {
		return web.Fail(err)
	}

	ids := make([]int64, 0, len(rowPage.Items()))
	for _, row := range rowPage.Items() {
		ids = append(ids, row.ID)
	}

	merchants := []models.Merchant{}
	if len(ids) > 0 {
		loaded, err := model.Query[models.Merchant]().WhereIn("id", ids).Get(r)
		if err != nil {
			return web.Fail(err)
		}
		byID := make(map[int64]models.Merchant, len(loaded))
		for _, merchant := range loaded {
			byID[merchant.ID] = merchant
		}
		for _, id := range ids {
			if merchant, ok := byID[id]; ok {
				merchants = append(merchants, merchant)
			}
		}
	}

	return inertia.Render("Admin/Merchants/Index", inertia.Props{
		"merchants":       merchants,
		"next_cursor":     pagehelpers.CursorOf(rowPage.NextCursor()),
		"previous_cursor": pagehelpers.CursorOf(rowPage.PreviousCursor()),
		"per_page":        rowPage.PerPage(),
	})
}

func MerchantsCreate(r *web.Request) *web.Response {
	return inertia.Render("Admin/Merchants/Form", inertia.Props{"merchant": nil})
}

func MerchantsStore(r *web.Request) *web.Response {
	form, err := r.Validate[MerchantForm]()
	if err != nil {
		return web.Fail(err)
	}

	if taken, err := merchantSlugTaken(r, form.Slug, 0); err != nil {
		return web.Fail(err)
	} else if taken {
		return web.Invalid("slug", "Ya existe un comercio con ese slug.")
	}

	logo, err := merchants.StoreLogo(r, form.Logo)
	if err != nil {
		return web.Fail(err)
	}

	merchant := models.Merchant{
		Name:         form.Name,
		Slug:         form.Slug,
		Description:  form.Description,
		ContactPhone: optional(form.ContactPhone),
		ContactEmail: optional(form.ContactEmail),
		Status:       statusOrDefault(form.Status),
	}
	if logo != "" {
		merchant.LogoPath = &logo
	}
	if err := model.Create(r, &merchant); err != nil {
		return web.Fail(err)
	}

	if err := audit(r, "merchant.created", "merchant", merchant.ID, map[string]any{"slug": merchant.Slug}); err != nil {
		return web.Fail(err)
	}

	return web.RedirectRoute("admin.merchants.show", "merchant", merchant.ID)
}

func MerchantsShow(r *web.Request) *web.Response {
	merchant, err := model.FromRoute[models.Merchant](r, "merchant")
	if err != nil {
		return web.Fail(err)
	}

	branches, err := model.Query[models.MerchantBranch]().WhereEq("merchant_id", merchant.ID).OrderBy("name").Get(r)
	if err != nil {
		return web.Fail(err)
	}

	roles, err := model.Query[models.UserRole]().WhereEq("merchant_id", merchant.ID).With("user", "role").Get(r)
	if err != nil {
		return web.Fail(err)
	}

	assigned := make([]inertia.Props, 0, len(roles))
	for _, userRole := range roles {
		if userRole.User == nil || userRole.Role == nil {
			continue
		}

		assigned = append(assigned, inertia.Props{
			"user_id": userRole.User.ID,
			"name":    userRole.User.Name,
			"email":   userRole.User.Email,
			"role":    userRole.Role.Name,
		})
	}

	return inertia.Render("Admin/Merchants/Show", inertia.Props{
		"merchant": merchant,
		"branches": branches,
		"users":    assigned,
		"avatar": services.From(r).Avatars().Build(avatars.Target{
			Kind: avatars.KindMerchant,
			ID:   merchant.ID,
			Name: merchant.Name,
		}, avatars.PublicIDOf(merchant.AvatarPublicID)),
	})
}

func MerchantsEdit(r *web.Request) *web.Response {
	merchant, err := model.FromRoute[models.Merchant](r, "merchant")
	if err != nil {
		return web.Fail(err)
	}

	return inertia.Render("Admin/Merchants/Form", inertia.Props{"merchant": merchant})
}

func MerchantsUpdate(r *web.Request) *web.Response {
	merchant, err := model.FromRoute[models.Merchant](r, "merchant")
	if err != nil {
		return web.Fail(err)
	}

	form, err := r.Validate[MerchantForm]()
	if err != nil {
		return web.Fail(err)
	}

	if taken, err := merchantSlugTaken(r, form.Slug, merchant.ID); err != nil {
		return web.Fail(err)
	} else if taken {
		return web.Invalid("slug", "Ya existe un comercio con ese slug.")
	}

	values := db.Values{
		"name":          form.Name,
		"slug":          form.Slug,
		"description":   form.Description,
		"contact_phone": form.ContactPhone,
		"contact_email": form.ContactEmail,
		"status":        statusOrDefault(form.Status),
	}

	logo, err := merchants.StoreLogo(r, form.Logo)
	if err != nil {
		return web.Fail(err)
	}
	if logo != "" {
		values["logo_path"] = logo
	}

	if err := model.Update(r, &merchant, values); err != nil {
		return web.Fail(err)
	}

	if err := audit(r, "merchant.updated", "merchant", merchant.ID, map[string]any{"slug": merchant.Slug}); err != nil {
		return web.Fail(err)
	}

	return web.RedirectRoute("admin.merchants.show", "merchant", merchant.ID)
}

func merchantSlugTaken(r *web.Request, slug string, exceptID int64) (bool, error) {
	query := model.Query[models.Merchant]().WhereEq("slug", slug)
	if exceptID > 0 {
		query = query.Where("id", "<>", exceptID)
	}

	_, err := query.First(r)
	if db.IsNotFound(err) {
		return false, nil
	}
	if err != nil {
		return false, err
	}

	return true, nil
}

func audit(r *web.Request, action, kind string, id int64, details map[string]any) error {
	user := models.CurrentUser(r)

	return tenancy.Write(r, &user.ID, action, kind, id, details, r.IP())
}

func optional(value string) *string {
	if strings.TrimSpace(value) == "" {
		return nil
	}

	return &value
}

func statusOrDefault(status string) string {
	if status == "" {
		return models.MerchantActive
	}

	return status
}
