package abandoned

import (
	"context"
	"sync"
	"time"

	"go.laravel.com/workflow"
)

// The workflows below may leave an operation to a goroutine, and the analyzer can't tell.

// Jumping comes back to a step with a goto.
type Jumping struct{}

func (Jumping) Handle(run *workflow.Run) error {
	first := true
again:
	if !first {
		return run.Do("notify", notify)
	}
	go run.Sleep(time.Hour)
	if first {
		first = false

		goto again
	}

	return nil
}

// Aside starts the goroutine in another method, which a Handle that goes on may call.
type Aside struct{}

func (a Aside) Handle(run *workflow.Run) error {
	a.start(run)

	return nil
}

func (Aside) start(run *workflow.Run) { go run.Sleep(time.Hour) }

// Handle is no method.
func Handle(run *workflow.Run) error {
	go run.Sleep(time.Hour)

	return nil
}

// Job has the Handle method of a job.
type Job struct{ run *workflow.Run }

func (j Job) Handle(context.Context) error {
	go j.run.Sleep(time.Hour)

	return nil
}

// Chosen has options that the analyzer can't read.
type Chosen struct {
	Options []workflow.StepOption `json:"-"`
}

func (c Chosen) Handle(run *workflow.Run) error {
	twice := workflow.Tries
	go run.Do("a", fail, c.Options...)
	go run.Do("b", fail, twice(2))
	go run.Do(named())

	return nil
}

func named() (string, func(context.Context) error) { return "c", fail }

// Passed uses the run as a context, which other code may keep.
type Passed struct{}

func (Passed) Handle(run *workflow.Run) error {
	_ = fail(run)
	go run.Sleep(time.Hour)

	return nil
}

// Given makes its tasks and inboxes where nothing names them, or names two.
type Given struct{ inbox *workflow.Inbox[string] }

func (g Given) Handle(run *workflow.Run) error {
	g.inbox = run.Inbox(votes)
	go run.Sleep(time.Hour)

	return nil
}

// Paired makes an inbox beside another value.
type Paired struct{}

func (Paired) Handle(run *workflow.Run) error {
	inbox, wg := run.Inbox(votes), new(sync.WaitGroup)
	wg.Go(func() { _, _ = inbox.Next() })
	wg.Wait()

	return nil
}

// Known assigns its inbox to a variable that it has already.
type Known struct{}

func (Known) Handle(run *workflow.Run) error {
	var inbox *workflow.Inbox[string]
	inbox = run.Inbox(votes)
	go inbox.Next()
	go run.Sleep(time.Hour)

	return nil
}

// Valued calls the operation through a variable.
type Valued struct{}

func (Valued) Handle(run *workflow.Run) error {
	sleep := run.Sleep
	go sleep(time.Hour)

	return nil
}

// Within sleeps in a function that it calls on Handle's own goroutine.
type Within struct{}

func (Within) Handle(run *workflow.Run) error {
	func() { _ = run.Sleep(time.Hour) }()

	return nil
}

// Each gives a function that sleeps to one that calls it on Handle's own goroutine.
type Each struct{}

func (Each) Handle(run *workflow.Run) error {
	each(func() { _ = run.Sleep(time.Hour) })

	return nil
}

func each(f func()) { f() }

// Dynamic gives the function to one that a variable holds.
type Dynamic struct{}

func (Dynamic) Handle(run *workflow.Run) error {
	f := each
	f(func() { _ = run.Sleep(time.Hour) })

	return nil
}

// Nothing has a Handle method without a run.
type Nothing struct{}

func (Nothing) Handle() {}
