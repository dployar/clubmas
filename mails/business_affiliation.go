package mails

import "go.laravel.com/mail"

// BusinessAffiliation avisa que una empresa fue aprobada para sumarse.
type BusinessAffiliation struct {
	Name      string
	TradeName string
	URL       string
}

func (m BusinessAffiliation) Build() mail.Message {
	return mail.Message{
		ReplyTo: []mail.Address{{Email: transactionalReplyTo}},
		Subject: "Tu empresa fue aprobada para Nonify",
		View:    "mails.business-affiliation",
		Data:    m,
	}
}
