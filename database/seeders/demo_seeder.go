package seeders

import (
	"context"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/hash"
	"go.laravel.com/model"

	"app/models"
)

// Demo crea datos ficticios de demostración: diez categorías y el comercio
// SERINSMAQ LAVADERO con una sucursal y su beneficio destacado.
func Demo(ctx context.Context) error {
	categories := []models.Category{
		{Name: "Automotor", Slug: "automotor", SortOrder: 1},
		{Name: "Gastronomía", Slug: "gastronomia", SortOrder: 2},
		{Name: "Salud y Bienestar", Slug: "salud-bienestar", SortOrder: 3},
		{Name: "Belleza y Estética", Slug: "belleza-estetica", SortOrder: 4},
		{Name: "Hogar y Servicios", Slug: "hogar-servicios", SortOrder: 5},
		{Name: "Educación", Slug: "educacion", SortOrder: 6},
		{Name: "Entretenimiento", Slug: "entretenimiento", SortOrder: 7},
		{Name: "Compras y Moda", Slug: "compras-moda", SortOrder: 8},
		{Name: "Viajes y Turismo", Slug: "viajes-turismo", SortOrder: 9},
		{Name: "Tecnología", Slug: "tecnologia", SortOrder: 10},
	}

	for i := range categories {
		if err := model.Create(ctx, &categories[i]); err != nil {
			return err
		}
	}

	admin, err := demoAdmin(ctx)
	if err != nil {
		return err
	}

	merchant := models.Merchant{
		Name:        "SERINSMAQ LAVADERO",
		Slug:        "serinsmaq-lavadero",
		Description: "Lavadero de vehículos con servicio de ducha y aspirado. Datos de demostración.",
		Status:      models.MerchantActive,
	}
	if err := model.Create(ctx, &merchant); err != nil {
		return err
	}

	branch := models.MerchantBranch{
		MerchantID: merchant.ID,
		Name:       "Sucursal central",
		Address:    "Av. Ejemplo 123",
		City:       "Asunción",
		WeeklySchedule: models.JSON{
			"lunes":     "08:00-18:00",
			"martes":    "08:00-18:00",
			"miercoles": "08:00-18:00",
			"jueves":    "08:00-18:00",
			"viernes":   "08:00-18:00",
			"sabado":    "08:00-13:00",
		},
	}
	if err := model.Create(ctx, &branch); err != nil {
		return err
	}

	regularPrice := int64(80000)
	discount := int64(10)
	preferred := int64(72000)
	startsAt := date.Now(ctx)
	benefit := models.Benefit{
		MerchantID:       merchant.ID,
		CategoryID:       categories[0].ID,
		Title:            "Ducha y aspirado",
		Description:      "Lavado completo con ducha y aspirado. Datos de demostración.",
		Type:             models.BenefitPercentage,
		RegularPrice:     &regularPrice,
		DiscountValue:    &discount,
		PreferredPrice:   &preferred,
		Conditions:       "Válido para autos particulares. Presentar el cupón antes de iniciar el servicio.",
		StartsAt:         startsAt,
		EndsAt:           startsAt.AddDate(1, 0, 0),
		CouponValidHours: 48,
		IsFeatured:       true,
		Status:           models.BenefitPendingApproval,
		CreatedBy:        admin.ID,
	}
	if err := model.Create(ctx, &benefit); err != nil {
		return err
	}

	return model.Create(ctx, &models.BenefitBranch{BenefitID: benefit.ID, BranchID: branch.ID})
}

func demoAdmin(ctx context.Context) (*models.User, error) {
	admin, err := model.Query[models.User]().First(ctx)
	if err == nil {
		return &admin, nil
	}
	if !db.IsNotFound(err) {
		return nil, err
	}

	password, err := hash.Make(ctx, "password")
	if err != nil {
		return nil, err
	}

	admin = models.User{Name: "Administrador demo", Email: "demo@clubmas.test", Password: password}
	if err := model.Create(ctx, &admin); err != nil {
		return nil, err
	}

	return &admin, nil
}
