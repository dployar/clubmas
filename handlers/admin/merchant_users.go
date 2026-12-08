package admin

import (
	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/models"
)

type MerchantUserForm struct {
	Email string `json:"email" transform:"lowercase"`
	Role  string `json:"role"`
}

func (f *MerchantUserForm) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Email, rule.Required, rule.Email),
		rule.Field(&f.Role, rule.Required, rule.In("merchant_admin", "merchant_operator")),
	)
}

func MerchantUsersStore(r *web.Request) *web.Response {
	merchant, err := model.FromRoute[models.Merchant](r, "merchant")
	if err != nil {
		return web.Fail(err)
	}

	form, err := r.Validate[MerchantUserForm]()
	if err != nil {
		return web.Fail(err)
	}

	user, err := model.Query[models.User]().WhereEq("email", form.Email).First(r)
	if db.IsNotFound(err) {
		return web.Invalid("email", "No existe un usuario con ese correo.")
	}
	if err != nil {
		return web.Fail(err)
	}

	role, err := model.Query[models.Role]().WhereEq("name", form.Role).First(r)
	if db.IsNotFound(err) {
		return web.Invalid("role", "El rol no existe.")
	}
	if err != nil {
		return web.Fail(err)
	}

	_, err = db.Table("user_roles").
		WhereEq("user_id", user.ID).
		WhereEq("role_id", role.ID).
		WhereEq("merchant_id", merchant.ID).
		First[models.UserRole](r)
	if err == nil {
		return web.Invalid("email", "Ese usuario ya tiene ese rol en el comercio.")
	}
	if !db.IsNotFound(err) {
		return web.Fail(err)
	}

	if err := model.Create(r, &models.UserRole{
		UserID:     user.ID,
		RoleID:     role.ID,
		MerchantID: &merchant.ID,
	}); err != nil {
		return web.Fail(err)
	}

	if err := audit(r, "merchant_user.assigned", "merchant", merchant.ID, map[string]any{
		"user_id": user.ID,
		"role":    role.Name,
	}); err != nil {
		return web.Fail(err)
	}

	return web.RedirectRoute("admin.merchants.show", "merchant", merchant.ID)
}

func MerchantUsersDestroy(r *web.Request) *web.Response {
	merchant, err := model.FromRoute[models.Merchant](r, "merchant")
	if err != nil {
		return web.Fail(err)
	}

	user, err := model.FromRoute[models.User](r, "user")
	if err != nil {
		return web.Fail(err)
	}

	if _, err := db.Table("user_roles").
		WhereEq("user_id", user.ID).
		WhereEq("merchant_id", merchant.ID).
		Delete(r); err != nil {
		return web.Fail(err)
	}

	if err := audit(r, "merchant_user.removed", "merchant", merchant.ID, map[string]any{"user_id": user.ID}); err != nil {
		return web.Fail(err)
	}

	return web.RedirectRoute("admin.merchants.show", "merchant", merchant.ID)
}
