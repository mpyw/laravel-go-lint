// Package abandoned holds workflows that reach an operation in a go statement of their own.
package abandoned

import (
	"context"
	"errors"
	"sync"
	"time"

	"go.laravel.com/workflow"
)

// Went is set by a workflow that gets past its go statement.
var Went bool

var errStep = errors.New("the step fails")

func fail(context.Context) error { return errStep }

func failing(context.Context) (int, error) { return 0, errStep }

var votes = workflow.Token[string]("votes")

// Cases are workflows that each reach one operation in a go statement.
var Cases = []any{Do{}, Step{}, Sleep{}, SleepUntil{}, WaitFor{}, WaitWithin{}, Next{}, NextWithin{}, Waited{}, Direct{}, Nested{}, Grouped{}}

// Silent are workflows that get no further than the operation, or that don't touch the run.
var Silent = []any{Awaited{}, Plain{}, Tasks{}}

// nothing does nothing.
func nothing() {}

// wait runs work on a goroutine of its own, as the cases do in their own go statements.
type wait struct{ sync.WaitGroup }

// Do runs a step.
type Do struct{}

func (Do) Handle(run *workflow.Run) error {
	var wg wait
	wg.Add(1)
	go func() {
		defer wg.Done()
		_ = run.Do("a", fail) // want `the run can't suspend at this Do, since it runs on a goroutine of its own: start the step with run.Go`
	}()
	wg.Wait()
	Went = true

	return nil
}

// Step runs a step with a value.
type Step struct{}

func (Step) Handle(run *workflow.Run) error {
	var wg wait
	wg.Add(1)
	go func() {
		defer wg.Done()
		_, _ = run.Step("a", failing) // want `the run can't suspend at this Step, since it runs on a goroutine of its own: start the step with run.Go`
	}()
	wg.Wait()
	Went = true

	return nil
}

// Sleep sleeps.
type Sleep struct{}

func (Sleep) Handle(run *workflow.Run) error {
	var wg wait
	wg.Add(1)
	go func() {
		defer wg.Done()
		_ = run.Sleep(time.Hour) // want `the run can't suspend at this Sleep, since it runs on a goroutine of its own: call it outside the goroutine`
	}()
	wg.Wait()
	Went = true

	return nil
}

// SleepUntil sleeps until a time.
type SleepUntil struct{}

func (SleepUntil) Handle(run *workflow.Run) error {
	var wg wait
	wg.Add(1)
	until := run.StartedAt().Add(time.Hour)
	go func() {
		defer wg.Done()
		_ = run.SleepUntil(until) // want `the run can't suspend at this SleepUntil, since it runs on a goroutine of its own: call it outside the goroutine`
	}()
	wg.Wait()
	Went = true

	return nil
}

// WaitFor waits for a token.
type WaitFor struct{}

func (WaitFor) Handle(run *workflow.Run) error {
	var wg wait
	wg.Add(1)
	go func() {
		defer wg.Done()
		_, _ = run.WaitFor(workflow.Token[string]("a")) // want `the run can't suspend at this WaitFor, since it runs on a goroutine of its own: call it outside the goroutine`
	}()
	wg.Wait()
	Went = true

	return nil
}

// WaitWithin waits for a token for a while.
type WaitWithin struct{}

func (WaitWithin) Handle(run *workflow.Run) error {
	var wg wait
	wg.Add(1)
	go func() {
		defer wg.Done()
		_, _, _ = run.WaitWithin(workflow.Token[string]("b"), time.Hour) // want `the run can't suspend at this WaitWithin, since it runs on a goroutine of its own: call it outside the goroutine`
	}()
	wg.Wait()
	Went = true

	return nil
}

// Next reads an inbox.
type Next struct{}

func (Next) Handle(run *workflow.Run) error {
	var wg wait
	inbox := run.Inbox(votes)
	wg.Add(1)
	go func() {
		defer wg.Done()
		_, _ = inbox.Next() // want `the run can't suspend at this Next, since it runs on a goroutine of its own: call it outside the goroutine`
	}()
	wg.Wait()
	Went = true

	return nil
}

// NextWithin reads an inbox for a while.
type NextWithin struct{}

func (NextWithin) Handle(run *workflow.Run) error {
	var wg wait
	inbox := run.Inbox(workflow.Token[string]("others"))
	wg.Add(1)
	go func() {
		defer wg.Done()
		_, _, _ = inbox.NextWithin(time.Hour) // want `the run can't suspend at this NextWithin, since it runs on a goroutine of its own: call it outside the goroutine`
	}()
	wg.Wait()
	Went = true

	return nil
}

// Waited waits for a task of run.Go.
type Waited struct{}

func (Waited) Handle(run *workflow.Run) error {
	var wg wait
	task := run.Go("a", failing)
	wg.Add(1)
	go func() {
		defer wg.Done()
		_, _ = task.Wait() // want `the run can't suspend at this Wait, since it runs on a goroutine of its own: call it outside the goroutine`
	}()
	wg.Wait()
	Went = true

	return nil
}

// Direct starts the operation with go itself.
type Direct struct{}

func (Direct) Handle(run *workflow.Run) error {
	go run.Sleep(time.Hour) // want `the run can't suspend at this Sleep, since it runs on a goroutine of its own: call it outside the goroutine`
	time.Sleep(10 * time.Millisecond)
	Went = true

	return nil
}

// Nested starts a goroutine that starts another.
type Nested struct{}

func (Nested) Handle(run *workflow.Run) error {
	var wg wait
	wg.Add(1)
	go func() {
		go run.Sleep(time.Hour) // want `the run can't suspend at this Sleep, since it runs on a goroutine of its own: call it outside the goroutine`
		wg.Done()
	}()
	wg.Wait()
	time.Sleep(10 * time.Millisecond)
	Went = true

	return nil
}

// Grouped runs a step on a goroutine of a WaitGroup.
type Grouped struct{}

func (Grouped) Handle(run *workflow.Run) error {
	var wg sync.WaitGroup
	wg.Go(func() {
		_ = run.Do("a", fail) // want `the run can't suspend at this Do, since it runs on a goroutine of its own: start the step with run.Go`
	})
	wg.Go(nothing)
	(*sync.WaitGroup).Go(&wg, nothing)
	wg.Wait()
	Went = true

	return nil
}

// Awaited waits for its task in Handle.
type Awaited struct{}

func (Awaited) Handle(run *workflow.Run) error {
	_, err := run.Go("a", failing).Wait()
	Went = true

	return err
}

// Plain has a goroutine that doesn't touch the run, and one with the work of a run.Go.
type Plain struct{}

func (Plain) Handle(run *workflow.Run) error {
	var wg wait
	wg.Add(1)
	go func() {
		defer wg.Done()
		_ = run.ID()
		_ = fail(context.Background())
		later := func() error { return run.Do("later", fail) }
		nothing := func() {}
		nothing()
		_ = later
	}()
	wg.Wait()
	err := run.Do("a", fail)
	Went = true

	return err
}

// Tasks runs its steps through run.Go.
type Tasks struct{}

func (Tasks) Handle(run *workflow.Run) error {
	a := run.Go("a", failing)
	_, err := a.Wait()
	Went = true

	return err
}
