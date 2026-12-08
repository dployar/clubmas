package feature_test

import (
	"fmt"
	"slices"
	"testing"
	"time"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/laraveltest"
	"go.laravel.com/model"
	"go.laravel.com/str"

	"app/database/factories"
	"app/models"
	"app/services/benefits"
	"app/tests"
)

func TestCatalogFiltersAndSearch(t *testing.T) {
	client := tests.New(t)
	now := date.Now(client.Context())

	merchantA := createMerchant(t, client, "Lavadero Centro", models.MerchantActive)
	merchantB := createMerchant(t, client, "Farmacia Norte", models.MerchantActive)
	merchantC := createMerchant(t, client, "Comercio Inactivo", models.MerchantInactive)

	categoryA := createCategory(t, client, "Automotor")
	categoryB := createCategory(t, client, "Salud")

	branchA := createBranch(t, client, merchantA, "Asunción")
	branchB := createBranch(t, client, merchantB, "Encarnación")

	ducha := createBenefit(t, client, merchantA, categoryA, "Ducha y aspirado", models.BenefitPercentage, models.BenefitPublished, now.Add(-time.Hour), now.Add(time.Hour))
	if _, err := db.Table("benefits").WhereEq("id", ducha.ID).Update(client.Context(), db.Values{"stock": 0}); err != nil {
		t.Fatal(err)
	}
	consulta := createBenefit(t, client, merchantB, categoryB, "Consulta médica", models.BenefitFixedAmount, models.BenefitPublished, now.Add(-time.Hour), now.Add(time.Hour))
	if _, err := db.Table("benefits").WhereEq("id", consulta.ID).Update(client.Context(), db.Values{"stock": 5}); err != nil {
		t.Fatal(err)
	}
	createBenefit(t, client, merchantA, categoryA, "Beneficio vencido", models.BenefitPercentage, models.BenefitPublished, now.Add(-2*time.Hour), now.Add(-time.Hour))
	createBenefit(t, client, merchantA, categoryA, "Beneficio suspendido", models.BenefitPercentage, models.BenefitSuspended, now.Add(-time.Hour), now.Add(time.Hour))
	createBenefit(t, client, merchantC, categoryA, "Beneficio de comercio inactivo", models.BenefitPercentage, models.BenefitPublished, now.Add(-time.Hour), now.Add(time.Hour))

	linkBranch(t, client, ducha.ID, branchA.ID)
	linkBranch(t, client, consulta.ID, branchB.ID)

	cases := []struct {
		name    string
		filters benefits.Filters
		want    []int64
	}{
		{"todos los disponibles", benefits.Filters{}, []int64{ducha.ID, consulta.ID}},
		{"por categoría", benefits.Filters{Category: categoryA.ID}, []int64{ducha.ID}},
		{"por comercio", benefits.Filters{Merchant: merchantB.ID}, []int64{consulta.ID}},
		{"por ciudad", benefits.Filters{City: "Encarnación"}, []int64{consulta.ID}},
		{"por tipo", benefits.Filters{Type: models.BenefitFixedAmount}, []int64{consulta.ID}},
		{"búsqueda por beneficio", benefits.Filters{Query: "consulta"}, []int64{consulta.ID}},
		{"búsqueda por comercio", benefits.Filters{Query: "lavadero"}, []int64{ducha.ID}},
		{"con stock", benefits.Filters{Availability: "con_stock"}, []int64{consulta.ID}},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got, err := benefits.Search(client.Context(), tc.filters)
			if err != nil {
				t.Fatal(err)
			}

			ids := make([]int64, 0, len(got))
			for _, benefit := range got {
				ids = append(ids, benefit.ID)
			}
			want := slices.Clone(tc.want)
			slices.Sort(ids)
			slices.Sort(want)
			if fmt.Sprint(ids) != fmt.Sprint(want) {
				t.Fatalf("ids = %v, se esperaba %v", ids, want)
			}
		})
	}
}

