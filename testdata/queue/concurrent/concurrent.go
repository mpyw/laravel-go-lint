// Package concurrent holds the cases of the operations that a workflow reaches after it
// started a task. A run of one with a report fails.
package concurrent

import (
	"context"
	"time"

	"go.laravel.com/workflow"
)

func count(context.Context) (int, error) { return 1, nil }

func ready() bool { return true }

// after waits for the task, and gives the time of its result.
func after(task *workflow.Task[int]) time.Time {
	_, _ = task.Wait()

	return time.Time{}
}

// A Case is a workflow, and its Handle method, which holds the wants.
type Case struct {
	Flow   any
	Handle any
}

// Cases are the workflows that the framework runs.
var Cases = []Case{
	{Dropped{}, Dropped.Handle},
	{Blank{}, Blank.Handle},
	{Held{}, Held.Handle},
	{Tokened{}, Tokened.Handle},
	{Looping{}, Looping.Handle},
	{Several{}, Several.Handle},
	{Titled{}, Titled.Handle},
	{&Pointed{}, (*Pointed).Handle},
	{Switched{}, Switched.Handle},
	{Selected{}, Selected.Handle},
	{Branched{}, Branched.Handle},

	{Waited{}, Waited.Handle},
	{Named{}, Named.Handle},
	{Given{}, Given.Handle},
	{Earlier{}, Earlier.Handle},
	{Closed{}, Closed.Handle},
	{Later{}, Later.Handle},
	{Assigned{}, Assigned.Handle},
	{Jumping{}, Jumping.Handle},
	{Argued{}, Argued.Handle},
	{Before{}, Before.Handle},
	{Paused{}, Paused.Handle},
}

// Dropped starts a task that nothing can wait for.
type Dropped struct{}

// Handle runs the workflow.
func (Dropped) Handle(run *workflow.Run) error {
	run.Go("count", count)

	return run.Sleep(0) // want `the workflow example\.com/app/queue/concurrent\.Dropped sleeps without a name while a task is outstanding: name the sleep, as in run\.Sleep\(d, workflow\.Named\("\.\."\)\), or wait for the task first`
}

// Blank drops it in another way.
type Blank struct{}

// Handle runs the workflow.
func (Blank) Handle(run *workflow.Run) error {
	_ = (run.Go[int]("count", count))
	if ready() {
		return run.SleepUntil(time.Time{}) // want `the workflow example\.com/app/queue/concurrent\.Blank sleeps without a name while a task is outstanding: name the sleep, as in run\.Sleep\(d, workflow\.Named\("\.\."\)\), or wait for the task first`
	}

	return nil
}

// Held waits for its task too late.
type Held struct{}

// Handle runs the workflow, and has an output.
func (Held) Handle(run *workflow.Run) (int, error) {
	task := run.Go("count", count)
	if err := run.Sleep(0); err != nil { // want `the workflow example\.com/app/queue/concurrent\.Held sleeps without a name while a task is outstanding: name the sleep, as in run\.Sleep\(d, workflow\.Named\("\.\."\)\), or wait for the task first`
		return 0, err
	}

	return task.Wait()
}

// Tokened generates a token too early.
type Tokened struct{}

// Handle runs the workflow.
func (Tokened) Handle(run *workflow.Run) error {
	task := run.Go("count", count)
	token := run.NewToken[string]() // want `the workflow example\.com/app/queue/concurrent\.Tokened generates a token while a task is outstanding: wait for the task first`
	_, err := task.Wait()
	_ = token

	return err
}

// Looping sleeps in a loop, which has one report.
type Looping struct{}

// Handle runs the workflow.
func (Looping) Handle(run *workflow.Run) error {
	run.Go("count", count)
	for range 2 {
		if err := run.Sleep(0); err != nil { // want `the workflow example\.com/app/queue/concurrent\.Looping sleeps without a name while a task is outstanding: name the sleep, as in run\.Sleep\(d, workflow\.Named\("\.\."\)\), or wait for the task first`
			return err
		}
	}

	return nil
}

// Several has two tasks that are outstanding, and one report.
type Several struct{}

// Handle runs the workflow.
func (Several) Handle(run *workflow.Run) error {
	run.Go("count", count)
	run.Go("count again", count)

	return run.Sleep(0) // want `the workflow example\.com/app/queue/concurrent\.Several sleeps without a name while a task is outstanding: name the sleep, as in run\.Sleep\(d, workflow\.Named\("\.\."\)\), or wait for the task first`
}

// Titled has a name of its own.
type Titled struct{}

// WorkflowName names the workflow.
func (Titled) WorkflowName() string { return "orders.titled" }

// Handle runs the workflow.
func (Titled) Handle(run *workflow.Run) error {
	run.Go("count", count)

	return run.Sleep(0) // want `the workflow orders\.titled sleeps without a name while a task is outstanding: name the sleep, as in run\.Sleep\(d, workflow\.Named\("\.\."\)\), or wait for the task first`
}

