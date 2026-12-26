// Package handle holds the cases of the values that are dispatched as jobs.
package handle

import (
	"context"
	"log/slog"

	"go.laravel.com"
	"go.laravel.com/queue"
	"go.laravel.com/schedule"

	"example.com/app/queue/shared"
)

// A Send can run.
type Send struct{ To string }

// Handle runs the job.
func (Send) Handle(context.Context) error { return nil }

// A Pointed can't: only its pointer has a Handle method.
type Pointed struct{ ID int64 }

// Handle runs the job.
func (*Pointed) Handle(context.Context) error { return nil }

// A Holder gets its Handle method from a value that it embeds.
type Holder struct{ Pointed }

// A Linked gets its Handle method from a pointer that it embeds.
type Linked struct{ *Pointed }

// An Own has a Handle method of its own, before the one that it embeds.
type Own struct{ Pointed }

// Handle runs the job.
func (Own) Handle(context.Context) error { return nil }

// A Hidden has one too, which hides the one that it embeds.
type Hidden struct{ Send }

// Handle runs the job.
func (*Hidden) Handle(context.Context) error { return nil }

// A Box is generic.
type Box[T any] struct{ Value T }

// Handle runs the job.
func (*Box[T]) Handle(context.Context) error { return nil }

// A Crate is too, and can run.
type Crate[T any] struct{ Value T }

// Handle runs the job.
func (Crate[T]) Handle(context.Context) error { return nil }

// Context is another name of the framework's type.
type Context = context.Context

// An Aliased can run.
type Aliased struct{}

// Handle runs the job.
func (Aliased) Handle(Context) error { return nil }

// The Handle methods of these have another signature.
type (
	Bare     struct{}
	Silent   struct{}
	Spread   struct{}
	Told     struct{}
	Mapped   struct{}
	Answered struct{}
)

// Handle takes no context.
func (Bare) Handle() error { return nil }

// Handle returns nothing.
func (Silent) Handle(context.Context) {}

// Handle takes any number of contexts.
func (Spread) Handle(...context.Context) error { return nil }

// Handle takes a string too.
func (Told) Handle(context.Context, string) error { return nil }

// Handle takes a map.
func (Mapped) Handle(map[string]any) error { return nil }

// Handle returns a value too.
func (*Answered) Handle(context.Context) (int, error) { return 0, nil }

// A Bared has a Handle method for a purpose of its own.
type Bared interface{ Handle() error }

// These get their Handle method from another type: one of this package, an interface, and
// one that the application can't edit.
type (
	Nested struct{ Bare }
	Picked struct{ Bared }
	Relay  struct{ slog.Handler }
)

// A Typed has a generic Handle method, which reflect doesn't list.
type Typed struct{}

// Handle runs the job.
func (Typed) Handle[T any](context.Context) error { return nil }

// A User has no Handle method.
type User struct{ ID int64 }

// Batch is a list of jobs whose type has a name, so it is a job itself.
type Batch []Send

// Handle runs the job.
func (Batch) Handle(context.Context) error { return nil }

// Sends is a list of jobs, and no job itself.
type Sends []Send

// Words is a list of something else.
type Words []string

// Mixed is a list of what may be jobs.
type Mixed []any

// These are callbacks.
type (
	Then         struct{}
	ThenBatch    struct{}
	Catch        struct{}
	CatchBatch   struct{}
	Finally      struct{}
	FinallyBatch struct{}
)

// Then is called once the jobs have run.
func (Then) Then(context.Context) error { return nil }

// Then is given the batch.
func (ThenBatch) Then(context.Context, *queue.Batch) error { return nil }

// Catch is called when a job fails.
func (Catch) Catch(context.Context, error) error { return nil }

// Catch is given the batch.
func (CatchBatch) Catch(context.Context, *queue.Batch, error) error { return nil }

// Finally is called at the end.
func (Finally) Finally(context.Context) error { return nil }

// Finally is given the batch.
func (FinallyBatch) Finally(context.Context, *queue.Batch) error { return nil }

// An Ending is a callback for two places.
type Ending struct{}

// Then is called when each job is done.
func (Ending) Then(context.Context) error { return nil }

// Finally is called after that.
func (Ending) Finally(context.Context) error { return nil }

// A Later has a Then method that no batch can call.
type Later struct{}

// Then takes no context.
func (Later) Then() error { return nil }

