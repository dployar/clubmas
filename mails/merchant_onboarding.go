package mails

import "go.laravel.com/mail"

// MerchantOnboarding avisa que un comercio fue incorporado.
type MerchantOnboarding struct {
	Name         string
	MerchantName string
	URL          string
}

func (m MerchantOnboarding) Build() mail.Message {
	return mail.Message{
		Subject: "Tu comercio se sumó a Club Más",
		View:    "mails.merchant-onboarding",
		Data:    m,
	}
}
