// Package listener holds the cases of the listeners for a model's events.
package listener

import (
	"context"

	"go.laravel.com"
	"go.laravel.com/event"
	"go.laravel.com/model"
)

// A User is a model.
type User struct {
	ID   int64
	Name string
}

// UserCreated is another name of the event.
type UserCreated = model.Created[User]

// Runs counts the events that a listener got.
var Runs int

func run[E any](context.Context, E) error {
	Runs++

	return nil
}

// A Greeting is the job of a queued listener.
type Greeting struct{ Name string }

// Handle runs the job.
func (Greeting) Handle(context.Context) error {
	Runs++

	return nil
}

func renamed(ctx context.Context, e model.Updated[*User]) error { return run(ctx, e) }

func greet(e model.Created[User]) Greeting { return Greeting{e.Model.Name} }

func greetPointer(e model.Created[*User]) Greeting {
	return greet(model.Created[User]{Model: *e.Model})
}

// Listeners each give a listener. The oracle creates, updates, and deletes a User on
// an application with it.
var Listeners = []func() laravel.Listener{
	func() laravel.Listener {
		return laravel.Listen(run[model.Created[*User]]) // want `the listener for model\.Created\[\*listener\.User\] never runs, since the model package dispatches model\.Created\[listener\.User\]: declare the listener's event as model\.Created\[listener\.User\]$`
	},
	func() laravel.Listener {
		return laravel.Listen(renamed) // want `the listener for model\.Updated\[\*listener\.User\] never runs, since the model package dispatches model\.Updated\[listener\.User\]: declare the listener's event as model\.Updated\[listener\.User\]$`
	},
	func() laravel.Listener {
		return laravel.ListenAtDispatch(run[model.Deleted[*User]]) // want `the listener for model\.Deleted\[\*listener\.User\] never runs, since the model package dispatches model\.Deleted\[listener\.User\]: declare the listener's event as model\.Deleted\[listener\.User\]$`
	},
	func() laravel.Listener {
		return laravel.Listen(run[*UserCreated]) // want `the listener for \*listener\.UserCreated never runs, since the model package dispatches model\.Created\[listener\.User\]: declare the listener's event as model\.Created\[listener\.User\]$`
	},
	func() laravel.Listener {
		return laravel.Listen(run[model.Created[any]]) // want `the listener for model\.Created\[any\] never runs, since the model package dispatches only events of a model's struct: declare a listener for the event of each model, such as model\.Created\[models\.User\]$`
	},
	func() laravel.Listener {
		return laravel.ListenQueued(greetPointer) // want `the listener for model\.Created\[\*listener\.User\] never runs, since the model package dispatches model\.Created\[listener\.User\]: declare the listener's event as model\.Created\[listener\.User\]$`
	},
	func() laravel.Listener { return laravel.Listen(run[model.Created[User]]) },
	func() laravel.Listener { return laravel.Listen(run[UserCreated]) },
	func() laravel.Listener { return laravel.Listen(run[model.Updated[User]]) },
	func() laravel.Listener { return laravel.ListenAtDispatch(run[model.Deleted[User]]) },
	func() laravel.Listener { return laravel.Listen(run[any]) },
	func() laravel.Listener { return laravel.ListenQueued(greet) },
}

// Bound each give a listener of a dispatcher that a program makes itself. The oracle
// dispatches the events of a User to it.
var Bound = []func() event.Listener{
	func() event.Listener {
		return event.Listen(run[model.Created[*User]]) // want `the listener for model\.Created\[\*listener\.User\] never runs, since the model package dispatches model\.Created\[listener\.User\]: declare the listener's event as model\.Created\[listener\.User\]$`
	},
	func() event.Listener {
		return event.ListenAtDispatch(run[model.Deleted[**User]]) // want `the listener for model\.Deleted\[\*\*listener\.User\] never runs, since the model package dispatches model\.Deleted\[listener\.User\]: declare the listener's event as model\.Deleted\[listener\.User\]$`
	},
	func() event.Listener { return event.Listen(run[model.Created[User]]) },
	func() event.Listener { return event.ListenAtDispatch(run[model.Deleted[User]]) },
}
