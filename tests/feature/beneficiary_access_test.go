package feature_test

import (
	"testing"

	"app/database/factories"
	"app/tests"
)

func TestPortalRequiresAnActiveMembership(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)

	client.ActingAs(&user).Get("/app").AssertForbidden()

	giveActiveMembership(t, client, user)
	client.ActingAs(&user).Get("/app").AssertOK()
}
