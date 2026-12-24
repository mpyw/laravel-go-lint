package listener

import (
	"context"

	"go.laravel.com"
	"go.laravel.com/event"
	"go.laravel.com/model"
)

// The oracle runs nothing of this file.

// A Draft is a model whose event the package dispatches itself, with a pointer.
type Draft struct{ ID int64 }

// Import dispatches the event of a draft that it wrote in another way.
func Import(ctx context.Context, draft *Draft) error {
	return event.Dispatch(ctx, model.Created[*Draft]{Model: draft})
}

// Drafts listens for it.
var Drafts = laravel.Listen(run[model.Created[*Draft]])

// Created is an event of the application's own.
type Created[T any] struct{ Model T }

// Own listens for other events than the model package's.
var Own = []laravel.Listener{
	laravel.Listen(run[Created[*User]]),
	laravel.Listen(run[*User]),
	laravel.Listen(run[string]),
}

// watch listens for the events of any model. The type may be a struct.
func watch[T any]() []laravel.Listener {
	return []laravel.Listener{
		laravel.Listen(run[model.Created[T]]),
		laravel.Listen(run[model.Created[*T]]), // want `the listener for model\.Created\[\*T\] never runs: the model package dispatches model\.Created\[T\]$`
	}
}

// Watched are the listeners of a user.
var Watched = watch[User]()
