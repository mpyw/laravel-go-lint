package released

import (
	"context"

	"go.laravel.com/queue"
)

// A checked releases itself for a test to see what that does.
type checked struct{}

// Handle runs the job.
func (checked) Handle(context.Context) error { return queue.Release(soon()) }

func inTest(ctx context.Context) error {
	_, err := queue.Dispatch(ctx, checked{})

	return err
}

var _ = inTest