// A Case dispatches jobs.
type Case struct {
	// Known are the jobs of laravel.Options.Jobs.
	Known []any
	// Bad is the value that can't run as a job, in a case with a report.
	Bad any
	// Run dispatches the jobs. Its context is that of a job of a batch.
	Run func(ctx context.Context) error
}

// Dispatches are the cases of the functions of package queue.
var Dispatches = []Case{
	{nil, Pointed{}, func(ctx context.Context) error {
		_, err := queue.Dispatch(ctx, Pointed{ID: 1}) // want `every dispatch of handle\.Pointed fails, since its Handle method has a pointer receiver and the job is a value: give the method a value receiver`
		return err
	}},
	{nil, shared.Podcast{}, func(ctx context.Context) error {
		job := shared.Podcast{ID: 1}
		return queue.DispatchSync(ctx, job) // want `every dispatch of shared\.Podcast fails, since its Handle method has a pointer receiver .*`
	}},
	{nil, Holder{}, func(ctx context.Context) error {
		_, err := queue.OnQueue("high").Dispatch(ctx, Holder{}) // want `every dispatch of handle\.Holder fails, since its Handle method has a pointer receiver and the job is a value: give the Handle method of handle\.Pointed a value receiver$`
		return err
	}},
	{nil, Hidden{}, func(ctx context.Context) error {
		_, err := queue.From(ctx).Dispatch(ctx, Hidden{}) // want `every dispatch of handle\.Hidden fails, since its Handle method has a pointer receiver .*`
		return err
	}},
	{nil, Box[int]{}, func(ctx context.Context) error {
		return queue.From(ctx).DispatchSync(ctx, Box[int]{}) // want `every dispatch of handle\.Box\[int\] fails, since its Handle method has a pointer receiver .*`
	}},
	{[]any{Send{}}, Pointed{}, func(ctx context.Context) error {
		_, err := queue.Bulk(ctx, Send{}, Pointed{}) // want `every dispatch of handle\.Pointed fails, since its Handle method has a pointer receiver .*`
		return err
	}},
	{nil, Pointed{}, func(ctx context.Context) error {
		chunk := []Pointed{{ID: 1}, {ID: 2}}
		_, err := queue.OnQueue("high").Bulk(ctx, chunk) // want `every dispatch of handle\.Pointed fails, since its Handle method has a pointer receiver .*`
		return err
	}},
	{nil, Pointed{}, func(ctx context.Context) error {
		_, err := queue.From(ctx).Bulk(ctx, [][]Pointed{{{ID: 1}}, {{ID: 2}}}) // want `every dispatch of handle\.Pointed fails, since its Handle method has a pointer receiver .*`
		return err
	}},
	{[]any{Send{}}, Pointed{}, func(ctx context.Context) error {
		_, err := queue.Bulk(ctx, []any{0: Send{}, 1: (Pointed{})}...) // want `every dispatch of handle\.Pointed fails, since its Handle method has a pointer receiver .*`
		return err
	}},
	{[]any{Send{}}, Pointed{}, func(ctx context.Context) error {
		_, err := queue.NewChain(Send{}, Pointed{}).Dispatch(ctx) // want `every dispatch of handle\.Pointed fails, since its Handle method has a pointer receiver .*`
		return err
	}},
	{[]any{Send{}}, Pointed{}, func(ctx context.Context) error {
		_, err := queue.OnQueue("high").Chain(Send{}).Then(Pointed{}).Dispatch(ctx) // want `every dispatch of handle\.Pointed fails, since its Handle method has a pointer receiver .*`
		return err
	}},
	{nil, Pointed{}, func(ctx context.Context) error {
		_, err := queue.OnQueue("high").Chain(Pointed{}).Dispatch(ctx) // want `every dispatch of handle\.Pointed fails, since its Handle method has a pointer receiver .*`
		return err
	}},
	{nil, Pointed{}, func(ctx context.Context) error {
		_, err := queue.From(ctx).Chain(Pointed{}).Dispatch(ctx) // want `every dispatch of handle\.Pointed fails, since its Handle method has a pointer receiver .*`
		return err
	}},
	{[]any{Send{}}, Pointed{}, func(ctx context.Context) error {
		_, err := queue.NewBatch(Send{}, queue.NewChain(Send{}), Pointed{}).Dispatch(ctx) // want `every dispatch of handle\.Pointed fails, since its Handle method has a pointer receiver .*`
		return err
	}},
	{nil, Pointed{}, func(ctx context.Context) error {
		_, err := queue.OnQueue("high").Batch(Pointed{}).Dispatch(ctx) // want `every dispatch of handle\.Pointed fails, since its Handle method has a pointer receiver .*`
		return err
	}},
	{nil, Pointed{}, func(ctx context.Context) error {
		_, err := queue.From(ctx).Batch(Pointed{}).Dispatch(ctx) // want `every dispatch of handle\.Pointed fails, since its Handle method has a pointer receiver .*`
		return err
	}},
	{nil, Pointed{}, func(ctx context.Context) error {
		_, err := (*queue.PendingDispatch).Chain(queue.OnQueue("high"), Pointed{}).Dispatch(ctx) // want `every dispatch of handle\.Pointed fails, since its Handle method has a pointer receiver .*`
		return err
	}},
	{nil, Pointed{}, func(ctx context.Context) error {
		queue.AttemptOf(ctx).PrependToChain(Pointed{}) // want `every dispatch of handle\.Pointed fails, since its Handle method has a pointer receiver .*`
		return nil
	}},
	{nil, Pointed{}, func(ctx context.Context) error {
		queue.AttemptOf(ctx).AppendToChain(Pointed{}) // want `every dispatch of handle\.Pointed fails, since its Handle method has a pointer receiver .*`
		return nil
	}},
	{nil, Pointed{}, func(ctx context.Context) error {
		queue.AttemptOf(ctx).AddToBatch(Pointed{}) // want `every dispatch of handle\.Pointed fails, since its Handle method has a pointer receiver .*`
		return nil
	}},

	// These have a method called Handle, and not the one that a job has.
	{nil, Bare{}, func(ctx context.Context) error {
		_, err := queue.Dispatch(ctx, Bare{}) // want `every dispatch of handle\.Bare fails, since its Handle method has the wrong signature: declare it as Handle\(ctx context\.Context\) error$`
		return err
	}},
	{nil, &Bare{}, func(ctx context.Context) error {
		_, err := queue.Dispatch(ctx, &Bare{}) // want `every dispatch of \*handle\.Bare fails, since its Handle method has the wrong signature: declare it as Handle\(ctx context\.Context\) error$`
		return err
	}},
	{nil, Silent{}, func(ctx context.Context) error {
		_, err := queue.Dispatch(ctx, Silent{}) // want `every dispatch of handle\.Silent fails, since its Handle method has the wrong signature: declare it as Handle\(ctx context\.Context\) error$`
		return err
	}},
	{nil, Spread{}, func(ctx context.Context) error {
		_, err := queue.Dispatch(ctx, Spread{}) // want `every dispatch of handle\.Spread fails, since its Handle method has the wrong signature: declare it as Handle\(ctx context\.Context\) error$`
		return err
	}},
	{nil, Told{}, func(ctx context.Context) error {
		_, err := queue.Dispatch(ctx, Told{}) // want `every dispatch of handle\.Told fails, since its Handle method has the wrong signature: declare it as Handle\(ctx context\.Context\) error$`
		return err
	}},
	{nil, shared.Remind{}, func(ctx context.Context) error {
		_, err := queue.Dispatch(ctx, shared.Remind{}) // want `every dispatch of shared\.Remind fails, since it is a workflow: start it with workflow\.Start$`
		return err
	}},
	{nil, Nested{}, func(ctx context.Context) error {
		_, err := queue.Dispatch(ctx, Nested{}) // want `every dispatch of handle\.Nested fails, since its Handle method has the wrong signature: declare the Handle method of handle\.Bare as Handle\(ctx context\.Context\) error$`
		return err
	}},
	{nil, Picked{}, func(ctx context.Context) error {
		_, err := queue.Dispatch(ctx, Picked{}) // want `every dispatch of handle\.Picked fails, since its Handle method has the wrong signature: declare Handle\(ctx context\.Context\) error on handle\.Picked$`
		return err
	}},
	{nil, Relay{}, func(ctx context.Context) error {
		_, err := queue.Dispatch(ctx, Relay{}) // want `every dispatch of handle\.Relay fails, since its Handle method has the wrong signature: declare Handle\(ctx context\.Context\) error on handle\.Relay$`
		return err
	}},
	{nil, &slog.JSONHandler{}, func(ctx context.Context) error {
		_, err := queue.Dispatch(ctx, &slog.JSONHandler{}) // want `every dispatch of \*slog\.JSONHandler fails, since its Handle method has the wrong signature$`
		return err
	}},
	{nil, Mapped{}, func(ctx context.Context) error {
		_, err := queue.Dispatch(ctx, Mapped{}) // want `every dispatch of handle\.Mapped fails, since its Handle method has the wrong signature: declare it as Handle\(ctx context\.Context\) error$`
		return err
	}},

	// These have none.
	{nil, Answered{}, func(ctx context.Context) error {
		_, err := queue.Dispatch(ctx, Answered{}) // want `every dispatch of handle\.Answered fails, since it isn't a job: give it a method Handle\(ctx context\.Context\) error`
		return err
	}},
	{nil, Typed{}, func(ctx context.Context) error {
		_, err := queue.Dispatch(ctx, Typed{}) // want `every dispatch of handle\.Typed fails, since it isn't a job: .*`
		return err
	}},
	{nil, Later{}, func(ctx context.Context) error {
		_, err := queue.Dispatch(ctx, Later{}) // want `every dispatch of handle\.Later fails, since it isn't a job: .*`
		return err
	}},
	{nil, &User{}, func(ctx context.Context) error {
		_, err := queue.Dispatch(ctx, &User{ID: 1}) // want `every dispatch of \*handle\.User fails, since it isn't a job: .*`
		return err
	}},
	{nil, "", func(ctx context.Context) error {
		_, err := queue.Dispatch(ctx, "podcasts.process") // want `every dispatch of string fails, since it isn't a job: .*`
		return err
	}},
	{[]any{Send{}}, []Send{}, func(ctx context.Context) error {
		_, err := queue.Dispatch(ctx, []Send{{To: "a"}}) // want `every dispatch of \[\]handle\.Send fails, since a slice isn't a job: dispatch each job in it`
		return err
	}},
	{[]any{Send{}}, Sends{}, func(ctx context.Context) error {
		_, err := queue.Dispatch(ctx, Sends{{To: "a"}}) // want `every dispatch of handle\.Sends fails, since a slice isn't a job: .*`
		return err
	}},
	{[]any{Send{}}, Sends{}, func(ctx context.Context) error {
		_, err := queue.Bulk(ctx, Sends{{To: "a"}}) // want `every dispatch of handle\.Sends fails, since the queue doesn't look into a slice whose type has a name: convert it to \[\]handle\.Send$`
		return err
	}},
	{[]any{Send{}}, Mixed{}, func(ctx context.Context) error {
		_, err := queue.NewChain(Mixed{Send{}}).Dispatch(ctx) // want `every dispatch of handle\.Mixed fails, since the queue doesn't look into a slice whose type has a name: convert it to \[\]any`
		return err
	}},
	{nil, Words{}, func(ctx context.Context) error {
		_, err := queue.Bulk(ctx, Words{"a"}) // want `every dispatch of handle\.Words fails, since it isn't a job: .*`
		return err
	}},

	// A callback is no job.
	{nil, Then{}, func(ctx context.Context) error {
		_, err := queue.Dispatch(ctx, Then{}) // want `every dispatch of handle\.Then fails, since it is a callback, not a job: give it to a batch's Then`
		return err
	}},
	{nil, ThenBatch{}, func(ctx context.Context) error {
		_, err := queue.Dispatch(ctx, ThenBatch{}) // want `every dispatch of handle\.ThenBatch fails, since it is a callback, not a job: .*`
		return err
	}},
	{nil, Catch{}, func(ctx context.Context) error {
		_, err := queue.Dispatch(ctx, Catch{}) // want `every dispatch of handle\.Catch fails, since it is a callback, not a job: .*`
		return err
	}},
	{nil, CatchBatch{}, func(ctx context.Context) error {
		_, err := queue.Dispatch(ctx, CatchBatch{}) // want `every dispatch of handle\.CatchBatch fails, since it is a callback, not a job: .*`
		return err
	}},
	{nil, Finally{}, func(ctx context.Context) error {
		_, err := queue.Dispatch(ctx, Finally{}) // want `every dispatch of handle\.Finally fails, since it is a callback, not a job: .*`
		return err
	}},
	{nil, FinallyBatch{}, func(ctx context.Context) error {
		_, err := queue.Dispatch(ctx, FinallyBatch{}) // want `every dispatch of handle\.FinallyBatch fails, since it is a callback, not a job: .*`
		return err
	}},
	{nil, Ending{}, func(ctx context.Context) error {
		_, err := queue.Dispatch(ctx, Ending{}) // want `every dispatch of handle\.Ending fails, since it is a callback, not a job: give it to a batch's Then, Catch, or Finally, or a chain's Catch`
		return err
	}},

	// The framework runs these.
	{[]any{Send{}}, nil, func(ctx context.Context) error {
		_, err := queue.Dispatch(ctx, Send{To: "a"})
		return err
	}},
	{[]any{&Send{}}, nil, func(ctx context.Context) error {
		_, err := queue.Dispatch(ctx, &Send{To: "a"})
		return err
	}},
	{[]any{&Pointed{}}, nil, func(ctx context.Context) error {
		_, err := queue.Dispatch(ctx, &Pointed{ID: 1})
		return err
	}},
	{[]any{Linked{}}, nil, func(ctx context.Context) error {
		_, err := queue.Dispatch(ctx, Linked{})
		return err
	}},
	{[]any{Own{}}, nil, func(ctx context.Context) error {
		_, err := queue.Dispatch(ctx, Own{})
		return err
	}},
	{[]any{Crate[int]{}}, nil, func(ctx context.Context) error {
		_, err := queue.Dispatch(ctx, Crate[int]{})
		return err
	}},
	{[]any{Aliased{}}, nil, func(ctx context.Context) error {
		_, err := queue.Dispatch(ctx, Aliased{})
		return err
	}},
	{[]any{Batch{}}, nil, func(ctx context.Context) error {
		_, err := queue.Bulk(ctx, Batch{{To: "a"}})
		return err
	}},
	{[]any{Send{}}, nil, func(ctx context.Context) error {
		_, err := queue.Bulk(ctx, []Send(Sends{{To: "a"}}))
		return err
	}},
	{[]any{Send{}}, nil, func(ctx context.Context) error {
		_, err := queue.Bulk(ctx, []Send{{To: "a"}}, []any{Send{}})
		return err
	}},
	{[]any{Send{}}, nil, func(ctx context.Context) error {
		_, err := queue.NewChain(Send{}, queue.NewBatch(Send{})).Dispatch(ctx)
		return err
	}},
	{[]any{Send{}, Then{}, Catch{}, Finally{}}, nil, func(ctx context.Context) error {
		_, err := queue.NewBatch(Send{}, queue.NewChain(Send{})).Then(Then{}).Catch(Catch{}).Finally(Finally{}).Dispatch(ctx)
		return err
	}},
	{[]any{Send{}, Catch{}}, nil, func(ctx context.Context) error {
		_, err := queue.NewChain(Send{}).Catch(Catch{}).Dispatch(ctx)
		return err
	}},
}

