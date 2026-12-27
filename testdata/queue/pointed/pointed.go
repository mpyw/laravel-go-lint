// Package pointed holds the cases of the callbacks that have the method of their place on
// their pointer only. No application lets one be dispatched, whatever it lists.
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

// A Case dispatches a batch or a chain with a callback.
type Case struct {
	Callback any
	Run      func(ctx context.Context) error
}

// Cases are the batches and the chains. Their dispatch
// fails on an application that doesn't know the type, and none that lists it boots.
var Cases = []Case{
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
