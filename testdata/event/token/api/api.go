// Package api imports the package that dispatches the event.
package api

import (
	"context"

	"example.com/app/event/token"
	"example.com/app/event/token/issue"
)

// Visit logs in the owner of a token.
func Visit(ctx context.Context, owner *token.Owner) error { return issue.Login(ctx, owner) }
