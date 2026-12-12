package seeders

import (
	"context"
	"fmt"
	"strings"
	"time"

	"go.laravel.com/crypt"
	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/hash"
	"go.laravel.com/model"

	"app/models"
	"app/services/coupons"
)

// Demo crea datos ficticios para probar todos los portales: superadministrador,
// empresa con suscripción y beneficiarios, comercios con beneficios, cupones,
// canjes, facturación y una solicitud comercial.
func Demo(ctx context.Context) error {
	// En producción no se crean cuentas de demostración ni se verifican.
	if isProduction(ctx) {
		return nil
	}

	now := date.Now(ctx)

	admin, err := demoUser(ctx, "Superadministrador", "admin@clubmas.test", true)
	if err != nil {
		return err
	}
	orgAdmin, err := demoUser(ctx, "Administradora de empresa", "empresa@clubmas.test", false)
	if err != nil {
		return err
	}
	beneficiary, err := demoUser(ctx, "Beneficiaria Demo", "beneficiario@clubmas.test", false)
	if err != nil {
		return err
	}
	merchantAdmin, err := demoUser(ctx, "Administrador de comercio", "comercio@clubmas.test", false)
	if err != nil {
		return err
	}
	operator, err := demoUser(ctx, "Operador de comercio", "operador@clubmas.test", false)
	if err != nil {
		return err
	}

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
		if err := demoCategory(ctx, &categories[i]); err != nil {
			return err
		}
	}

	lavadero, lavaderoBranch, err := demoMerchant(ctx, "SERINSMAQ LAVADERO", "serinsmaq-lavadero", "Lavadero de vehículos con ducha y aspirado.", "Asunción")
	if err != nil {
		return err
	}
	farmacia, _, err := demoMerchant(ctx, "Farmacia Norte", "farmacia-norte", "Farmacia y servicios de salud.", "Encarnación")
	if err != nil {
		return err
	}
	cafe, _, err := demoMerchant(ctx, "Café Central", "cafe-central", "Cafetería y pastelería artesanal.", "Asunción")
	if err != nil {
		return err
	}

	benefitLavadero, err := demoBenefit(ctx, demoBenefitInput{MerchantID: lavadero.ID, CategoryID: categories[0].ID, CreatedBy: admin.ID, Title: "Ducha y aspirado", Kind: models.BenefitPercentage, Status: models.BenefitPublished, Now: now, Regular: 80000, Discount: 10, Preferred: 72000})
	if err != nil {
		return err
	}
	if _, err := demoBenefit(ctx, demoBenefitInput{MerchantID: farmacia.ID, CategoryID: categories[2].ID, CreatedBy: admin.ID, Title: "Consulta médica", Kind: models.BenefitFixedAmount, Status: models.BenefitPublished, Now: now, Regular: 120000, Discount: 30000}); err != nil {
		return err
	}
	if _, err := demoBenefit(ctx, demoBenefitInput{MerchantID: cafe.ID, CategoryID: categories[1].ID, CreatedBy: admin.ID, Title: "Café + medialunas", Kind: models.BenefitPreferredPrice, Status: models.BenefitPublished, Now: now, Regular: 25000, Preferred: 18000}); err != nil {
		return err
	}
	if _, err := demoBenefit(ctx, demoBenefitInput{MerchantID: lavadero.ID, CategoryID: categories[0].ID, CreatedBy: admin.ID, Title: "Lavado premium", Kind: models.BenefitPercentage, Status: models.BenefitPendingApproval, Now: now, Regular: 120000, Discount: 15}); err != nil {
		return err
	}
	if _, err := demoBenefit(ctx, demoBenefitInput{MerchantID: farmacia.ID, CategoryID: categories[2].ID, CreatedBy: admin.ID, Title: "Vitaminas", Kind: models.BenefitPercentage, Status: models.BenefitSuspended, Now: now, Regular: 50000, Discount: 10}); err != nil {
		return err
	}

	exists, err := model.Query[models.BenefitBranch]().
		WhereEq("benefit_id", benefitLavadero.ID).
		WhereEq("branch_id", lavaderoBranch.ID).
		Exists(ctx)
	if err != nil {
		return err
	}
	if !exists {
		if err := model.Create(ctx, &models.BenefitBranch{BenefitID: benefitLavadero.ID, BranchID: lavaderoBranch.ID}); err != nil {
			return err
		}
	}

	organization, program, err := demoOrganization(ctx, "Tech Paraguay SA", "empresa@clubmas.test", "Tech Paraguay SA", models.OrganizationActive)
	if err != nil {
		return err
	}
	organizationTwo, programTwo, err := demoOrganization(ctx, "Cooperativa Demo", "cooperativa@clubmas.test", "Cooperativa Demo", models.OrganizationActive)
	if err != nil {
		return err
	}

	subscription, err := demoSubscription(ctx, organization.ID, models.SubscriptionActive)
	if err != nil {
		return err
	}
	if _, err := demoSubscription(ctx, organizationTwo.ID, models.SubscriptionTrialing); err != nil {
		return err
	}

	orgAdminRole, err := demoRole(ctx, "org_admin", "Administrador empresarial")
	if err != nil {
		return err
	}
	merchantAdminRole, err := demoRole(ctx, "merchant_admin", "Administrador de comercio")
	if err != nil {
		return err
	}
	operatorRole, err := demoRole(ctx, "merchant_operator", "Operador de comercio")
	if err != nil {
		return err
	}

	if err := demoUserRole(ctx, orgAdmin.ID, orgAdminRole.ID, &organization.ID, nil); err != nil {
		return err
	}
	if err := demoUserRole(ctx, merchantAdmin.ID, merchantAdminRole.ID, nil, &lavadero.ID); err != nil {
		return err
	}
	if err := demoUserRole(ctx, operator.ID, operatorRole.ID, nil, &lavadero.ID); err != nil {
		return err
	}

	beneficiaryMembership, err := demoMembership(ctx, organization.ID, program.ID, &beneficiary.ID, beneficiary.Email, models.MembershipActive)
	if err != nil {
		return err
	}
	for i := 0; i < 9; i++ {
		email := fmt.Sprintf("empleado%d@clubmas.test", i+1)
		if _, err := demoMembership(ctx, organization.ID, program.ID, nil, email, models.MembershipActive); err != nil {
			return err
		}
	}
	if _, err := demoMembership(ctx, organization.ID, program.ID, nil, "suspendido@clubmas.test", models.MembershipSuspended); err != nil {
		return err
	}
	if _, err := demoMembership(ctx, organizationTwo.ID, programTwo.ID, nil, "socio@clubmas.test", models.MembershipActive); err != nil {
		return err
	}

	if _, err := demoCoupon(ctx, beneficiaryMembership.ID, benefitLavadero.ID, models.CouponGenerated, now, now.Add(48*time.Hour)); err != nil {
		return err
	}
	used, err := demoCoupon(ctx, beneficiaryMembership.ID, benefitLavadero.ID, models.CouponUsed, now.Add(-2*time.Hour), now.Add(46*time.Hour))
	if err != nil {
		return err
	}
	if err := demoRedemption(ctx, used, lavaderoBranch.ID, operator.ID, now, 8000); err != nil {
		return err
	}

	_, record, err := demoBilling(ctx, subscription, now)
	if err != nil {
		return err
	}
	if err := demoPayment(ctx, record, admin.ID, now); err != nil {
		return err
	}

	if err := demoLead(ctx); err != nil {
		return err
	}

	if err := demoSiteSetting(ctx, benefitLavadero.ID); err != nil {
		return err
	}

	avatarSeeds := []struct {
		table string
		id    int64
		url   string
	}{
		{"users", admin.ID, unsplashAvatar("photo-1500648767791-00dcc994a43e")},
		{"users", orgAdmin.ID, unsplashAvatar("photo-1494790108377-be9c29b29330")},
		{"users", beneficiary.ID, unsplashAvatar("photo-1438761681033-6461ffad8d80")},
		{"users", merchantAdmin.ID, unsplashAvatar("photo-1519085360753-af0119f7cbe7")},
		{"users", operator.ID, unsplashAvatar("photo-1506794778202-cad84cf45f1d")},
		{"organizations", organization.ID, unsplashAvatar("photo-1497366216548-37526070297c")},
		{"organizations", organizationTwo.ID, unsplashAvatar("photo-1560179707-f14e90ef3623")},
		{"merchants", lavadero.ID, unsplashAvatar("photo-1520340356584-f9917d1eea6f")},
		{"merchants", farmacia.ID, unsplashAvatar("photo-1587854692152-cbe660dbde88")},
		{"merchants", cafe.ID, unsplashAvatar("photo-1509042239860-f550ce710b93")},
	}
	for _, seed := range avatarSeeds {
		if err := demoAvatar(ctx, seed.table, seed.id, seed.url); err != nil {
			return err
		}
	}

	return nil
}

