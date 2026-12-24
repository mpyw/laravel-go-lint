package listed

import (
	"go.laravel.com"
	"go.laravel.com/workflow"
)

// A Runner is what a workflow is.
type Runner interface {
	Handle(run *workflow.Run) error
}

// Chosen isn't the list that it starts as.
var Chosen = []any{Pointed{}}

func init() { Chosen = []any{Onboard{}} }

// Settings has a field with the name of one of laravel.Options.
type Settings struct{ Workflows []any }

func pair() (Pointed, Pointed) { return Pointed{}, Pointed{} }

func generic[T any](app *laravel.Registrar, value T) {
	type local struct{ Value T }
	app.Workflows(value, Box[T]{}, local{})
}

// Unsure are lists that may hold workflows that can run, or whose values aren't
// shown where they are given. The framework refuses most of them.
func Unsure(app *laravel.Registrar, value any, runner Runner, workflows []any) {
	app.Workflows(value, runner, any(Pointed{}))
	app.Workflows(workflows...)
	app.Workflows([]any{Pointed{}}...)
	app.Workflows(pair())
	generic(app, 1)

	_ = laravel.Options{Workflows: workflows}
	_ = laravel.Options{Workflows: Chosen}
	_ = laravel.Options{Workflows: append(All, Pointed{})}
	_ = laravel.Options{Workflows: nil}
	_ = []*laravel.Options{{Workflows: []any{Pointed{}}}}
	var options laravel.Options
	options.Workflows = []any{Pointed{}}

	// These are no workflows.
	_ = laravel.Options{Jobs: []any{Pointed{}, nil}}
	_ = Settings{Workflows: []any{Pointed{}}}
	app.Jobs(Pointed{})

	_, _ = workflow.New(workflow.Config{Workflows: []any{Pointed{}}})
}
