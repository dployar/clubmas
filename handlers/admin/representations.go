package admin

import (
	"errors"
	"net/http"
	"time"

	"go.laravel.com/date"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/models"
	"app/services/representation"
)

type RepresentationGrantForm struct {
	UserID         int64  `json:"user_id"`
	OrganizationID *int64 `json:"organization_id"`
	MerchantID     *int64 `json:"merchant_id"`
	Scope          string `json:"scope"`
	Reason         string `json:"reason"`
}

func (f *RepresentationGrantForm) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.UserID, rule.Required, rule.Min(1)),
		rule.Field(&f.Scope, rule.Max(80)),
		rule.Field(&f.Reason, rule.Max(255)),
	)
}

// RepresentationsStore autoriza explícitamente representación contractual.
func RepresentationsStore(r *web.Request) *web.Response {
	form, err := r.Validate[RepresentationGrantForm]()
	if err != nil {
		return web.Fail(err)
	}
	actor := models.CurrentUser(r.Context())
	row, err := representation.Grant(r.Context(), representation.GrantInput{
		UserID:         form.UserID,
		OrganizationID: form.OrganizationID,
		MerchantID:     form.MerchantID,
		Scope:          form.Scope,
		Reason:         form.Reason,
		GrantedAt:      date.Now(r),
	}, actor, r.IP())
	if err != nil {
		return web.Abortf(representationStatus(err), "%s", err.Error())
	}
	return web.JSON(row).WithStatus(http.StatusCreated)
}

type RepresentationRevokeForm struct {
	Reason string `json:"reason"`
}

func (f *RepresentationRevokeForm) Rules() validation.Rules {
	return validation.For(f, rule.Field(&f.Reason, rule.Max(255)))
}

// RepresentationsRevoke revoca una representación sin borrar historial.
func RepresentationsRevoke(r *web.Request) *web.Response {
	id, err := r.PathInt("representation")
	if err != nil {
		return web.Abort(http.StatusNotFound)
	}
	form, err := r.Validate[RepresentationRevokeForm]()
	if err != nil {
		return web.Fail(err)
	}
	actor := models.CurrentUser(r.Context())
	row, err := representation.Revoke(r.Context(), id, actor, form.Reason, date.Now(r), r.IP())
	if err != nil {
		return web.Abortf(representationStatus(err), "%s", err.Error())
	}
	return web.JSON(row)
}

// RepresentationsIndex lista el historial de representaciones (solo admin de
// plataforma por el middleware de la ruta).
func RepresentationsIndex(r *web.Request) *web.Response {
	rows, err := model.Query[models.ContractualRepresentation]().OrderByDesc("id").Get(r)
	if err != nil {
		return web.Fail(err)
	}
	return web.JSON(rows)
}

func representationStatus(err error) int {
	switch {
	case errors.Is(err, representation.ErrForbidden):
		return http.StatusForbidden
	case errors.Is(err, representation.ErrSelfAuthorization):
		return http.StatusUnprocessableEntity
	case errors.Is(err, representation.ErrAlreadyActive):
		return http.StatusConflict
	case errors.Is(err, representation.ErrNotFound):
		return http.StatusNotFound
	case errors.Is(err, representation.ErrInvalidInput):
		return http.StatusUnprocessableEntity
	default:
		return http.StatusInternalServerError
	}
}

var _ = time.Now
