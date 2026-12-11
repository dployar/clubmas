package performance_test

import (
	"fmt"
	"testing"
	"time"

	"go.laravel.com/date"
	"go.laravel.com/model"
	"go.laravel.com/str"

	"app/database/factories"
	"app/models"
	"app/services/coupons"
	"app/tests"
)

func TestCouponFlowSupportsTheMvpLoad(t *testing.T) {
	client := tests.New(t)
	ctx := client.Context()
	now := date.Now(ctx)

	organization := models.Organization{
		Kind:            models.OrganizationCompany,
		TradeName:       "Empresa carga",
		LegalName:       "Empresa Carga SA",
		TaxID:           "800-" + str.Random(6),
		ContactName:     "Admin",
		Email:           str.Random(10) + "@example.com",
		Phone:           "0981000000",
		Status:          models.OrganizationActive,
		EnrollmentToken: str.Random(32),
	}
	if err := model.Create(ctx, &organization); err != nil {
		t.Fatal(err)
	}

	program := models.BenefitProgram{OrganizationID: organization.ID, Kind: models.ProgramEmployees, Name: "Empleados"}
	if err := model.Create(ctx, &program); err != nil {
		t.Fatal(err)
	}

	subscription := models.Subscription{OrganizationID: organization.ID, Status: models.SubscriptionActive, CutoffDay: 1}
	if err := model.Create(ctx, &subscription); err != nil {
		t.Fatal(err)
	}

	for i := range 500 {
		membership := models.OrganizationMembership{
			BenefitProgramID: program.ID,
			OrganizationID:   organization.ID,
			Email:            fmt.Sprintf("volumen-%03d@example.com", i),
			Status:           models.MembershipActive,
		}
		if err := model.Create(ctx, &membership); err != nil {
			t.Fatal(err)
		}
	}

	merchant := models.Merchant{Name: "Comercio carga", Slug: "carga-" + str.Random(6), Description: "Demo", Status: models.MerchantActive}
	if err := model.Create(ctx, &merchant); err != nil {
		t.Fatal(err)
	}
	category := models.Category{Name: "Carga " + str.Random(6), Slug: "carga-" + str.Random(6)}
	if err := model.Create(ctx, &category); err != nil {
		t.Fatal(err)
	}
	branch := models.MerchantBranch{MerchantID: merchant.ID, Name: "Central", Address: "Av. Ejemplo 123", City: "Asunción", WeeklySchedule: models.JSON{}}
	if err := model.Create(ctx, &branch); err != nil {
		t.Fatal(err)
	}
	benefit := models.Benefit{
		MerchantID:       merchant.ID,
		CategoryID:       category.ID,
		Title:            "Beneficio de carga",
		Description:      "Demo",
		Type:             models.BenefitPercentage,
		Conditions:       "Demo",
		StartsAt:         now.Add(-time.Hour),
		EndsAt:           now.Add(time.Hour),
		CouponValidHours: 48,
		Status:           models.BenefitPublished,
		CreatedBy:        client.Create(factories.User).ID,
	}
	if err := model.Create(ctx, &benefit); err != nil {
		t.Fatal(err)
	}
	if err := model.Create(ctx, &models.BenefitBranch{BenefitID: benefit.ID, BranchID: branch.ID}); err != nil {
		t.Fatal(err)
	}

	users := make([]models.User, 0, 20)
	for range 20 {
		user := client.Create(factories.User)
		membership := models.OrganizationMembership{
			BenefitProgramID: program.ID,
			OrganizationID:   organization.ID,
			UserID:           &user.ID,
			Email:            user.Email,
			Status:           models.MembershipActive,
		}
		if err := model.Create(ctx, &membership); err != nil {
			t.Fatal(err)
		}
		users = append(users, user)
	}

	issued := make([]models.Coupon, 0, len(users))
	start := time.Now()
	for i := range users {
		before := time.Now()
		coupon, err := coupons.Issue(ctx, &benefit, &users[i])
		if err != nil {
			t.Fatal(err)
		}
		if elapsed := time.Since(before); elapsed > 30*time.Second {
			t.Fatalf("generar un cupón tardó %v", elapsed)
		}
		issued = append(issued, *coupon)
	}

	before := time.Now()
	if _, err := coupons.Validate(ctx, issued[0].Code(), merchant.ID, branch.ID); err != nil {
		t.Fatal(err)
	}
	if elapsed := time.Since(before); elapsed > 10*time.Second {
		t.Fatalf("validar un cupón tardó %v", elapsed)
	}

	for i := range issued {
		if _, err := coupons.Redeem(ctx, issued[i].Code(), merchant.ID, branch.ID, users[i].ID, ""); err != nil {
			t.Fatal(err)
		}
	}
	if elapsed := time.Since(start); elapsed > time.Minute {
		t.Fatalf("20 canjes tardaron %v, se esperaba menos de un minuto", elapsed)
	}
}
