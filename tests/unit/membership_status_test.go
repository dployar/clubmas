package unit_test

import (
	"testing"

	"app/models"
)

func TestOnlyActiveMembershipAllowsCoupons(t *testing.T) {
	statuses := []string{
		models.MembershipPending,
		models.MembershipActive,
		models.MembershipSuspended,
		models.MembershipDeactivated,
		models.MembershipExpired,
	}

	for _, status := range statuses {
		membership := models.OrganizationMembership{Status: status}
		want := status == models.MembershipActive

		if got := membership.CanUseCoupons(); got != want {
			t.Fatalf("estado %q: CanUseCoupons() = %v, se esperaba %v", status, got, want)
		}
	}
}
