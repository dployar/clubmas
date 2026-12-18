package feature_test

import (
	"bytes"
	"image"
	"image/color"
	"image/png"
	"testing"

	"go.laravel.com/model"
	"go.laravel.com/webtest"

	"app/database/factories"
	"app/models"
	"app/tests"
)

func avatarPNG(t *testing.T) []byte {
	t.Helper()

	img := image.NewRGBA(image.Rect(0, 0, 4, 4))
	img.Set(1, 1, color.RGBA{R: 26, G: 122, B: 61, A: 255})

	var buffer bytes.Buffer
	if err := png.Encode(&buffer, img); err != nil {
		t.Fatal(err)
	}

	return buffer.Bytes()
}

func TestUsersCanUploadAndRemoveTheirAvatar(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)
	giveActiveMembership(t, client, user)

	client.ActingAs(&user).From("/app/profile").Upload("/app/profile/avatar", nil, webtest.File{
		Field:   "avatar",
		Name:    "avatar.png",
		Content: avatarPNG(t),
	}).AssertRedirect("/app/profile")

	fresh, err := model.Fresh(client.Context(), &user)
	if err != nil {
		t.Fatal(err)
	}
	if fresh.AvatarPublicID == nil || *fresh.AvatarPublicID == "" {
		t.Fatal("se esperaba guardar el identificador del avatar")
	}

	client.ActingAs(&user).From("/app/profile").Delete("/app/profile/avatar").AssertRedirect("/app/profile")

	fresh, err = model.Fresh(client.Context(), &user)
	if err != nil {
		t.Fatal(err)
	}
	if fresh.AvatarPublicID != nil {
		t.Fatalf("el avatar debería haberse eliminado, quedó %q", *fresh.AvatarPublicID)
	}
}

func TestAvatarUploadRejectsInvalidFiles(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)
	giveActiveMembership(t, client, user)

	client.ActingAs(&user).From("/app/profile").Upload("/app/profile/avatar", nil, webtest.File{
		Field:   "avatar",
		Name:    "nota.txt",
		Content: []byte("esto no es una imagen"),
	}).AssertInvalid("avatar")

	fresh, err := model.Fresh(client.Context(), &user)
	if err != nil {
		t.Fatal(err)
	}
	if fresh.AvatarPublicID != nil {
		t.Fatal("un archivo inválido no debe modificar el avatar")
	}
}

func TestProfileSharesAvatarProps(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)
	giveActiveMembership(t, client, user)

	publicID := "clubmas/users/1/abc"
	if err := model.Update(client.Context(), &user, map[string]any{"avatar_public_id": publicID}); err != nil {
		t.Fatal(err)
	}

	client.ActingAs(&user).Get("/app/profile").
		AssertInertia("Beneficiary/Profile").
		AssertInertiaMatches(func(props *webtest.JSON) {
			props.Scope("avatar", func(avatar *webtest.JSON) {
				avatar.
					Equals("has_image", true).
					Missing("public_id").
					Etc()
			})
			props.Missing("auth.user.avatar_public_id")
			props.Etc()
		})
}

func TestUnverifiedUsersCannotChangeAvatar(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User, func(u *models.User) {
		u.EmailVerifiedAt = nil
	})

	client.ActingAs(&user).From("/app/profile").Upload("/app/profile/avatar", nil, webtest.File{
		Field:   "avatar",
		Name:    "avatar.png",
		Content: avatarPNG(t),
	}).AssertRedirect("/verify-email")
}
