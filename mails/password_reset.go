package mails

import "go.laravel.com/mail"

type ResetPassword struct {
	Name string
	URL  string
}

func (m ResetPassword) Build() mail.Message {
	return mail.Message{
		ReplyTo: []mail.Address{{Email: transactionalReplyTo}},
		Subject: "Restablecé tu contraseña",
		View:    "mails.reset-password",
		Data:    m,
	}
}
