package mailbody

import (
	"context"

	"go.laravel.com/mail"
	"go.laravel.com/notification"
)

// A test looks at the emails that the package sends, which changes none of them. So their
// bodies have a report under go vet too, which reads the tests with the package. Nobody
// runs it.
func looked(ctx context.Context) []string {
	message, _ := Drafted().(mail.Message)

	return []string{Welcome{}.Build(ctx).Subject, Quoted("Ann").Build(ctx).Subject, message.Subject}
}

// An email that a test makes and then reads itself has no report.
func made(ctx context.Context) string {
	messages := notification.Messages{Mail: mail.Message{From: mail.Addr("a@example.com"), Subject: "s", View: view, HTML: html}}

	return messages.Mail.Build(ctx).HTML
}
