package mails

import (
	"context"

	"go.laravel.com/mail"
)

// A test sends an email, which isn't what the application does. Nobody runs it.
func sent(ctx context.Context) error { return mail.Send(ctx, &Invoice{}) }
