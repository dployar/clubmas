package feature_test

import (
	"bytes"
	"fmt"
	"net/http"
	"strings"
	"testing"

	"go.laravel.com/model"
	"go.laravel.com/webtest"

	"app/database/factories"
	"app/models"
	"app/tests"
)

func TestPrivateAvatarMediaRequiresAuthorization(t *testing.T) {
	client := tests.New(t)
	owner := client.Create(factories.User)
	giveActiveMembership(t, client, owner)
	other := client.Create(factories.User)
	giveActiveMembership(t, client, other)

	client.ActingAs(&owner).From("/app/profile").Upload("/app/profile/avatar", nil, webtest.File{
		Field:   "avatar",
		Name:    "avatar.png",
		Content: avatarPNG(t),
	}).AssertRedirect("/app/profile")

	avatarPath := fmt.Sprintf("/media/avatars/user/%d/md", owner.ID)

	forbidden := client.ActingAs(&other).Get(avatarPath)
	if forbidden.Status != http.StatusForbidden {
		t.Fatalf("otro usuario debe recibir 403, se obtuvo %d", forbidden.Status)
	}

	allowed := client.ActingAs(&owner).Get(avatarPath)
	if allowed.Status != http.StatusOK {
		t.Fatalf("el propietario debe recibir su avatar, status=%d body=%s", allowed.Status, allowed.Body)
	}
	if allowed.Header.Get("Content-Type") != "image/png" {
		t.Fatalf("Content-Type inesperado: %q", allowed.Header.Get("Content-Type"))
	}
	if !strings.Contains(strings.ToLower(allowed.Header.Get("Cache-Control")), "private") {
		t.Fatalf("el avatar privado no debe cachearse públicamente: %q", allowed.Header.Get("Cache-Control"))
	}
	if !strings.Contains(allowed.Header.Get("Vary"), "Cookie") {
		t.Fatalf("la respuesta privada debe variar por Cookie: %q", allowed.Header.Get("Vary"))
	}
	if !bytes.HasPrefix([]byte(allowed.Body), []byte("\x89PNG\r\n\x1a\n")) {
		t.Fatal("la respuesta debe ser la imagen PNG del almacén")
	}

	superadmin := client.Create(factories.User, func(user *models.User) {
		user.IsSuperadmin = true
	})
	if res := client.ActingAs(&superadmin).Get(avatarPath); res.Status != http.StatusOK {
		t.Fatalf("superadmin debe poder ver el avatar autorizado, status=%d", res.Status)
	}
}

func TestAvatarMediaRejectsAnonymousVisitor(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)
	if err := model.Update(client.Context(), &user, map[string]any{"avatar_public_id": "nonify/development/users/avatars/abc"}); err != nil {
		t.Fatal(err)
	}
	client.Get(fmt.Sprintf("/media/avatars/user/%d/md", user.ID)).AssertRedirect("/login")
}

func TestOrganizationAvatarMediaRequiresMembershipOrRole(t *testing.T) {
	client := tests.New(t)
	organization, program := createOrganizationBase(t, client)
	admin := createOrganizationAdmin(t, client, organization)
	outsider := client.Create(factories.User)
	giveActiveMembership(t, client, outsider)

	client.ActingAs(&admin).From("/organization").Upload("/organization/avatar", nil, webtest.File{
		Field:   "avatar",
		Name:    "org.png",
		Content: avatarPNG(t),
	}).AssertRedirect("/organization")
	fresh, err := model.Query[models.Organization]().WhereEq("id", organization.ID).First(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	if fresh.AvatarPublicID == nil {
		t.Fatal("la organización debe tener avatar guardado")
	}

	avatarPath := fmt.Sprintf("/media/avatars/organization/%d/lg", organization.ID)

	if res := client.ActingAs(&outsider).Get(avatarPath); res.Status != http.StatusForbidden {
		t.Fatalf("un usuario sin relación con la organización debe recibir 403, obtuvo %d", res.Status)
	}
	if res := client.ActingAs(&admin).Get(avatarPath); res.Status != http.StatusOK {
		t.Fatalf("el administrador debe recibir el avatar de su organización, status=%d", res.Status)
	}
	if res := client.ActingAs(&admin).Get(fmt.Sprintf("/media/avatars/organization/%d/xx", organization.ID)); res.Status != http.StatusNotFound {
		t.Fatalf("tamaño inválido debe responder 404, obtuvo %d", res.Status)
	}

	// Un miembro activo de la organización también está autorizado.
	member := client.Create(factories.User)
	if res := client.ActingAs(&member).Get(avatarPath); res.Status != http.StatusForbidden {
		t.Fatalf("sin membresía el usuario debe seguir recibiendo 403, obtuvo %d", res.Status)
	}
	organizationMembership := models.OrganizationMembership{
		BenefitProgramID: program.ID,
		OrganizationID:   organization.ID,
		UserID:           &member.ID,
		Email:            member.Email,
		Status:           models.MembershipActive,
	}
	if err := model.Create(client.Context(), &organizationMembership); err != nil {
		t.Fatal(err)
	}
	if res := client.ActingAs(&member).Get(avatarPath); res.Status != http.StatusOK {
		t.Fatalf("un miembro activo debe recibir el avatar de la organización, obtuvo %d", res.Status)
	}
}