// firstOrCreate devuelve el registro encontrado o crea uno nuevo si no existe.
func firstOrCreate[T any](find func() (T, error), create func() (T, error)) (T, error) {
	existing, err := find()
	if err == nil {
		return existing, nil
	}
	if !db.IsNotFound(err) {
		var zero T
		return zero, err
	}
	return create()
}

func demoUser(ctx context.Context, name, email string, superadmin bool) (*models.User, error) {
	user, err := firstOrCreate(
		func() (models.User, error) {
			return model.Query[models.User]().WhereEq("email", email).First(ctx)
		},
		func() (models.User, error) {
			password, err := hash.Make(ctx, "password")
			if err != nil {
				return models.User{}, err
			}
			verifiedAt := time.Now()
			user := models.User{
				Name:            name,
				Email:           email,
				Password:        password,
				IsSuperadmin:    superadmin,
				EmailVerifiedAt: &verifiedAt,
			}
			if err := model.Create(ctx, &user); err != nil {
				return models.User{}, err
			}
			return user, nil
		},
	)
	if err != nil {
		return nil, err
	}

	// Los usuarios demo ya existentes también quedan verificados para poder
	// iniciar sesión sin pasar por la verificación de correo.
	if user.EmailVerifiedAt == nil {
		verifiedAt := time.Now()
		if err := model.Update(ctx, &user, db.Values{"email_verified_at": verifiedAt}); err != nil {
			return nil, err
		}
		user.EmailVerifiedAt = &verifiedAt
	}

	return &user, nil
}

