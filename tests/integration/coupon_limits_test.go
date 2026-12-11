package unit_test

import (
	"errors"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/str"

	"app/database/factories"
	"app/models"
	"app/services/coupons"
	"app/tests"
)

func TestConcurrentCouponIssuanceRespectsMemberLimit(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)
	ctx := client.Context()
	now := date.Now(ctx)

	organization := models.Organization{
		Kind:            models.OrganizationCompany,
		TradeName:       "Empresa concurrente",
		LegalName:       "Empresa Concurrente SA",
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

	merchant := models.Merchant{Name: "Comercio concurrente", Slug: "concurrente-" + str.Random(6), Description: "Demo", Status: models.MerchantActive}
	if err := model.Create(ctx, &merchant); err != nil {
		t.Fatal(err)
	}

	category := models.Category{Name: "General " + str.Random(6), Slug: "general-" + str.Random(6)}
	if err := model.Create(ctx, &category); err != nil {
		t.Fatal(err)
	}

	limit := 1
	benefit := models.Benefit{
		MerchantID:              merchant.ID,
		CategoryID:              category.ID,
		Title:                   "Beneficio concurrente",
		Description:             "Demo",
		Type:                    models.BenefitPercentage,
		Conditions:              "Demo",
		StartsAt:                now.Add(-time.Hour),
		EndsAt:                  now.Add(time.Hour),
		CouponValidHours:        48,
		MaxRedemptionsPerMember: &limit,
		Status:                  models.BenefitPublished,
		CreatedBy:               user.ID,
	}
	if err := model.Create(ctx, &benefit); err != nil {
		t.Fatal(err)
	}

	const workers = 4
	var (
		wg        sync.WaitGroup
		successes atomic.Int32
	)
	failures := make(chan error, workers)

	for range workers {
		wg.Add(1)
		go func() {
			defer wg.Done()

			if _, err := coupons.Issue(db.Concurrent(ctx), &benefit, &user); err != nil {
				if !errors.Is(err, coupons.ErrMemberLimit) {
					failures <- err
				}
				return
			}
			successes.Add(1)
		}()
	}

	wg.Wait()
	close(failures)
	for err := range failures {
		t.Fatalf("error inesperado: %v", err)
	}

	if got := successes.Load(); got != 1 {
		t.Fatalf("cupones generados = %d, se esperaba 1", got)
	}

	count, err := model.Query[models.Coupon]().
		WhereEq("organization_membership_id", membership.ID).
		WhereEq("benefit_id", benefit.ID).
		Count(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if count != 1 {
		t.Fatalf("cupones en base = %d, se esperaba 1", count)
	}
}
