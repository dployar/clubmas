package unit_test

import (
	"testing"

	"app/models"
	"app/policies"
)

func TestIsSuperadminAllowsSuperadmin(t *testing.T) {
	user := &models.User{ID: 1, IsSuperadmin: true}

	err := policies.IsSuperadmin()(t.Context(), user)
	if err != nil {
		t.Fatalf("superadministrador debería estar autorizado: %v", err)
	}
}

func TestIsSuperadminDeniesRegularUser(t *testing.T) {
	user := &models.User{ID: 2, IsSuperadmin: false}

	err := policies.IsSuperadmin()(t.Context(), user)
	if err == nil {
		t.Fatal("usuario sin rol de superadministrador no debería estar autorizado")
	}
}
