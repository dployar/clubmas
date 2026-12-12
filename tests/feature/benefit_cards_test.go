package feature_test

import (
	"testing"

	"go.laravel.com/model"
	"go.laravel.com/webtest"

	"app/tests"
)

func TestBenefitCardsIncludeMerchantAvatarAndName(t *testing.T) {
	client := tests.New(t)
	user, _, merchant, _, _, _ := redemptionFixture(t, client)

	publicID := "clubmas/merchants/" + "1" + "/foto"
	if err := model.Update(client.Context(), &merchant, map[string]any{"avatar_public_id": publicID}); err != nil {
		t.Fatal(err)
	}

	client.ActingAs(&user).Get("/app/benefits").
		AssertInertia("Beneficiary/Benefits/Index").
		AssertInertiaMatches(func(props *webtest.JSON) {
			props.Scope("merchant_avatars", func(avatars *webtest.JSON) {
				avatars.Scope(itoa(merchant.ID), func(avatar *webtest.JSON) {
					avatar.Equals("has_image", true).Equals("public_id", publicID).Etc()
				})
				avatars.Etc()
			})
			props.First("benefits", func(benefit *webtest.JSON) {
				benefit.Scope("merchant", func(m *webtest.JSON) {
					m.Equals("name", merchant.Name).Etc()
				})
				benefit.Etc()
			})
			props.Etc()
		})
}

func itoa(value int64) string {
	if value == 0 {
		return "0"
	}

	digits := []byte{}
	for value > 0 {
		digits = append([]byte{byte('0' + value%10)}, digits...)
		value /= 10
	}

	return string(digits)
}
