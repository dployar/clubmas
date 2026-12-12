package merchant

import (
	"encoding/json"
	"net/http"

	"go.laravel.com/auth"
	"go.laravel.com/db"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/models"
	"app/policies"
	"app/services"
	"app/services/avatars"
	"app/services/merchants"
	"app/services/tenancy"
)

type MerchantProfileForm struct {
	Name         string      `json:"name"`
	Description  string      `json:"description"`
	ContactPhone string      `json:"contact_phone"`
	ContactEmail string      `json:"contact_email"`
	Logo         *web.Upload `json:"logo"`
}

func (f *MerchantProfileForm) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Name, rule.Required, rule.Max(255)),
		rule.Field(&f.Description, rule.Required),
		rule.Field(&f.ContactEmail, rule.Email, rule.Max(255)),
		rule.Field(&f.ContactPhone, rule.Max(40)),
		rule.Field(&f.Logo, rule.Image, rule.Max(2048)),
	)
}

type MerchantBranchForm struct {
	Name           string `json:"name"`
	Address        string `json:"address"`
	City           string `json:"city"`
	WeeklySchedule string `json:"weekly_schedule"`
}

func (f *MerchantBranchForm) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Name, rule.Required, rule.Max(255)),
		rule.Field(&f.Address, rule.Required, rule.Max(255)),
		rule.Field(&f.City, rule.Required, rule.Max(255)),
	)
}

type MerchantOperatorForm struct {
	Email string `json:"email" transform:"lowercase"`
	Role  string `json:"role"`
}

func (f *MerchantOperatorForm) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Email, rule.Required, rule.Email),
		rule.Field(&f.Role, rule.Required, rule.In("merchant_admin", "merchant_operator")),
	)
}

// ProfileShow muestra el perfil y operadores del comercio.
func ProfileShow(r *web.Request) *web.Response {
	merchant, response := merchantForProfile(r)
	if response != nil {
		return response
	}

	operators, err := model.Query[models.UserRole]().WhereEq("merchant_id", merchant.ID).With("user", "role").Get(r)
	if err != nil {
		return web.Fail(err)
	}

	return renderWithCapabilities(r, "Merchant/Profile", merchant, inertia.Props{
		"merchant":  merchant,
		"operators": operators,
		"avatar": services.From(r).Avatars().Build(avatars.Target{
			Kind: avatars.KindMerchant,
			ID:   merchant.ID,
			Name: merchant.Name,
		}, avatars.PublicIDOf(merchant.AvatarPublicID)),
	})
}

// BranchesIndex muestra las sucursales del comercio.
func BranchesIndex(r *web.Request) *web.Response {
	merchant, response := merchantForProfile(r)
	if response != nil {
		return response
	}

	branches, err := model.Query[models.MerchantBranch]().WhereEq("merchant_id", merchant.ID).OrderBy("name").Get(r)
	if err != nil {
		return web.Fail(err)
	}

	return renderWithCapabilities(r, "Merchant/Branches", merchant, inertia.Props{
		"merchant": merchant,
		"branches": branches,
	})
}

// ProfileUpdate guarda los datos comerciales del comercio.
func ProfileUpdate(r *web.Request) *web.Response {
	merchant, response := merchantForProfile(r)
	if response != nil {
		return response
	}

	form, err := r.Validate[MerchantProfileForm]()
	if err != nil {
		return web.Fail(err)
	}

	values := db.Values{
		"name":          form.Name,
		"description":   form.Description,
		"contact_phone": optional(form.ContactPhone),
		"contact_email": optional(form.ContactEmail),
	}
	logo, err := merchants.StoreLogo(r, form.Logo)
	if err != nil {
		return web.Fail(err)
	}
	if logo != "" {
		values["logo_path"] = logo
	}

	if err := model.Update(r, merchant, values); err != nil {
		return web.Fail(err)
	}

	r.Session().Flash("status", "Perfil del comercio actualizado.")
	return web.RedirectRoute("merchant.profile")
}

// BranchesStore agrega una sucursal al comercio.
func BranchesStore(r *web.Request) *web.Response {
	merchant, response := merchantForProfile(r)
	if response != nil {
		return response
	}

	form, err := r.Validate[MerchantBranchForm]()
	if err != nil {
		return web.Fail(err)
	}

	schedule, err := scheduleJSON(form.WeeklySchedule)
	if err != nil {
		return web.Invalid("weekly_schedule", "El horario debe ser un objeto JSON válido.")
	}

	branch := models.MerchantBranch{
		MerchantID:     merchant.ID,
		Name:           form.Name,
		Address:        form.Address,
		City:           form.City,
		WeeklySchedule: schedule,
	}
	if err := model.Create(r, &branch); err != nil {
		return web.Fail(err)
	}

	r.Session().Flash("status", "Sucursal agregada.")
	return web.RedirectRoute("merchant.profile")
}

