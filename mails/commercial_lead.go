package mails

import (
	"go.laravel.com/mail"

	"app/models"
)

// NewCommercialLead notifica al equipo comercial una solicitud de demo.
type NewCommercialLead struct {
	Lead     models.CommercialLead
	AdminURL string
}

func (m NewCommercialLead) Build() mail.Message {
	return mail.Message{
		ReplyTo: []mail.Address{{Name: m.Lead.ContactName, Email: m.Lead.Email}},
		Subject: "Nueva solicitud de demostración — Nonify",
		View:    "mails.commercial-lead-notification",
		Data:    m,
	}
}

// CommercialLeadReceived confirma al solicitante que su pedido fue recibido.
type CommercialLeadReceived struct {
	Name       string
	TradeName  string
	PrivacyURL string
}

func (m CommercialLeadReceived) Build() mail.Message {
	return mail.Message{
		ReplyTo: []mail.Address{{Email: "hola@nonify.app"}},
		Subject: "Recibimos tu solicitud de demostración de Nonify",
		View:    "mails.commercial-lead-confirmation",
		Data:    m,
	}
}
