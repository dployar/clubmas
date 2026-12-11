package beneficiary

import (
	"errors"
	"net/http"

	"go.laravel.com/auth"
	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/models"
	"app/policies"
	"app/services/coupons"
)

// CouponsIssue genera un cupón para el beneficio solicitado.
func CouponsIssue(r *web.Request) *web.Response {
	benefit, err := model.FromRoute[models.Benefit](r, "benefit")
	if err != nil {
		return web.Fail(err)
	}

	user := models.CurrentUser(r.Context())
	coupon, err := coupons.Issue(r, &benefit, user)
	if err != nil {
		if isIssueError(err) {
			return web.Invalid("benefit", err.Error())
		}
		return web.Fail(err)
	}

	return web.RedirectRoute("beneficiary.coupons.show", "coupon", coupon.ID)
}

// CouponsIndex lista los cupones del beneficiario por estado.
func CouponsIndex(r *web.Request) *web.Response {
	user := models.CurrentUser(r.Context())

	memberships, err := model.Query[models.OrganizationMembership]().
		WhereEq("email", user.Email).
		Get(r)
	if err != nil {
		return web.Fail(err)
	}

	ids := make([]int64, 0, len(memberships))
	for _, membership := range memberships {
		ids = append(ids, membership.ID)
	}

	now := date.Now(r)
	if len(ids) == 0 {
		return inertia.Render("Beneficiary/Coupons/Index", inertia.Props{
			"coupons": []map[string]any{},
			"filter":  r.URL.Query().Get("estado"),
		})
	}

	query := model.Query[models.Coupon]().
		With("benefit").
		WhereIn("organization_membership_id", ids).
		OrderByDesc("generated_at")

	switch r.URL.Query().Get("estado") {
	case models.CouponGenerated:
		query = query.WhereEq("status", models.CouponGenerated).Where("expires_at", ">", now)
	case models.CouponExpired:
		query = query.WhereEq("status", models.CouponGenerated).Where("expires_at", "<=", now)
	case models.CouponUsed:
		query = query.WhereEq("status", models.CouponUsed)
	case models.CouponCancelled:
		query = query.WhereEq("status", models.CouponCancelled)
	}

	couponList, err := query.Get(r)
	if err != nil {
		return web.Fail(err)
	}

	views := make([]map[string]any, 0, len(couponList))
	for _, coupon := range couponList {
		views = append(views, map[string]any{
			"id":           coupon.ID,
			"status":       coupon.EffectiveStatus(now),
			"generated_at": coupon.GeneratedAt,
			"expires_at":   coupon.ExpiresAt,
			"benefit":      coupon.Benefit,
		})
	}

	return inertia.Render("Beneficiary/Coupons/Index", inertia.Props{
		"coupons": views,
		"filter":  r.URL.Query().Get("estado"),
	})
}

// CouponsShow muestra el detalle de un cupón propio.
func CouponsShow(r *web.Request) *web.Response {
	coupon, response := couponForUser(r)
	if response != nil {
		return response
	}

	now := date.Now(r)
	return inertia.Render("Beneficiary/Coupons/Show", inertia.Props{
		"coupon": coupon,
		"code":   coupon.Code(),
		"status": coupon.EffectiveStatus(now),
		"qrURL":  "/app/cupones/" + coupon.ID.String() + "/qr",
	})
}

// CouponsQR devuelve la imagen PNG del QR del cupón.
func CouponsQR(r *web.Request) *web.Response {
	coupon, response := couponForUser(r)
	if response != nil {
		return response
	}

	png, err := coupons.QRPNG(coupon.Code(), 512)
	if err != nil {
		return web.Fail(err)
	}

	response = web.Text("")
	response.Header.Set("Content-Type", "image/png")
	response.Header.Set("Cache-Control", "private, max-age=60")
	response.Body = png

	return response
}

// CouponsCancel anula un cupón generado y vigente.
func CouponsCancel(r *web.Request) *web.Response {
	coupon, response := couponForUser(r)
	if response != nil {
		return response
	}

	if coupon.IsExpired(date.Now(r)) || coupon.Status != models.CouponGenerated {
		return web.Abort(http.StatusConflict)
	}

	if err := model.Update(r, coupon, db.Values{
		"status":       models.CouponCancelled,
		"cancelled_at": date.Now(r),
	}); err != nil {
		return web.Fail(err)
	}

	return web.RedirectRoute("beneficiary.coupons.show", "coupon", coupon.ID)
}

func couponForUser(r *web.Request) (*models.Coupon, *web.Response) {
	coupon, err := model.FromRoute[models.Coupon](r, "coupon")
	if err != nil {
		return nil, web.Fail(err)
	}

	coupon, err = model.Query[models.Coupon]().
		WhereEq("id", coupon.ID).
		With("benefit", "benefit.merchant", "organization_membership").
		First(r)
	if err != nil {
		return nil, web.Fail(err)
	}

	if err := auth.Authorize(r, policies.ViewCoupon(&coupon)); err != nil {
		return nil, web.Fail(err)
	}

	return &coupon, nil
}

func isIssueError(err error) bool {
	for _, target := range []error{
		coupons.ErrMembershipInactive,
		coupons.ErrSubscriptionInactive,
		coupons.ErrBenefitUnavailable,
		coupons.ErrOutOfSchedule,
		coupons.ErrNoStock,
		coupons.ErrMemberLimit,
		coupons.ErrDailyLimit,
	} {
		if errors.Is(err, target) {
			return true
		}
	}

	return false
}
