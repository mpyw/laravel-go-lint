// Package unknown holds the cases of the jobs that an application lists in one form,
// a value or a pointer, and dispatches in another.
package unknown

import (
	"context"

	"go.laravel.com"
	"go.laravel.com/queue"
)

// These can run in both forms.
type (
	Mail   struct{ ID int64 }
	Push   struct{ ID int64 }
	Sms    struct{ ID int64 }
	Fax    struct{ ID int64 }
	Letter struct{ ID int64 }
	Call   struct{ ID int64 }
	Import struct{ ID int64 }
	Tuned  struct{ ID int64 }
)

// Handle runs the job.
func (Mail) Handle(context.Context) error { return nil }

// Handle runs the job.
func (Push) Handle(context.Context) error { return nil }

// Handle runs the job.
func (Sms) Handle(context.Context) error { return nil }

// Handle runs the job.
func (Fax) Handle(context.Context) error { return nil }

// Handle runs the job.
func (Letter) Handle(context.Context) error { return nil }

// Handle runs the job.
func (Call) Handle(context.Context) error { return nil }

// JobName names the job in both forms.
func (Call) JobName() string { return "call" }

// Handle runs the job.
func (Import) Handle(context.Context) error { return nil }

// Handle runs the job.
func (Tuned) Handle(context.Context) error { return nil }

// JobOptions is a method of the pointer, so only a job that is listed as one has it.
// The report on the dispatch is the only one.
func (*Tuned) JobOptions() queue.Options { return queue.Options{Tries: 3} }

// A Report is a callback.
type Report struct{}

// Then runs when the jobs have run.
func (Report) Then(context.Context) error { return nil }

// Catch runs when a job fails.
func (Report) Catch(context.Context, error) error { return nil }

// A Sent is a callback that is listed as it is given.
type Sent struct{}

// Then runs when the jobs have run.
func (*Sent) Then(context.Context) error { return nil }

// All is a list as make:job writes it.
var All = []any{Push{}, &Sms{}}

type register func(*laravel.Registrar)

func (r register) Register(app *laravel.Registrar) error {
	r(app)

	return nil
}

func inLiteral() laravel.Options {
	return laravel.Options{Jobs: []any{Mail{}, Tuned{}, Report{}, &Sent{}, &Letter{}}}
}

func inVariable() laravel.Options { return laravel.Options{Jobs: All} }

func inPackage() laravel.Options {
	return laravel.Options{Packages: []laravel.Package{register(func(app *laravel.Registrar) { app.Jobs(Fax{}, Call{}, Import{}) })}}
}

// A Case dispatches on an application with Options. Job is the one in the form that
// the application doesn't know, or nil.
type Case struct {
	Options func() laravel.Options
	Job     any
	Run     func(ctx context.Context) error
}

// Cases are the dispatches.
var Cases = []Case{
	{inLiteral, &Mail{}, func(ctx context.Context) error {
		_, err := queue.Dispatch(ctx, &Mail{ID: 1}) // want `\*unknown\.Mail isn't a job the application knows: add \*unknown\.Mail\{\} to laravel\.Options\.Jobs(?<hint> \(the list has unknown\.Mail\{\}, and can't have both: dispatch that\))$`
		return err
	}},
	{inLiteral, &Mail{}, func(ctx context.Context) error {
		_, err := queue.Bulk(ctx, []*Mail{{ID: 1}, {ID: 2}}) // want `\*unknown\.Mail isn't a job the application knows: add \*unknown\.Mail\{\} to laravel\.Options\.Jobs(?<hint> \(the list has unknown\.Mail\{\}, and can't have both: dispatch that\))$`
		return err
	}},
	{inLiteral, Letter{}, func(ctx context.Context) error {
		return queue.DispatchSync(ctx, Letter{}) // want `unknown\.Letter isn't a job the application knows: add unknown\.Letter\{\} to laravel\.Options\.Jobs(?<hint> \(the list has &unknown\.Letter\{\}, and can't have both: dispatch that\))$`
	}},
	{inLiteral, &Tuned{}, func(ctx context.Context) error {
		_, err := queue.NewChain(Mail{}, &Tuned{}).Dispatch(ctx) // want `\*unknown\.Tuned isn't a job the application knows: add \*unknown\.Tuned\{\} to laravel\.Options\.Jobs(?<hint> \(the list has unknown\.Tuned\{\}, and can't have both: dispatch that\))$`
		return err
	}},
	{inLiteral, &Report{}, func(ctx context.Context) error {
		_, err := queue.NewBatch(Mail{}).Then(&Report{}).Dispatch(ctx) // want `\*unknown\.Report isn't a job the application knows: add \*unknown\.Report\{\} to laravel\.Options\.Jobs(?<hint> \(the list has unknown\.Report\{\}, and can't have both: give that\))$`
		return err
	}},
	{inLiteral, &Report{}, func(ctx context.Context) error {
		_, err := queue.NewChain(Mail{}).Catch(&Report{}).Dispatch(ctx) // want `\*unknown\.Report isn't a job the application knows: add \*unknown\.Report\{\} to laravel\.Options\.Jobs(?<hint> \(the list has unknown\.Report\{\}, and can't have both: give that\))$`
		return err
	}},
	{inVariable, &Push{}, func(ctx context.Context) error {
		_, err := queue.Dispatch(ctx, &Push{ID: 1}) // want `\*unknown\.Push isn't a job the application knows: add \*unknown\.Push\{\} to laravel\.Options\.Jobs(?<hint> \(the list has unknown\.Push\{\}, and can't have both: dispatch that\))$`
		return err
	}},
	{inVariable, Sms{}, func(ctx context.Context) error {
		_, err := queue.Dispatch(ctx, Sms{ID: 1}) // want `unknown\.Sms isn't a job the application knows: add unknown\.Sms\{\} to laravel\.Options\.Jobs(?<hint> \(the list has &unknown\.Sms\{\}, and can't have both: dispatch that\))$`
		return err
	}},
	{inPackage, &Fax{}, func(ctx context.Context) error {
		_, err := queue.Dispatch(ctx, &Fax{ID: 1}) // want `\*unknown\.Fax isn't a job the application knows: add \*unknown\.Fax\{\} to laravel\.Options\.Jobs(?<hint> \(the list has unknown\.Fax\{\}, and can't have both: dispatch that\))$`
		return err
	}},
	{inPackage, &Call{}, func(ctx context.Context) error {
		_, err := queue.Dispatch(ctx, &Call{ID: 1}) // want `\*unknown\.Call isn't a job the application knows: add \*unknown\.Call\{\} to laravel\.Options\.Jobs(?<hint> \(the list has unknown\.Call\{\}, and can't have both: dispatch that\))$`
		return err
	}},

	// The application knows these.
	{inLiteral, nil, func(ctx context.Context) error {
		_, err := queue.NewBatch(Mail{}, &Letter{}).Then(Report{}, &Sent{}).Dispatch(ctx)
		return err
	}},
	{inVariable, nil, func(ctx context.Context) error {
		_, err := queue.Bulk(ctx, Push{ID: 1}, &Sms{ID: 1})
		return err
	}},
	{inPackage, nil, func(ctx context.Context) error {
		_, err := queue.Dispatch(ctx, Import{ID: 1})
		return err
	}},
}