// A Plan gives a schedule a job.
type Plan struct {
	// Known and Bad are as a Case has them.
	Known []any
	Bad   any
	Add   func(s *schedule.Schedule)
}

// Plans are the cases of (*schedule.Schedule).Job.
var Plans = []Plan{
	{nil, Pointed{}, func(s *schedule.Schedule) {
		s.Job(Pointed{}).EveryMinute() // want `every dispatch of handle\.Pointed fails, since its Handle method has a pointer receiver .*`
	}},
	{[]any{Send{}}, nil, func(s *schedule.Schedule) { s.Job(Send{}).EveryMinute() }},
}

// A Paid is an event.
type Paid struct{ Order int64 }

func toPointed(p Paid) Pointed { return Pointed{ID: p.Order} }
func toHolder(Paid) Holder     { return Holder{} }
func toSend(Paid) Send         { return Send{} }

// Listeners are the cases of laravel.ListenQueued, which dispatches a job for
// each event, and lists the job itself.
var Listeners = []func() laravel.Listener{
	func() laravel.Listener {
		return laravel.ListenQueued(toPointed) // want `every dispatch of handle\.Pointed fails, since its Handle method has a pointer receiver and the job is a value: give the method a value receiver$`
	},
	func() laravel.Listener {
		return laravel.ListenQueued(toHolder) // want `every dispatch of handle\.Holder fails, since its Handle method has a pointer receiver and the job is a value: give the Handle method of handle\.Pointed a value receiver$`
	},
	func() laravel.Listener { return laravel.ListenQueued(toSend) },
}
