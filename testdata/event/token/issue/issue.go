// Package issue logs in the owner of a token. auth.Via dispatches no event, so the package
// does.
package issue

import (
	"context"

	"go.laravel.com/auth"
	"go.laravel.com/event"
	"go.laravel.com/model"

	"example.com/app/event/token"
)

// LoggedIn is another name of the event.
type LoggedIn = auth.LoggedIn[*token.Owner]

// Login dispatches the event with a pointer.
func Login(ctx context.Context, owner *token.Owner) error {
	if err := event.Dispatch(ctx, model.Updated[*token.Owner]{Model: owner}); err != nil {
		return err
	}
	if err := event.Dispatch(ctx, &auth.LoggedOut[token.Owner]{User: *owner}); err != nil {
		return err
	}

	return event.Dispatch(ctx, LoggedIn{User: owner})
}