// BranchesUpdate actualiza una sucursal propia.
func BranchesUpdate(r *web.Request) *web.Response {
	merchant, response := merchantForProfile(r)
	if response != nil {
		return response
	}

	branch, response := branchOfMerchant(r, merchant)
	if response != nil {
		return response
	}

	form, err := r.Validate[MerchantBranchForm]()
	if err != nil {
		return web.Fail(err)
	}

	schedule, err := scheduleJSON(form.WeeklySchedule)
	if err != nil {
		return web.Invalid("weekly_schedule", "El horario debe ser un objeto JSON válido.")
	}

	if err := model.Update(r, &branch, db.Values{
		"name":            form.Name,
		"address":         form.Address,
		"city":            form.City,
		"weekly_schedule": schedule,
	}); err != nil {
		return web.Fail(err)
	}

	r.Session().Flash("status", "Sucursal actualizada.")
	return web.RedirectRoute("merchant.profile")
}

// BranchesDestroy elimina una sucursal del comercio.
func BranchesDestroy(r *web.Request) *web.Response {
	merchant, response := merchantForProfile(r)
	if response != nil {
		return response
	}

	branch, response := branchOfMerchant(r, merchant)
	if response != nil {
		return response
	}

	if err := model.Delete(r, &branch); err != nil {
		return web.Fail(err)
	}

	r.Session().Flash("status", "Sucursal eliminada.")
	return web.RedirectRoute("merchant.profile")
}

// OperatorsStore asigna un operador existente al comercio.
func OperatorsStore(r *web.Request) *web.Response {
	merchant, response := merchantForProfile(r)
	if response != nil {
		return response
	}

	form, err := r.Validate[MerchantOperatorForm]()
	if err != nil {
		return web.Fail(err)
	}

	user, err := model.Query[models.User]().WhereEq("email", form.Email).First(r)
	if db.IsNotFound(err) {
		return web.Invalid("email", "No existe una cuenta con ese correo.")
	}
	if err != nil {
		return web.Fail(err)
	}

	role, err := model.Query[models.Role]().WhereEq("name", form.Role).First(r)
	if err != nil {
		return web.Fail(err)
	}

	exists, err := model.Query[models.UserRole]().
		WhereEq("user_id", user.ID).
		WhereEq("merchant_id", merchant.ID).
		Exists(r)
	if err != nil {
		return web.Fail(err)
	}
	if exists {
		return web.Invalid("email", "La persona ya tiene un rol en este comercio.")
	}

	merchantID := merchant.ID
	if err := model.Create(r, &models.UserRole{UserID: user.ID, RoleID: role.ID, MerchantID: &merchantID}); err != nil {
		return web.Fail(err)
	}

	r.Session().Flash("status", "Operador asignado.")
	return web.RedirectRoute("merchant.profile")
}

// OperatorsDestroy quita un rol del comercio.
func OperatorsDestroy(r *web.Request) *web.Response {
	merchant, response := merchantForProfile(r)
	if response != nil {
		return response
	}

	userRole, err := model.FromRoute[models.UserRole](r, "operator")
	if err != nil {
		return web.Fail(err)
	}
	if userRole.MerchantID == nil || *userRole.MerchantID != merchant.ID {
		return web.Abort(http.StatusNotFound)
	}

	if err := model.Delete(r, &userRole); err != nil {
		return web.Fail(err)
	}

	r.Session().Flash("status", "Rol eliminado.")
	return web.RedirectRoute("merchant.profile")
}

func merchantForProfile(r *web.Request) (*models.Merchant, *web.Response) {
	merchant, err := tenancy.CurrentMerchant(r, models.CurrentUser(r))
	if err != nil {
		return nil, web.Fail(err)
	}

	if err := auth.Authorize(r, policies.ManageMerchantProfile(merchant)); err != nil {
		return nil, web.Fail(err)
	}

	return merchant, nil
}

func branchOfMerchant(r *web.Request, merchant *models.Merchant) (models.MerchantBranch, *web.Response) {
	branch, err := model.FromRoute[models.MerchantBranch](r, "branch")
	if err != nil {
		return models.MerchantBranch{}, web.Fail(err)
	}
	if branch.MerchantID != merchant.ID {
		return models.MerchantBranch{}, web.Abort(http.StatusNotFound)
	}

	return branch, nil
}

func scheduleJSON(raw string) (models.JSON, error) {
	if raw == "" {
		return models.JSON{}, nil
	}

	schedule := models.JSON{}
	if err := json.Unmarshal([]byte(raw), &schedule); err != nil {
		return nil, err
	}

	return schedule, nil
}

func optional(value string) *string {
	if value == "" {
		return nil
	}

	return &value
}
