package mails

import "go.laravel.com/mail"

type VerifyEmail struct {
	Name string
	URL  string
}

func (m VerifyEmail) Build() mail.Message {
	return mail.Message{
		Subject: "Verificá tu correo",
		View:    "mails.verify-email",
		Data:    m,
	}
}
