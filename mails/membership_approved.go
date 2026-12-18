package mails

import "go.laravel.com/mail"

// MembershipApproved avisa que la solicitud de afiliación fue aprobada.
type MembershipApproved struct {
	Name             string
	OrganizationName string
	URL              string
}

func (m MembershipApproved) Build() mail.Message {
	return mail.Message{
		ReplyTo: []mail.Address{{Email: transactionalReplyTo}},
		Subject: "Tu membresía en " + m.OrganizationName + " fue aprobada",
		View:    "mails.membership-approved",
		Data:    m,
	}
}
