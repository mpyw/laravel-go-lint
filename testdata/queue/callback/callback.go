// Package callback holds the cases of the callbacks of a batch, whose dispatch fails
// for one without the method that its place calls.
package callback

import (
	"context"

	"go.laravel.com"
	"go.laravel.com/queue"
)

// Import is a job.
type Import struct{}

// Handle runs the job.
func (Import) Handle(context.Context) error { return nil }

// Finished runs when a batch has succeeded.
type Finished struct{}

// Then runs the callback.
func (Finished) Then(context.Context, *queue.Batch) error { return nil }

// Ended runs when a batch has ended, and its pointer when it has succeeded or failed.
type Ended struct{}

// Finally runs the callback.
func (Ended) Finally(context.Context) error { return nil }

// Then runs the callback.
func (*Ended) Then(context.Context) error { return nil }

// Catch runs the callback.
func (*Ended) Catch(context.Context, *queue.Batch, error) error { return nil }

// Twofold is listed as a pointer, which has every method.
type Twofold struct{}

// Finally runs the callback.
func (Twofold) Finally(context.Context) error { return nil }

// Then runs the callback.
func (*Twofold) Then(context.Context) error { return nil }

// Catch runs the callback.
func (*Twofold) Catch(context.Context, error) error { return nil }

// Options lists it.
func Options() laravel.Options { return laravel.Options{Jobs: []any{Import{}, &Twofold{}}} }

// A Case dispatches a batch on an application that knows some jobs.
type Case struct {
	Known []any
	Run   func(ctx context.Context) error
}

// Cases are the batches.
var Cases = []Case{
	{[]any{Import{}, Finished{}}, func(ctx context.Context) error {
		_, err := queue.NewBatch(Import{}).Finally(Finished{}).Dispatch(ctx) // want `the batch's Finally callback callback\.Finished has no Finally method$`
		return err
	}},
	{[]any{Import{}, &Finished{}}, func(ctx context.Context) error {
		_, err := queue.NewBatch(Import{}).Name("import").Catch(&Finished{}).Dispatch(ctx) // want `the batch's Catch callback \*callback\.Finished has no Catch method$`
		return err
	}},
	{[]any{Import{}}, func(ctx context.Context) error {
		_, err := queue.NewBatch(Import{}).Then(Import{}).Dispatch(ctx) // want `the batch's Then callback callback\.Import has no Then method(?<hint> \(it is a job, not a callback: give Then a type of its own, with the method Then\(ctx context\.Context\) error\))$`
		return err
	}},
	{[]any{Import{}, Ended{}}, func(ctx context.Context) error {
		_, err := queue.OnQueue("slow").Batch(Import{}).Then(Ended{}).Dispatch(ctx) // want `the batch's Then callback callback\.Ended has no Then method(?<hint> \(its Then method has a pointer receiver and the callback is a value: give the method a value receiver, or list and give a pointer\))$`
		return err
	}},
	{[]any{Import{}, Ended{}}, func(ctx context.Context) error {
		_, err := queue.NewBatch(Import{}).Catch(Ended{}).Dispatch(ctx) // want `the batch's Catch callback callback\.Ended has no Catch method(?<hint> \(its Catch method has a pointer receiver and the callback is a value: give the method a value receiver, or list and give a pointer\))$`
		return err
	}},

	// The application knows another form, and says so first.
	{[]any{Import{}, &Twofold{}}, func(ctx context.Context) error {
		_, err := queue.NewBatch(Import{}).Then(Twofold{}).Dispatch(ctx) // want `callback\.Twofold isn't a job the application knows: add callback\.Twofold\{\} to laravel\.Options\.Jobs(?<hint> \(the list has &callback\.Twofold\{\}, and can't have both: give that\))$`
		return err
	}},
	{[]any{Import{}, &Twofold{}}, func(ctx context.Context) error {
		_, err := queue.NewChain(Import{}).Catch(Twofold{}).Dispatch(ctx) // want `callback\.Twofold isn't a job the application knows: add callback\.Twofold\{\} to laravel\.Options\.Jobs(?<hint> \(the list has &callback\.Twofold\{\}, and can't have both: give that\))$`
		return err
	}},

	// The batch finds the methods of these.
	{[]any{Import{}, Finished{}, Ended{}}, func(ctx context.Context) error {
		_, err := queue.NewBatch(Import{}).Then(Finished{}).Finally(Ended{}).Dispatch(ctx)
		return err
	}},
	{[]any{Import{}, &Ended{}}, func(ctx context.Context) error {
		_, err := queue.NewBatch(Import{}).Then(&Ended{}).Catch(&Ended{}).Finally(&Ended{}).Dispatch(ctx)
		return err
	}},
}
