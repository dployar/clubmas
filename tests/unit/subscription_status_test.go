package unit_test

import (
	"testing"
	"time"

	"app/models"
)

func TestSubscriptionEffectiveStatus(t *testing.T) {
	now := time.Now()
	past := now.Add(-time.Hour)
	future := now.Add(time.Hour)

	trialing := models.Subscription{Status: models.SubscriptionTrialing, TrialEndsAt: &future}
	if got := trialing.EffectiveStatus(now); got != models.SubscriptionTrialing {
		t.Fatalf("estado = %q, se esperaba trialing", got)
	}
	if !trialing.IsEnabled(now) {
		t.Fatal("una prueba vigente habilita los beneficios")
	}

	expired := models.Subscription{Status: models.SubscriptionTrialing, TrialEndsAt: &past}
	if got := expired.EffectiveStatus(now); got != models.SubscriptionExpired {
		t.Fatalf("estado = %q, se esperaba expired", got)
	}
	if expired.IsEnabled(now) {
		t.Fatal("una prueba vencida no habilita los beneficios")
	}

	accepted := models.Subscription{Status: models.SubscriptionTrialing, TrialEndsAt: &past, CommercialAcceptanceAt: &past}
	if got := accepted.EffectiveStatus(now); got != models.SubscriptionTrialing {
		t.Fatalf("con aceptación comercial el estado = %q, se esperaba trialing", got)
	}

	for _, status := range []string{models.SubscriptionPending, models.SubscriptionSuspended, models.SubscriptionCancelled} {
		subscription := models.Subscription{Status: status}
		if subscription.IsEnabled(now) {
			t.Fatalf("estado %q no debe habilitar beneficios", status)
		}
	}
}

func TestSubscriptionTransitions(t *testing.T) {
	pending := models.Subscription{Status: models.SubscriptionPending}
	if !pending.CanTransitionTo(models.SubscriptionTrialing) {
		t.Fatal("pending debe poder pasar a trialing")
	}
	if pending.CanTransitionTo(models.SubscriptionActive) {
		t.Fatal("pending no debe poder pasar directo a active")
	}

	active := models.Subscription{Status: models.SubscriptionActive}
	if !active.CanTransitionTo(models.SubscriptionSuspended) {
		t.Fatal("active debe poder suspenderse")
	}

	suspended := models.Subscription{Status: models.SubscriptionSuspended}
	if !suspended.CanTransitionTo(models.SubscriptionActive) {
		t.Fatal("suspended debe poder reactivarse")
	}
}
