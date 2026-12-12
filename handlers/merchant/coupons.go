package merchant

import (
	"go.laravel.com/auth"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/models"
	"app/policies"
	"app/services/coupons"
	"app/services/tenancy"
)

type ValidateCoupon struct {
	Code     string `json:"code"`
	BranchID int64  `json:"branch_id"`
}

func (f *ValidateCoupon) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Code, rule.Required, rule.Max(64)),
		rule.Field(&f.BranchID, rule.Required),
	)
}

type RedeemCoupon struct {
	Code     string `json:"code"`
	BranchID int64  `json:"branch_id"`
}

func (f *RedeemCoupon) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Code, rule.Required, rule.Max(64)),
		rule.Field(&f.BranchID, rule.Required),
	)
}

// CouponsScan muestra la pantalla de validación de cupones.
func CouponsScan(r *web.Request) *web.Response {
	merchant, response := merchantForOperator(r)
	if response != nil {
		return response
	}

	branches, err := model.Query[models.MerchantBranch]().WhereEq("merchant_id", merchant.ID).OrderBy("name").Get(r)
	if err != nil {
		return web.Fail(err)
	}

	return renderWithCapabilities(r, "Merchant/Coupons/Scan", merchant, inertia.Props{
		"merchant": merchant,
		"branches": branches,
	})
}

// CouponsValidate consulta un cupón sin canjearlo.
func CouponsValidate(r *web.Request) *web.Response {
	merchant, response := merchantForOperator(r)
	if response != nil {
		return response
	}

	form, err := r.Validate[ValidateCoupon]()
	if err != nil {
		return web.Fail(err)
	}

	result, err := coupons.Validate(r, form.Code, merchant.ID, form.BranchID)
	if err != nil {
		return web.Fail(err)
	}

	return renderWithCapabilities(r, "Merchant/Coupons/Result", merchant, inertia.Props{
		"result":   result,
		"redeemed": false,
	})
}

// CouponsRedeem confirma el canje de un cupón.
func CouponsRedeem(r *web.Request) *web.Response {
	merchant, response := merchantForOperator(r)
	if response != nil {
		return response
	}

	form, err := r.Validate[RedeemCoupon]()
	if err != nil {
		return web.Fail(err)
	}

	operator := models.CurrentUser(r.Context())
	result, err := coupons.Redeem(r, form.Code, merchant.ID, form.BranchID, operator.ID, r.IP())
	if err != nil {
		return web.Fail(err)
	}

	return renderWithCapabilities(r, "Merchant/Coupons/Result", merchant, inertia.Props{
		"result":   result,
		"redeemed": result.Valid,
	})
}

func merchantForOperator(r *web.Request) (*models.Merchant, *web.Response) {
	merchant, err := tenancy.CurrentMerchant(r, models.CurrentUser(r))
	if err != nil {
		return nil, web.Fail(err)
	}

	if err := auth.Authorize(r, policies.OperateMerchant(merchant)); err != nil {
		return nil, web.Fail(err)
	}

	return merchant, nil
}
