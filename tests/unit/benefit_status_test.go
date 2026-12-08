package unit_test

import (
	"testing"
	"time"

	"app/models"
)

func TestBenefitStatusTransitions(t *testing.T) {
	cases := []struct {
		from string
		to   string
		want bool
	}{
		{models.BenefitDraft, models.BenefitPendingApproval, true},
		{models.BenefitDraft, models.BenefitPublished, false},
		{models.BenefitPendingApproval, models.BenefitPublished, true},
		{models.BenefitPendingApproval, models.BenefitRejected, true},
		{models.BenefitPublished, models.BenefitSuspended, true},
		{models.BenefitPublished, models.BenefitPendingApproval, true},
		{models.BenefitSuspended, models.BenefitPublished, true},
		{models.BenefitRejected, models.BenefitPublished, false},
		{models.BenefitArchived, models.BenefitPublished, false},
	}

	for _, c := range cases {
		benefit := models.Benefit{Status: c.from}
		if got := benefit.CanTransitionTo(c.to); got != c.want {
			t.Errorf("%s -> %s = %v, se esperaba %v", c.from, c.to, got, c.want)
		}
	}
}

func TestBenefitAvailability(t *testing.T) {
	now := time.Now()
	future := now.Add(time.Hour)
	past := now.Add(-time.Hour)

	published := models.Benefit{Status: models.BenefitPublished, EndsAt: future}
	if !published.IsAvailable(true, now) {
		t.Error("un beneficio publicado, vigente y de comercio activo debe estar disponible")
	}

	inactiveMerchant := models.Benefit{Status: models.BenefitPublished, EndsAt: future}
	if inactiveMerchant.IsAvailable(false, now) {
		t.Error("un comercio inactivo no debe mostrarse disponible")
	}

	expired := models.Benefit{Status: models.BenefitPublished, EndsAt: past}
	if expired.IsAvailable(true, now) {
		t.Error("un beneficio vencido no debe mostrarse disponible")
	}

	pending := models.Benefit{Status: models.BenefitPendingApproval, EndsAt: future}
	if pending.IsAvailable(true, now) {
		t.Error("un beneficio sin aprobar no debe mostrarse disponible")
	}
}
