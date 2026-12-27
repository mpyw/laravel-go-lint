package jobsignature

import (
	"context"

	"go.laravel.com/queue"
)

// Mapper is no job.
type Mapper struct{}

// JobOptions gives the options of a job.
func (Mapper) JobOptions(job string) queue.Options { return queue.Options{Queue: job} }

// Typed has a method with a type parameter.
type Typed struct{}

// Handle runs the job.
func (Typed) Handle(context.Context) error { return nil }

// JobOptions gives the options of T.
func (Typed) JobOptions[T any]() queue.Options { return queue.Options{} }

// Alias is another name of a job that has a report.
type Alias = Retried

// Unsure dispatches jobs that have no report, or have it elsewhere.
func Unsure(ctx context.Context) {
	_, _ = queue.Dispatch(ctx, Typed{})
	_, _ = queue.Dispatch(ctx, Alias{})
}
