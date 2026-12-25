// Command worker declares a workflow in the package of a command, which reflect calls main.
package main

import (
	"context"

	"go.laravel.com/workflow"
)

// Work sleeps while its task is outstanding.
type Work struct{}

// Handle runs the workflow.
func (Work) Handle(run *workflow.Run) error {
	run.Go("count", func(context.Context) (int, error) { return 1, nil })

	return run.Sleep(0) // want `the workflow main\.Work sleeps without a name while a task is outstanding: name the sleep, as in run\.Sleep\(d, workflow\.Named\("\.\."\)\), or wait for the task first`
}

func main() { _ = []any{Work{}} }
