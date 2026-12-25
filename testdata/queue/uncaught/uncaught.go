// Package uncaught holds the cases of the callbacks of a chain, which says nothing of one
// without a Catch method, and never runs it.
package uncaught

import (
	"context"
	"errors"

	"go.laravel.com/queue"

	"example.com/app/queue/shared"
)

// ErrCharge is what the first job of each chain fails with.
var ErrCharge = errors.New("the card was declined")

// Charge fails.
type Charge struct{}

// Handle runs the job.
func (Charge) Handle(context.Context) error { return ErrCharge }

// Notify is a job.
type Notify struct{}

// Handle runs the job.
func (Notify) Handle(context.Context) error {
	shared.Call("Handle")

	return nil
}

// Alert is a job, whose pointer has a Catch.
type Alert struct{}

// Handle runs the job.
func (Alert) Handle(context.Context) error {
	shared.Call("Handle")

	return nil
}

// Catch runs the callback.
func (*Alert) Catch(context.Context, error) error {
	shared.Call("Catch")

	return nil
}

// Ended runs when a batch has ended.
type Ended struct{}

// Finally runs the callback.
func (Ended) Finally(context.Context) error {
	shared.Call("Finally")

	return nil
}

// Refund runs when a batch has ended, and its pointer when a job has failed.
type Refund struct{}

// Finally runs the callback.
func (Refund) Finally(context.Context) error {
	shared.Call("Finally")

	return nil
}

// Catch runs the callback.
func (*Refund) Catch(context.Context, error) error {
	shared.Call("Catch")

	return nil
}

// Failed runs when a job has failed.
type Failed struct{}

// Catch runs the callback.
func (Failed) Catch(context.Context, *queue.Batch, error) error {
	shared.Call("Catch")

	return nil
}

// A Case dispatches a chain whose first job fails.
type Case struct {
	// Callback is what laravel.Options.Jobs has beside a Charge.
	Callback any
	Run      func(ctx context.Context) error
}

// Boxed is generic, and embeds the method of another type.
type Boxed[T any] struct {
	Ended
	Value T
}

// Cases are the chains.
var Cases = []Case{
	{Notify{}, func(ctx context.Context) error {
		_, err := queue.NewChain(Charge{}).Catch(Notify{}).Dispatch(ctx) // want `the chain never runs uncaught\.Notify when a job fails, since it is a job, not a callback: give Catch a type of its own, with the method Catch\(ctx context\.Context, err error\) error$`
		return err
	}},
	{Alert{}, func(ctx context.Context) error {
		_, err := queue.NewChain(Charge{}).Catch(Alert{}).Dispatch(ctx) // want `the chain never runs uncaught\.Alert when a job fails, since it is a job, not a callback: give Catch a type of its own, with the method Catch\(ctx context\.Context, err error\) error$`
		return err
	}},
	{Ended{}, func(ctx context.Context) error {
		_, err := queue.NewChain(Charge{}).Catch(Ended{}).Dispatch(ctx) // want `the chain never runs uncaught\.Ended when a job fails, since it has no Catch method: declare Catch\(ctx context\.Context, err error\) error on uncaught\.Ended$`
		return err
	}},
	{&Ended{}, func(ctx context.Context) error {
		_, err := queue.OnQueue("slow").Chain(Charge{}).Catch(&Ended{}).Dispatch(ctx) // want `the chain never runs \*uncaught\.Ended when a job fails, since it has no Catch method: declare Catch\(ctx context\.Context, err error\) error on uncaught\.Ended$`
		return err
	}},
	{Refund{}, func(ctx context.Context) error {
		_, err := queue.NewChain(Charge{}).Catch(Refund{}).Dispatch(ctx) // want `the chain never runs uncaught\.Refund when a job fails, since its Catch method has a pointer receiver and the callback is a value: give the method a value receiver, or list and give a pointer$`
		return err
	}},

	{Boxed[int]{}, func(ctx context.Context) error {
		_, err := queue.NewChain(Charge{}).Catch(Boxed[int]{}).Dispatch(ctx) // want `the chain never runs uncaught\.Boxed\[int\] when a job fails, since it has no Catch method$`
		return err
	}},

	// The chain runs these.
	{Failed{}, func(ctx context.Context) error {
		_, err := queue.NewChain(Charge{}).Catch(Failed{}).Dispatch(ctx)
		return err
	}},
	{&Refund{}, func(ctx context.Context) error {
		_, err := queue.NewChain(Charge{}).Catch(&Refund{}).Dispatch(ctx)
		return err
	}},
}