func demoRole(ctx context.Context, name, label string) (*models.Role, error) {
	role, err := firstOrCreate(
		func() (models.Role, error) {
			return model.Query[models.Role]().WhereEq("name", name).First(ctx)
		},
		func() (models.Role, error) {
			role := models.Role{Name: name, Label: label}
			if err := model.Create(ctx, &role); err != nil {
				return models.Role{}, err
			}
			return role, nil
		},
	)
	if err != nil {
		return nil, err
	}
	return &role, nil
}

func demoUserRole(ctx context.Context, userID, roleID int64, organizationID, merchantID *int64) error {
	exists, err := model.Query[models.UserRole]().
		WhereEq("user_id", userID).
		WhereEq("role_id", roleID).
		Exists(ctx)
	if err != nil || exists {
		return err
	}

	return model.Create(ctx, &models.UserRole{UserID: userID, RoleID: roleID, OrganizationID: organizationID, MerchantID: merchantID})
}

func demoCategory(ctx context.Context, category *models.Category) error {
	result, err := firstOrCreate(
		func() (models.Category, error) {
			return model.Query[models.Category]().WhereEq("slug", category.Slug).First(ctx)
		},
		func() (models.Category, error) {
			if err := model.Create(ctx, category); err != nil {
				return models.Category{}, err
			}
			return *category, nil
		},
	)
	if err != nil {
		return err
	}
	*category = result
	return nil
}

