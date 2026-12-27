// Package onlypointer dispatches jobs as values that a list has as pointers. A value
// receiver alone doesn't help there, since the application doesn't know the value.
package onlypointer

import (
	"context"

	"go.laravel.com/queue"

	"example.com/app/queue/onlypointer/jobs"
)

// Tested is listed by a test.
type Tested struct{}

// Handle runs the job.
func (*Tested) Handle(context.Context) error { return nil }

// Cases are the dispatches, on an application that knows jobs.All.
var Cases = []func(ctx context.Context) error{
	func(ctx context.Context) error {
		return queue.DispatchSync(ctx, jobs.Mail{}) // want `every dispatch of jobs\.Mail fails, since its Handle method has a pointer receiver and the job is a value: dispatch a \*jobs\.Mail$`
	},
	func(ctx context.Context) error {
		return queue.DispatchSync(ctx, jobs.Import{}) // want `every dispatch of jobs\.Import fails, since its Middleware method has a pointer receiver and the job is a value: dispatch a \*jobs\.Import$`
	},
	func(ctx context.Context) error {
		return queue.DispatchSync(ctx, jobs.Import{}) // want `every dispatch of jobs\.Import fails, since its Middleware method has a pointer receiver and the job is a value: dispatch a \*jobs\.Import$`
	},
	func(ctx context.Context) error {
		_, err := queue.NewBatch(&jobs.Mail{}).Then(jobs.Ended{}).Dispatch(ctx) // want `every dispatch with the callback jobs\.Ended fails, since its Then method has a pointer receiver and the callback is a value: give a \*jobs\.Ended$`
		return err
	},
	func(ctx context.Context) error {
		_, err := queue.NewChain(&jobs.Mail{}).Catch(jobs.Settled{}).Dispatch(ctx) // want `every dispatch with the callback jobs\.Settled fails, since its Catch method has a pointer receiver and the callback is a value: give a \*jobs\.Settled$`
		return err
	},

	// The application knows these.
	func(ctx context.Context) error {
		_, err := queue.NewBatch(&jobs.Mail{}, &jobs.Import{}).Then(&jobs.Ended{}).Catch(&jobs.Settled{}).Dispatch(ctx)
		return err
	},
}

// Unsure dispatches jobs whose value a list may have, or whose pointer only a test lists.
func Unsure(ctx context.Context) {
	_, _ = queue.Dispatch(ctx, jobs.Both{}) // want `every dispatch of jobs\.Both fails, since its Handle method has a pointer receiver and the job is a value: give the method a value receiver$`
	_, _ = queue.Dispatch(ctx, Tested{})    // want `every dispatch of onlypointer\.Tested fails, since its Handle method has a pointer receiver and the job is a value: give the method a value receiver$`
}
