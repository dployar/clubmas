package unit_test

import (
	"errors"
	"strings"
	"testing"

	"github.com/xuri/excelize/v2"
	"go.laravel.com/db"
	"go.laravel.com/laraveltest"
	"go.laravel.com/model"
	"go.laravel.com/str"
	"go.laravel.com/webtest"

	"app/database/factories"
	"app/models"
	"app/services/memberships"
	"app/tests"
)

func TestCSVImportPreviewReportsRowErrors(t *testing.T) {
	client := tests.New(t)
	organization, admin, program := importBase(t, client)

	existing := models.OrganizationMembership{
		BenefitProgramID: program.ID,
		OrganizationID:   organization.ID,
		Email:            "existente@example.com",
		Status:           models.MembershipActive,
	}
	if err := model.Create(client.Context(), &existing); err != nil {
		t.Fatal(err)
	}

	content := strings.Join([]string{
		"email,nombre",
		"valido@example.com,Ana",
		"sin-correo,Pepe",
		"invalido@,Luis",
		"duplicado@example.com,Primera",
		"duplicado@example.com,Segunda",
		"existente@example.com,Existente",
	}, "\n")

	client.ActingAs(&admin).Upload("/empresa/beneficiarios/importar", nil, webtest.File{
		Field:   "file",
		Name:    "beneficiarios.csv",
		Content: []byte(content),
	}).
		AssertInertia("Organization/Members/ImportPreview").
		AssertInertiaMatches(func(props *webtest.JSON) {
			props.Scope("preview", func(preview *webtest.JSON) {
				preview.
					Equals("valid_rows", 2).
					Equals("invalid_rows", 4).
					Count("rows", 6)
				preview.First("rows", func(row *webtest.JSON) {
					row.Equals("email", "valido@example.com").Equals("valid", true).Etc()
				})
				preview.Etc()
			}).Etc()
		})
}

func TestExcelImportPreview(t *testing.T) {
	client := tests.New(t)
	_, admin, _ := importBase(t, client)

	book := excelize.NewFile()
	sheet := book.GetSheetName(0)
	book.SetSheetRow(sheet, "A1", &[]any{"email", "nombre"})
	book.SetSheetRow(sheet, "A2", &[]any{"excel@example.com", "Excel Persona"})
	buffer, err := book.WriteToBuffer()
	if err != nil {
		t.Fatal(err)
	}

	client.ActingAs(&admin).Upload("/empresa/beneficiarios/importar", nil, webtest.File{
		Field:   "file",
		Name:    "beneficiarios.xlsx",
		Content: buffer.Bytes(),
	}).
		AssertInertia("Organization/Members/ImportPreview").
		AssertInertiaMatches(func(props *webtest.JSON) {
			props.Scope("preview", func(preview *webtest.JSON) {
				preview.Equals("valid_rows", 1).Equals("invalid_rows", 0).Etc()
			}).Etc()
		})
}

