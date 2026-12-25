// Package opened holds an email that is read out of its mail.Mailable, and changed.
package opened

import (
	"go.laravel.com/mail"
	"go.laravel.com/notification"
)

func welcome() mail.Mailable {
	return mail.Message{From: mail.Addr("a@example.com"), Subject: "s", View: "mails.shipped", HTML: "<p>html</p>"}
}

// Welcome sends the HTML of welcome.
func Welcome() mail.Mailable {
	message := welcome().(mail.Message)
	message.View = ""

	return message
}

// Paid sends the HTML of an email that is in a notification.Messages.
func Paid() mail.Mailable {
	messages := notification.Messages{Mail: mail.Message{From: mail.Addr("a@example.com"), Subject: "s", View: "mails.shipped", HTML: "<p>html</p>"}}
	message := messages.Mail.(mail.Message)
	message.View = ""

	return message
}
