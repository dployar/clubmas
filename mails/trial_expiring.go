package mails

import (
	"time"

	"go.laravel.com/mail"
)

// TrialExpiring avisa que la prueba gratuita está por terminar.
type TrialExpiring struct {
	Name             string
	OrganizationName string
	URL              string
	EndsAt           time.Time
}

func (m TrialExpiring) Build() mail.Message {
	return mail.Message{
		Subject: "Tu prueba de Club Más está por terminar",
		View:    "mails.trial-expiring",
		Data:    m,
	}
}
