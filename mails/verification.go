package mails

import "go.laravel.com/mail"

const transactionalReplyTo = "beneficios@nonify.app"

type VerifyEmail struct {
	Name string
	URL  string
}

func (m VerifyEmail) Build() mail.Message {
	return mail.Message{
		ReplyTo: []mail.Address{{Email: transactionalReplyTo}},
		Subject: "Verificá tu correo",
		View:    "mails.verify-email",
		Data:    m,
	}
}