func demoMerchant(ctx context.Context, name, slug, description, city string) (*models.Merchant, *models.MerchantBranch, error) {
	merchant, err := model.Query[models.Merchant]().WhereEq("slug", slug).First(ctx)
	if db.IsNotFound(err) {
		merchant = models.Merchant{Name: name, Slug: slug, Description: description, Status: models.MerchantActive}
		if err := model.Create(ctx, &merchant); err != nil {
			return nil, nil, err
		}
	} else if err != nil {
		return nil, nil, err
	}

	branch, err := model.Query[models.MerchantBranch]().WhereEq("merchant_id", merchant.ID).First(ctx)
	if db.IsNotFound(err) {
		branch = models.MerchantBranch{
			MerchantID: merchant.ID,
			Name:       "Sucursal central",
			Address:    "Av. Ejemplo 123",
			City:       city,
			WeeklySchedule: models.JSON{
				"lunes": "08:00-18:00", "martes": "08:00-18:00", "miercoles": "08:00-18:00",
				"jueves": "08:00-18:00", "viernes": "08:00-18:00", "sabado": "08:00-13:00",
			},
		}
		if err := model.Create(ctx, &branch); err != nil {
			return nil, nil, err
		}
	} else if err != nil {
		return nil, nil, err
	}

	return &merchant, &branch, nil
}

type demoBenefitInput struct {
	MerchantID int64
	CategoryID int64
	CreatedBy  int64
	Title      string
	Kind       string
	Status     string
	Now        time.Time
	Regular    int64
	Discount   int64
	Preferred  int64
}

func demoBenefit(ctx context.Context, in demoBenefitInput) (*models.Benefit, error) {
	benefit, err := firstOrCreate(
		func() (models.Benefit, error) {
			return model.Query[models.Benefit]().WhereEq("merchant_id", in.MerchantID).WhereEq("title", in.Title).First(ctx)
		},
		func() (models.Benefit, error) {
			benefit := models.Benefit{
				MerchantID:       in.MerchantID,
				CategoryID:       in.CategoryID,
				Title:            in.Title,
				Description:      in.Title + ". Datos de demostración.",
				Type:             in.Kind,
				Conditions:       "Presentar el cupón antes de pagar. Datos de demostración.",
				StartsAt:         in.Now.Add(-time.Hour),
				EndsAt:           in.Now.AddDate(1, 0, 0),
				CouponValidHours: 48,
				IsFeatured:       in.Title == "Ducha y aspirado",
				Status:           in.Status,
				CreatedBy:        in.CreatedBy,
			}
			if in.Regular > 0 {
				benefit.RegularPrice = &in.Regular
			}
			if in.Discount > 0 {
				benefit.DiscountValue = &in.Discount
			}
			if in.Preferred > 0 {
				benefit.PreferredPrice = &in.Preferred
			}
			if err := model.Create(ctx, &benefit); err != nil {
				return models.Benefit{}, err
			}
			return benefit, nil
		},
	)
	if err != nil {
		return nil, err
	}
	return &benefit, nil
}

func demoOrganization(ctx context.Context, tradeName, email, legalName, status string) (*models.Organization, *models.BenefitProgram, error) {
	organization, err := model.Query[models.Organization]().WhereEq("email", email).First(ctx)
	if db.IsNotFound(err) {
		code := demoCode(legalName)
		organization = models.Organization{
			Kind:            models.OrganizationCompany,
			TradeName:       tradeName,
			LegalName:       legalName,
			TaxID:           "800-DEMO-" + strings.ToUpper(code),
			ContactName:     "Contacto Demo",
			Email:           email,
			Phone:           "0981000000",
			Status:          status,
			EnrollmentToken: "demo-" + code,
		}
		if err := model.Create(ctx, &organization); err != nil {
			return nil, nil, err
		}
	} else if err != nil {
		return nil, nil, err
	}

	program, err := model.Query[models.BenefitProgram]().WhereEq("organization_id", organization.ID).First(ctx)
	if db.IsNotFound(err) {
		program = models.BenefitProgram{OrganizationID: organization.ID, Kind: models.ProgramEmployees, Name: "Empleados"}
		if err := model.Create(ctx, &program); err != nil {
			return nil, nil, err
		}
	} else if err != nil {
		return nil, nil, err
	}

	return &organization, &program, nil
}

