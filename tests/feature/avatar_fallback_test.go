package feature_test

import (
	"testing"

	"go.laravel.com/webtest"

	"app/tests"
)

func TestAvatarPropsProvideFallbackWithoutImage(t *testing.T) {
	client := tests.New(t)
	organization, _ := createOrganizationBase(t, client)
	admin := createOrganizationAdmin(t, client, organization)

	client.ActingAs(&admin).Get("/organization").
		AssertInertia("Organization/Dashboard").
		AssertInertiaMatches(func(props *webtest.JSON) {
			props.Scope("avatar", func(avatar *webtest.JSON) {
				avatar.
					Equals("has_image", false).
					Equals("public_id", "").
					Etc()
			})
			props.Etc()
		})
}