// Pointed is a pointer.
type Pointed struct{}

// Handle runs the workflow.
func (*Pointed) Handle(run *workflow.Run) error {
	run.Go("count", count)

	return run.Sleep(0) // want `the workflow example\.com/app/queue/concurrent\.Pointed sleeps without a name while a task is outstanding: name the sleep, as in run\.Sleep\(d, workflow\.Named\("\.\."\)\), or wait for the task first`
}

// Switched starts its task in a case.
type Switched struct{}

// Handle runs the workflow.
func (Switched) Handle(run *workflow.Run) error {
	switch {
	case ready():
		run.Go("count", count)

		return run.Sleep(0) // want `the workflow example\.com/app/queue/concurrent\.Switched sleeps without a name while a task is outstanding: name the sleep, as in run\.Sleep\(d, workflow\.Named\("\.\."\)\), or wait for the task first`
	}

	return nil
}

// Selected starts its task in a case of a select.
type Selected struct{}

// Handle runs the workflow.
func (Selected) Handle(run *workflow.Run) error {
	select {
	default:
		run.Go("count", count)

		return run.Sleep(0) // want `the workflow example\.com/app/queue/concurrent\.Selected sleeps without a name while a task is outstanding: name the sleep, as in run\.Sleep\(d, workflow\.Named\("\.\."\)\), or wait for the task first`
	}
}

// Branched waits for its task after it sleeps, in the same branch.
type Branched struct{}

// Handle runs the workflow.
func (Branched) Handle(run *workflow.Run) error {
	task := run.Go("count", count)
	if ready() {
		err := run.Sleep(0) // want `the workflow example\.com/app/queue/concurrent\.Branched sleeps without a name while a task is outstanding: name the sleep, as in run\.Sleep\(d, workflow\.Named\("\.\."\)\), or wait for the task first`
		_, _ = task.Wait()

		return err
	}

	return nil
}

// Waited waits first.
type Waited struct{}

// Handle runs the workflow.
func (Waited) Handle(run *workflow.Run) error {
	task := run.Go("count", count)
	if _, err := task.Wait(); err != nil {
		return err
	}
	_ = run.NewToken[string]()

	return run.Sleep(0)
}

// Named names its sleep.
type Named struct{}

// Handle runs the workflow.
func (Named) Handle(run *workflow.Run) error {
	run.Go("count", count)

	return run.Sleep(0, workflow.Named("grace"))
}

// Given gives its task to a function that waits.
type Given struct{}

// Handle runs the workflow.
func (Given) Handle(run *workflow.Run) error {
	task := run.Go("count", count)
	after(task)

	return run.Sleep(0)
}

// Earlier waits in the pass before the one that sleeps.
type Earlier struct{}

// Handle runs the workflow.
func (Earlier) Handle(run *workflow.Run) error {
	task := run.Go("count", count)
	for i := range 2 {
		if i == 1 {
			return run.Sleep(0)
		}
		_, _ = task.Wait()
	}

	return nil
}

// Closed waits in a function that it calls.
type Closed struct{}

// Handle runs the workflow.
func (Closed) Handle(run *workflow.Run) error {
	task := run.Go("count", count)
	func() { _, _ = task.Wait() }()

	return run.Sleep(0)
}

// Later sleeps in a function that it calls once it has waited.
type Later struct{}

// Handle runs the workflow.
func (Later) Handle(run *workflow.Run) error {
	task := run.Go("count", count)
	pause := func() error { return run.Sleep(0) }
	_, _ = task.Wait()

	return pause()
}

// Assigned waits for its task in a function that has the variable from before.
type Assigned struct{}

// Handle runs the workflow.
func (Assigned) Handle(run *workflow.Run) error {
	var task *workflow.Task[int]
	wait := func() { _, _ = task.Wait() }
	task = run.Go("count", count)
	wait()

	return run.Sleep(0)
}

// Jumping jumps over its task.
type Jumping struct{}

// Handle runs the workflow.
func (Jumping) Handle(run *workflow.Run) error {
	if ready() {
		goto pause
	}
	run.Go("count", count)

pause:
	return run.Sleep(0)
}

// Argued waits as it computes the time.
type Argued struct{}

// Handle runs the workflow.
func (Argued) Handle(run *workflow.Run) error {
	task := run.Go("count", count)

	return run.SleepUntil(after(task))
}

func pause() (time.Duration, workflow.SleepOption) { return 0, workflow.Named("pause") }

// Paused gets the name of its sleep with the time.
type Paused struct{}

// Handle runs the workflow.
func (Paused) Handle(run *workflow.Run) error {
	run.Go("count", count)

	return run.Sleep(pause())
}

// Before sleeps before its task starts.
type Before struct{}

// Handle runs the workflow.
func (Before) Handle(run *workflow.Run) error {
	if err := run.Sleep(0); err != nil {
		return err
	}
	task := run.Go("count", count)
	_, err := task.Wait()

	return err
}