func demoSubscription(ctx context.Context, organizationID int64, status string) (*models.Subscription, error) {
	subscription, err := firstOrCreate(
		func() (models.Subscription, error) {
			return model.Query[models.Subscription]().WhereEq("organization_id", organizationID).First(ctx)
		},
		func() (models.Subscription, error) {
			now := date.Now(ctx)
			subscription := models.Subscription{OrganizationID: organizationID, Status: status, CutoffDay: 1}
			if status == models.SubscriptionTrialing {
				subscription.TrialStartedAt = &now
				ends := now.AddDate(0, 0, 30)
				subscription.TrialEndsAt = &ends
			}
			if err := model.Create(ctx, &subscription); err != nil {
				return models.Subscription{}, err
			}
			return subscription, nil
		},
	)
	if err != nil {
		return nil, err
	}
	return &subscription, nil
}

func demoMembership(ctx context.Context, organizationID, programID int64, userID *int64, email, status string) (*models.OrganizationMembership, error) {
	membership, err := firstOrCreate(
		func() (models.OrganizationMembership, error) {
			return model.Query[models.OrganizationMembership]().
				WhereEq("organization_id", organizationID).
				WhereEq("email", email).
				First(ctx)
		},
		func() (models.OrganizationMembership, error) {
			now := date.Now(ctx)
			membership := models.OrganizationMembership{
				BenefitProgramID: programID,
				OrganizationID:   organizationID,
				UserID:           userID,
				Email:            email,
				Status:           status,
			}
			if status == models.MembershipActive {
				membership.ActivatedAt = &now
			}
			if err := model.Create(ctx, &membership); err != nil {
				return models.OrganizationMembership{}, err
			}
			return membership, nil
		},
	)
	if err != nil {
		return nil, err
	}
	return &membership, nil
}

func demoCoupon(ctx context.Context, membershipID, benefitID int64, status string, generatedAt, expiresAt time.Time) (*models.Coupon, error) {
	coupon, err := firstOrCreate(
		func() (models.Coupon, error) {
			return model.Query[models.Coupon]().
				WhereEq("organization_membership_id", membershipID).
				WhereEq("benefit_id", benefitID).
				WhereEq("status", status).
				First(ctx)
		},
		func() (models.Coupon, error) {
			code, err := coupons.GenerateCode()
			if err != nil {
				return models.Coupon{}, err
			}
			coupon := models.Coupon{
				OrganizationMembershipID: membershipID,
				BenefitID:                benefitID,
				CodeEncrypted:            crypt.NewEncrypted(code),
				CodeHash:                 coupons.Hash(code),
				Status:                   status,
				GeneratedAt:              generatedAt,
				ExpiresAt:                expiresAt,
			}
			if status == models.CouponUsed {
				usedAt := generatedAt.Add(time.Hour)
				coupon.UsedAt = &usedAt
			}
			if err := model.Create(ctx, &coupon); err != nil {
				return models.Coupon{}, err
			}
			return coupon, nil
		},
	)
	if err != nil {
		return nil, err
	}
	return &coupon, nil
}

func demoRedemption(ctx context.Context, coupon *models.Coupon, branchID, operatorID int64, at time.Time, saved int64) error {
	exists, err := model.Query[models.Redemption]().WhereEq("coupon_id", coupon.ID).Exists(ctx)
	if err != nil || exists {
		return err
	}

	return model.Create(ctx, &models.Redemption{
		CouponID:         coupon.ID,
		MerchantBranchID: branchID,
		RedeemedBy:       operatorID,
		RedeemedAt:       at,
		AmountSaved:      saved,
	})
}

