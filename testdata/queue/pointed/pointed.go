// Package pointed holds the cases of the callbacks that have the method of their place on
// their pointer only, or with another signature than the framework's. No application lets one be dispatched, whatever it lists.
package pointed

import (
	"context"

	"go.laravel.com/queue"
)

// Import is a job.
type Import struct{}

// Handle runs the job.
func (Import) Handle(context.Context) error { return nil }

// Ended runs when a batch has ended, and its pointer when it has succeeded or failed.
type Ended struct{}

// Finally runs the callback.
func (Ended) Finally(context.Context) error { return nil }

// Then runs the callback.
func (*Ended) Then(context.Context) error { return nil }

// Catch runs the callback.
func (*Ended) Catch(context.Context, *queue.Batch, error) error { return nil }

// Refund runs when a batch has ended, and its pointer when a job has failed.
type Refund struct{}

// Finally runs the callback.
func (Refund) Finally(context.Context) error { return nil }

// Catch runs the callback.
func (*Refund) Catch(context.Context, error) error { return nil }

// Alert is a job, whose pointer has a Catch.
type Alert struct{}

// Handle runs the job.
func (Alert) Handle(context.Context) error { return nil }

// Catch runs the callback.
func (*Alert) Catch(context.Context, error) error { return nil }

// Closed is no callback itself. Only its pointer is.
type Closed struct{}

// Then runs the callback.
func (*Closed) Then(context.Context) error { return nil }

// Catch runs the callback.
func (*Closed) Catch(context.Context, error) error { return nil }

// Noted has methods that the framework doesn't take.
type Noted struct{}

// Then takes no context.
func (Noted) Then() error { return nil }

// Catch takes the batch, and no error.
func (Noted) Catch(context.Context, *queue.Batch) error { return nil }

// Mixed has a Catch that takes no error, on its pointer.
type Mixed struct{}

// Then runs the callback.
func (Mixed) Then(context.Context) error { return nil }

// Catch runs the callback.
func (*Mixed) Catch(context.Context) error { return nil }

// Merge is a job with a Then of its own.
type Merge struct{}

// Handle runs the job.
func (Merge) Handle(context.Context) error { return nil }

// Then gives the job that follows.
func (Merge) Then() any { return Import{} }

// A Case dispatches a batch or a chain with a callback.
type Case struct {
	Callback any
	Run      func(ctx context.Context) error
}

// Cases are the batches and the chains. Their dispatch
// fails on an application that doesn't know the type, and none that lists it boots.
var Cases = []Case{
	{Closed{}, func(ctx context.Context) error {
		_, err := queue.NewBatch(Import{}).Then(Closed{}).Dispatch(ctx) // want `every dispatch with the callback pointed\.Closed fails, since its Then method has a pointer receiver and the callback is a value: give the method a value receiver$`
		return err
	}},
	{Closed{}, func(ctx context.Context) error {
		_, err := queue.NewChain(Import{}).Catch(Closed{}).Dispatch(ctx) // want `every dispatch with the callback pointed\.Closed fails, since its Catch method has a pointer receiver and the callback is a value: give the method a value receiver$`
		return err
	}},
	{Noted{}, func(ctx context.Context) error {
		_, err := queue.NewBatch(Import{}).Then(Noted{}).Dispatch(ctx) // want `every dispatch with the callback pointed\.Noted fails, since its Then method has the wrong signature: declare it as Then\(ctx context\.Context\) error$`
		return err
	}},
	{&Noted{}, func(ctx context.Context) error {
		_, err := queue.NewBatch(Import{}).Catch(&Noted{}).Dispatch(ctx) // want `every dispatch with the callback \*pointed\.Noted fails, since its Catch method has the wrong signature: declare it as Catch\(ctx context\.Context, batch \*queue\.Batch, err error\) error$`
		return err
	}},
	{Mixed{}, func(ctx context.Context) error {
		_, err := queue.NewBatch(Import{}).Catch(Mixed{}).Dispatch(ctx) // want `every dispatch with the callback pointed\.Mixed fails, since its Catch method has a pointer receiver and the callback is a value: declare it as Catch\(ctx context\.Context, err error\) error, with a value receiver$`
		return err
	}},
	{Merge{}, func(ctx context.Context) error {
		_, err := queue.NewBatch(Import{}).Then(Merge{}).Dispatch(ctx) // want `every dispatch with the callback pointed\.Merge fails, since its Then method has the wrong signature: give Then a type of its own, with the method Then\(ctx context\.Context\) error$`
		return err
	}},
	{Ended{}, func(ctx context.Context) error {
		_, err := queue.OnQueue("slow").Batch(Import{}).Then(Ended{}).Dispatch(ctx) // want `every dispatch with the callback pointed\.Ended fails, since its Then method has a pointer receiver and the callback is a value: give the method a value receiver$`
		return err
	}},
	{Ended{}, func(ctx context.Context) error {
		_, err := queue.NewBatch(Import{}).Catch(Ended{}).Dispatch(ctx) // want `every dispatch with the callback pointed\.Ended fails, since its Catch method has a pointer receiver and the callback is a value: give the method a value receiver$`
		return err
	}},
	{Refund{}, func(ctx context.Context) error {
		_, err := queue.NewChain(Import{}).Catch(Refund{}).Dispatch(ctx) // want `every dispatch with the callback pointed\.Refund fails, since its Catch method has a pointer receiver and the callback is a value: give the method a value receiver$`
		return err
	}},
	{Alert{}, func(ctx context.Context) error {
		_, err := queue.NewChain(Import{}).Catch(Alert{}).Dispatch(ctx) // want `every dispatch with the callback pointed\.Alert fails, since its Catch method has a pointer receiver and the callback is a value: give Catch a type of its own, with the method Catch\(ctx context\.Context, err error\) error$`
		return err
	}},
}
