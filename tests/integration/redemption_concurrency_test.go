package unit_test

import (
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"go.laravel.com/crypt"
	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/str"

	"app/database/factories"
	"app/models"
	"app/services/coupons"
	"app/tests"
)

func TestTwentyConcurrentRedemptionsProduceOneRedemption(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)
	ctx := client.Context()

	organization := models.Organization{
		Kind:            models.OrganizationCompany,
		TradeName:       "Empresa canje",
		LegalName:       "Empresa Canje SA",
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

	subscription := models.Subscription{OrganizationID: organization.ID, Status: models.SubscriptionActive, CutoffDay: 1}
	if err := model.Create(ctx, &subscription); err != nil {
		t.Fatal(err)
	}

	merchant := models.Merchant{Name: "Comercio canje", Slug: "canje-" + str.Random(6), Description: "Demo", Status: models.MerchantActive}
	if err := model.Create(ctx, &merchant); err != nil {
		t.Fatal(err)
	}
	category := models.Category{Name: "General " + str.Random(6), Slug: "general-" + str.Random(6)}
	if err := model.Create(ctx, &category); err != nil {
		t.Fatal(err)
	}
	now := time.Now()
	benefit := models.Benefit{
		MerchantID:       merchant.ID,
		CategoryID:       category.ID,
		Title:            "Beneficio canje concurrente",
		Description:      "Demo",
		Type:             models.BenefitPercentage,
		Conditions:       "Demo",
		StartsAt:         now.Add(-time.Hour),
		EndsAt:           now.Add(time.Hour),
		CouponValidHours: 48,
		Status:           models.BenefitPublished,
		CreatedBy:        user.ID,
	}
	if err := model.Create(ctx, &benefit); err != nil {
		t.Fatal(err)
	}
	branch := models.MerchantBranch{
		MerchantID:     merchant.ID,
		Name:           "Central",
		Address:        "Av. Ejemplo 123",
		City:           "Asunción",
		WeeklySchedule: models.JSON{},
	}
	if err := model.Create(ctx, &branch); err != nil {
		t.Fatal(err)
	}
	if err := model.Create(ctx, &models.BenefitBranch{BenefitID: benefit.ID, BranchID: branch.ID}); err != nil {
		t.Fatal(err)
	}

	code := "ABCD-EFGH-JKLM-NPQR"
	coupon := models.Coupon{
		OrganizationMembershipID: membership.ID,
		BenefitID:                benefit.ID,
		CodeEncrypted:            crypt.NewEncrypted(code),
		CodeHash:                 coupons.Hash(code),
		Status:                   models.CouponGenerated,
		GeneratedAt:              now,
		ExpiresAt:                now.Add(48 * time.Hour),
	}
	if err := model.Create(ctx, &coupon); err != nil {
		t.Fatal(err)
	}

	const workers = 20
	var (
		wg     sync.WaitGroup
		valid  atomic.Int32
		errors = make(chan error, workers)
	)

	for range workers {
		wg.Add(1)
		go func() {
			defer wg.Done()

			result, err := coupons.Redeem(db.Concurrent(ctx), code, merchant.ID, branch.ID, user.ID, "")
			if err != nil {
				errors <- err
				return
			}
			if result.Valid {
				valid.Add(1)
			}
		}()
	}

	wg.Wait()
	close(errors)
	for err := range errors {
		t.Fatalf("error inesperado: %v", err)
	}

	if got := valid.Load(); got != 1 {
		t.Fatalf("canjes válidos = %d, se esperaba 1", got)
	}

	count, err := model.Query[models.Redemption]().WhereEq("coupon_id", coupon.ID).Count(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if count != 1 {
		t.Fatalf("canjes registrados = %d, se esperaba 1", count)
	}
}