func demoBilling(ctx context.Context, subscription *models.Subscription, now time.Time) (*models.BillingPeriod, *models.BillingRecord, error) {
	start := time.Date(now.Year(), now.Month(), 1, 0, 0, 0, 0, now.Location())
	period, err := model.Query[models.BillingPeriod]().
		WhereEq("subscription_id", subscription.ID).
		WhereEq("starts_on", start).
		First(ctx)
	if db.IsNotFound(err) {
		closed := now
		period = models.BillingPeriod{
			SubscriptionID: subscription.ID,
			StartsOn:       start,
			EndsOn:         start.AddDate(0, 1, -1),
			Status:         models.BillingPeriodClosed,
			ClosedAt:       &closed,
		}
		if err := model.Create(ctx, &period); err != nil {
			return nil, nil, err
		}
	} else if err != nil {
		return nil, nil, err
	}

	record, err := model.Query[models.BillingRecord]().WhereEq("billing_period_id", period.ID).First(ctx)
	if db.IsNotFound(err) {
		record = models.BillingRecord{
			BillingPeriodID: period.ID,
			BillableMembers: 10,
			PricePerMember:  10000,
			Amount:          100000,
			IsInternal:      true,
		}
		if err := model.Create(ctx, &record); err != nil {
			return nil, nil, err
		}
	} else if err != nil {
		return nil, nil, err
	}

	return &period, &record, nil
}

func demoPayment(ctx context.Context, record *models.BillingRecord, userID int64, now time.Time) error {
	exists, err := model.Query[models.Payment]().WhereEq("billing_record_id", record.ID).Exists(ctx)
	if err != nil || exists {
		return err
	}

	return model.Create(ctx, &models.Payment{
		BillingRecordID: record.ID,
		Amount:          record.Amount,
		PaidOn:          now,
		Method:          models.PaymentTransfer,
		ReceiptPath:     ptr("comprobantes/demo.pdf"),
		RegisteredBy:    userID,
	})
}

func demoLead(ctx context.Context) error {
	exists, err := model.Query[models.CommercialLead]().WhereEq("email", "interesado@example.com").Exists(ctx)
	if err != nil || exists {
		return err
	}

	beneficiaries := 50
	program := models.ProgramEmployees
	return model.Create(ctx, &models.CommercialLead{
		Kind:                     models.LeadOrganization,
		TradeName:                "Empresa Interesada",
		LegalName:                "Empresa Interesada SA",
		TaxID:                    "800-INTERESADA",
		ContactName:              "Persona Interesada",
		Email:                    "interesado@example.com",
		Phone:                    "0981000000",
		ApproximateBeneficiaries: &beneficiaries,
		ProgramKind:              &program,
		Status:                   models.LeadNew,
	})
}

func demoSiteSetting(ctx context.Context, featuredBenefitID int64) error {
	if _, err := model.Query[models.SiteSetting]().WhereEq("key", "landing").First(ctx); err == nil {
		return nil
	} else if !db.IsNotFound(err) {
		return err
	}

	return model.Create(ctx, &models.SiteSetting{
		Key: "landing",
		Value: models.JSON{
			"contact_email":       "hola@clubmas.test",
			"contact_phone":       "+595 21 000 000",
			"instagram":           "https://instagram.com/clubmas",
			"facebook":            "https://facebook.com/clubmas",
			"terms_url":           "/terminos",
			"privacy_url":         "/privacidad",
			"faq_url":             "/preguntas-frecuentes",
			"featured_benefit_id": featuredBenefitID,
		},
	})
}

// demoCode deriva un código corto y estable a partir de un nombre.
func demoCode(name string) string {
	var code strings.Builder
	for _, r := range strings.ToLower(name) {
		if (r >= 'a' && r <= 'z') || (r >= '0' && r <= '9') {
			code.WriteRune(r)
		}
		if code.Len() == 3 {
			break
		}
	}
	if code.Len() == 0 {
		return "demo"
	}
	return code.String()
}

// unsplashAvatar arma una URL de imagen de demostración en Unsplash.
func unsplashAvatar(photo string) string {
	return "https://images.unsplash.com/" + photo + "?auto=format&fit=crop&w=256&h=256&q=80"
}

// demoAvatar asigna la imagen de demostración a una entidad del seed.
func demoAvatar(ctx context.Context, table string, id int64, imageURL string) error {
	_, err := db.Table(table).WhereEq("id", id).Update(ctx, db.Values{"avatar_public_id": imageURL})

	return err
}

func ptr[T any](value T) *T {
	return &value
}