func TestCatalogHidesUnavailableBenefits(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)
	giveActiveMembership(t, client, user)
	now := date.Now(client.Context())

	merchant := createMerchant(t, client, "Comercio visible", models.MerchantActive)
	inactive := createMerchant(t, client, "Comercio oculto", models.MerchantInactive)
	category := createCategory(t, client, "General")

	visible := createBenefit(t, client, merchant, category, "Visible", models.BenefitPercentage, models.BenefitPublished, now.Add(-time.Hour), now.Add(time.Hour))
	expired := createBenefit(t, client, merchant, category, "Vencido", models.BenefitPercentage, models.BenefitPublished, now.Add(-2*time.Hour), now.Add(-time.Hour))
	suspended := createBenefit(t, client, merchant, category, "Suspendido", models.BenefitPercentage, models.BenefitSuspended, now.Add(-time.Hour), now.Add(time.Hour))
	hiddenMerchant := createBenefit(t, client, inactive, category, "Comercio inactivo", models.BenefitPercentage, models.BenefitPublished, now.Add(-time.Hour), now.Add(time.Hour))

	beneficiary := client.ActingAs(&user)
	beneficiary.Get(fmt.Sprintf("/app/beneficios/%d", visible.ID)).AssertOK()
	beneficiary.Get(fmt.Sprintf("/app/beneficios/%d", expired.ID)).AssertNotFound()
	beneficiary.Get(fmt.Sprintf("/app/beneficios/%d", suspended.ID)).AssertNotFound()
	beneficiary.Get(fmt.Sprintf("/app/beneficios/%d", hiddenMerchant.ID)).AssertNotFound()
}

func createMerchant(t *testing.T, client *laraveltest.Client, name, status string) models.Merchant {
	t.Helper()

	merchant := models.Merchant{Name: name, Slug: name + "-" + str.Random(6), Description: "Demo", Status: status}
	if err := model.Create(client.Context(), &merchant); err != nil {
		t.Fatal(err)
	}

	return merchant
}

func createCategory(t *testing.T, client *laraveltest.Client, name string) models.Category {
	t.Helper()

	category := models.Category{Name: name + " " + str.Random(6), Slug: name + "-" + str.Random(6)}
	if err := model.Create(client.Context(), &category); err != nil {
		t.Fatal(err)
	}

	return category
}

func createBranch(t *testing.T, client *laraveltest.Client, merchant models.Merchant, city string) models.MerchantBranch {
	t.Helper()

	branch := models.MerchantBranch{
		MerchantID:     merchant.ID,
		Name:           "Sucursal " + city,
		Address:        "Calle Ejemplo 123",
		City:           city,
		WeeklySchedule: models.JSON{"lunes": "08:00-18:00"},
	}
	if err := model.Create(client.Context(), &branch); err != nil {
		t.Fatal(err)
	}

	return branch
}

func createBenefit(t *testing.T, client *laraveltest.Client, merchant models.Merchant, category models.Category, title, kind, status string, startsAt, endsAt time.Time) models.Benefit {
	t.Helper()

	user := client.Create(factories.User)
	benefit := models.Benefit{
		MerchantID:       merchant.ID,
		CategoryID:       category.ID,
		Title:            title,
		Description:      "Descripción de " + title,
		Type:             kind,
		Conditions:       "Condiciones de prueba",
		StartsAt:         startsAt,
		EndsAt:           endsAt,
		CouponValidHours: 48,
		Status:           status,
		CreatedBy:        user.ID,
	}
	if err := model.Create(client.Context(), &benefit); err != nil {
		t.Fatal(err)
	}

	return benefit
}

func linkBranch(t *testing.T, client *laraveltest.Client, benefitID, branchID int64) {
	t.Helper()

	if err := model.Create(client.Context(), &models.BenefitBranch{BenefitID: benefitID, BranchID: branchID}); err != nil {
		t.Fatal(err)
	}
}
