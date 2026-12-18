package mails

import (
	"time"

	"go.laravel.com/mail"
)

// OrganizationInvitation invita a una persona a sumarse a una institución.
type OrganizationInvitation struct {
	Name             string
	OrganizationName string
	URL              string
	ExpiresAt        time.Time
}

func (m OrganizationInvitation) Build() mail.Message {
	return mail.Message{
		ReplyTo: []mail.Address{{Email: transactionalReplyTo}},
		Subject: "Invitación a " + m.OrganizationName,
		View:    "mails.organization-invitation",
		Data:    m,
	}
}