func TestImportConfirmationCreatesOnlyValidRows(t *testing.T) {
	client := tests.New(t)
	organization, admin, _ := importBase(t, client)

	existing := client.Create(factories.User)
	if err := model.Update(client.Context(), &existing, db.Values{"email": "existente@example.com"}); err != nil {
		t.Fatal(err)
	}

	preview, err := memberships.BuildPreview(client.Context(), &organization, &admin, []memberships.ImportRow{
		{Line: 2, Email: "nuevo@example.com", Name: "Nuevo"},
		{Line: 3, Email: "", Name: "Sin correo"},
		{Line: 4, Email: "existente@example.com", Name: "Existente"},
	})
	if err != nil {
		t.Fatal(err)
	}

	result, err := memberships.ConfirmImport(client.Context(), &organization, preview.Token, &admin, "")
	if err != nil {
		t.Fatal(err)
	}
	if result.Created != 2 || result.Invalid != 1 {
		t.Fatalf("resultado = %+v", result)
	}

	users, err := model.Query[models.User]().WhereEq("email", "existente@example.com").Count(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	if users != 1 {
		t.Fatalf("usuarios = %d, se esperaba 1", users)
	}

	invited, err := model.Query[models.OrganizationMembership]().
		WhereEq("organization_id", organization.ID).
		WhereEq("email", "nuevo@example.com").
		First(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	if invited.Status != models.MembershipPending {
		t.Fatalf("estado = %q, se esperaba pending", invited.Status)
	}

	active, err := model.Query[models.OrganizationMembership]().
		WhereEq("organization_id", organization.ID).
		WhereEq("email", "existente@example.com").
		First(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	if active.Status != models.MembershipActive {
		t.Fatalf("estado = %q, se esperaba active", active.Status)
	}
}

func TestImportPreviewIsIsolatedByOrganization(t *testing.T) {
	client := tests.New(t)
	organizationA, admin, _ := importBase(t, client)
	organizationB, _, _ := importBase(t, client)

	preview, err := memberships.BuildPreview(client.Context(), &organizationA, &admin, []memberships.ImportRow{
		{Line: 2, Email: "aislado@example.com", Name: "Aislado"},
	})
	if err != nil {
		t.Fatal(err)
	}

	_, err = memberships.ConfirmImport(client.Context(), &organizationB, preview.Token, &admin, "")
	if !errors.Is(err, memberships.ErrPreviewNotFound) {
		t.Fatalf("error = %v, se esperaba ErrPreviewNotFound", err)
	}

	count, err := model.Query[models.OrganizationMembership]().
		WhereEq("organization_id", organizationB.ID).
		Count(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	if count != 0 {
		t.Fatalf("membresías = %d, se esperaba 0", count)
	}
}

func TestBulkDeactivateMemberships(t *testing.T) {
	client := tests.New(t)
	organization, admin, program := importBase(t, client)

	membership := models.OrganizationMembership{
		BenefitProgramID: program.ID,
		OrganizationID:   organization.ID,
		Email:            "baja@example.com",
		Status:           models.MembershipActive,
	}
	if err := model.Create(client.Context(), &membership); err != nil {
		t.Fatal(err)
	}

	result, err := memberships.BulkDeactivate(client.Context(), &organization, []string{"baja@example.com", "no-existe@example.com"}, &admin, "")
	if err != nil {
		t.Fatal(err)
	}
	if result.Deactivated != 1 || len(result.Missing) != 1 {
		t.Fatalf("resultado = %+v", result)
	}

	fresh, err := model.Fresh(client.Context(), &membership)
	if err != nil {
		t.Fatal(err)
	}
	if fresh.Status != models.MembershipDeactivated {
		t.Fatalf("estado = %q, se esperaba deactivated", fresh.Status)
	}
}

func importBase(t *testing.T, client *laraveltest.Client) (models.Organization, models.User, models.BenefitProgram) {
	t.Helper()

	organization := models.Organization{
		Kind:            models.OrganizationCompany,
		TradeName:       "Empresa importación",
		LegalName:       "Empresa Importación SA",
		TaxID:           "800-" + str.Random(6),
		ContactName:     "Admin",
		Email:           str.Random(10) + "@example.com",
		Phone:           "0981000000",
		Status:          models.OrganizationActive,
		EnrollmentToken: str.Random(32),
	}
	if err := model.Create(client.Context(), &organization); err != nil {
		t.Fatal(err)
	}

	program := models.BenefitProgram{OrganizationID: organization.ID, Kind: models.ProgramEmployees, Name: "Empleados"}
	if err := model.Create(client.Context(), &program); err != nil {
		t.Fatal(err)
	}

	admin := client.Create(factories.User)
	role, err := model.Query[models.Role]().WhereEq("name", "org_admin").First(client.Context())
	if err != nil {
		role = models.Role{Name: "org_admin", Label: "Administrador empresarial"}
		if err := model.Create(client.Context(), &role); err != nil {
			t.Fatal(err)
		}
	}
	organizationID := organization.ID
	if err := model.Create(client.Context(), &models.UserRole{UserID: admin.ID, RoleID: role.ID, OrganizationID: &organizationID}); err != nil {
		t.Fatal(err)
	}

	return organization, admin, program
}
