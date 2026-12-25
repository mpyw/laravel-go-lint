// Package faked is imported only by a test of package listing. Its list hides no report
// there, and its dispatch gives none.
package faked

import (
	"context"

	"go.laravel.com"
	"go.laravel.com/queue"

	"example.com/app/queue/unknown/sender"
)

// Register lists the pointer that package sender dispatches.
func Register(app *laravel.Registrar) { app.Jobs(&sender.Digest{}) }

// Send dispatches the form that no list has.
func Send(ctx context.Context) error { return queue.DispatchSync(ctx, &sender.Fine{ID: 1}) }
