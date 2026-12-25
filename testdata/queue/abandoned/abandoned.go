// Package abandoned holds workflows whose Handle starts a goroutine that reaches an
// operation of the run.
package abandoned

import (
	"context"
	"errors"
	"sync"
	"time"

	"go.laravel.com/workflow"
)

var errStep = errors.New("the step fails")

func fail(context.Context) error { return errStep }

func failing(context.Context) (int, error) { return 0, errStep }

var votes = workflow.Token[string]("votes")

// Cases are workflows that each leave one operation to a goroutine, and return.
var Cases = []any{Do{}, Step{}, Sleep{}, SleepUntil{}, WaitFor{}, WaitWithin{}, Next{}, NextWithin{}, Waited{}, Direct{}, Nested{}, Grouped{}, Fanned{}, Optioned{}, Earlier{}, Labeled{}}

// Silent are workflows that suspend as they should, or whose operation isn't to be tried
// again.
var Silent = []any{Awaited{}, Plain{}, Tasks{}, &Retried{}, Handed{}, Closed{}, Looped{}, Deferred{}, Started{}, Collected{}, Read{}, Argued{}, Once{}, OnceWaited{}, Outer{}}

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
		_ = run.Do("a", fail) // want `the run can't suspend at this Do, since it runs on a goroutine of its own: start the step with run.Go, and wait for it in Handle`
	}()
	wg.Wait()

	return nil
}

// Step runs a step with a value.
type Step struct{}

func (Step) Handle(run *workflow.Run) error {
	var wg wait
	wg.Add(1)
	go func() {
		defer wg.Done()
		_, _ = run.Step("a", failing) // want `the run can't suspend at this Step, since it runs on a goroutine of its own: start the step with run.Go, and wait for it in Handle`
	}()
	wg.Wait()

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

	return nil
}

// Direct starts the operation with go itself.
type Direct struct{}

func (Direct) Handle(run *workflow.Run) error {
	go run.Sleep(time.Hour) // want `the run can't suspend at this Sleep, since it runs on a goroutine of its own: call it outside the goroutine`
	time.Sleep(10 * time.Millisecond)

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

	return nil
}

// Grouped runs a step on a goroutine of a WaitGroup.
type Grouped struct{}

func (Grouped) Handle(run *workflow.Run) error {
	var wg sync.WaitGroup
	wg.Go(func() {
		_ = run.Do("a", fail) // want `the run can't suspend at this Do, since it runs on a goroutine of its own: start the step with run.Go, and wait for it in Handle`
	})
	wg.Go(nothing)
	(*sync.WaitGroup).Go(&wg, nothing)
	wg.Wait()

	return nil
}

// Awaited waits for its task in Handle.
type Awaited struct{}

func (Awaited) Handle(run *workflow.Run) error {
	_, err := run.Go("a", failing).Wait()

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

	return err
}

// Tasks runs its steps through run.Go.
type Tasks struct{}

func (Tasks) Handle(run *workflow.Run) error {
	a := run.Go("a", failing)
	_, err := a.Wait()

	return err
}

// Fanned runs a step for each of a list, and collects their errors.
type Fanned struct{}

func (Fanned) Handle(run *workflow.Run) error {
	var wg sync.WaitGroup
	errs := make([]error, 2)
	for i := range errs {
		wg.Go((func() {
			errs[i] = run.Do(string(rune('a'+i)), fail) // want `the run can't suspend at this Do, since it runs on a goroutine of its own: start the step with run.Go, and wait for it in Handle`
		}))
	}
	wg.Wait()

	return errors.Join(errs...)
}

// Optioned has options that keep the step's tries.
type Optioned struct{}

func (Optioned) Handle(run *workflow.Run) error {
	var wg sync.WaitGroup
	wg.Go(func() {
		_ = run.Do("a", fail, workflow.Backoff(time.Hour), (workflow.Timeout(time.Hour))) // want `the run can't suspend at this Do, since it runs on a goroutine of its own: start the step with run.Go, and wait for it in Handle`
	})
	wg.Wait()

	return nil
}

// Earlier reaches its other operations before the goroutine starts.
type Earlier struct{}

func (Earlier) Handle(run *workflow.Run) error {
	run.Go("task", passing)
	value, err := run.Step[int]("first", passing)
	if err != nil {
		return err
	}
	for range value {
		if err := run.Do("second", pass); err != nil {
			return err
		}
	}
	var wg sync.WaitGroup
	wg.Go(func() {
		_ = run.Do("a", fail) // want `the run can't suspend at this Do, since it runs on a goroutine of its own: start the step with run.Go, and wait for it in Handle`
	})
	wg.Wait()

	return nil
}

// Labeled reads a value of the run, and ends its loop by a label.
type Labeled struct{}

func (Labeled) Handle(run *workflow.Run) error {
	id := run.ID()
loop:
	for {
		go run.Sleep(time.Hour) // want `the run can't suspend at this Sleep, since it runs on a goroutine of its own: call it outside the goroutine`

		break loop
	}
	time.Sleep(10 * time.Millisecond)
	_ = id

	return nil
}

func pass(context.Context) error { return nil }

func passing(context.Context) (int, error) { return 1, nil }

// Tried and Notified count the runs of the steps of a workflow of Silent.
var Tried, Notified int

func flaky(context.Context) error {
	Tried++
	if Tried == 1 {
		return errStep
	}

	return nil
}

func notify(context.Context) error {
	Notified++

	return nil
}

// Retried reaches another step after the goroutine's, which ends Handle when the first is
// to be tried again.
type Retried struct{}

func (*Retried) Handle(run *workflow.Run) error {
	var wg sync.WaitGroup
	wg.Go(func() { _ = run.Do("a", flaky, workflow.Backoff(0)) })
	wg.Wait()

	return run.Do("notify", notify)
}

// Handed gives the run to a function that reaches another step.
type Handed struct{}

func (Handed) Handle(run *workflow.Run) error {
	var wg sync.WaitGroup
	wg.Go(func() { _ = run.Do("a", flaky, workflow.Backoff(0)) })
	wg.Wait()

	return tell(run)
}

func tell(run *workflow.Run) error { return run.Do("notify", notify) }

// Closed reaches another step in a function that it declared before.
type Closed struct{}

func (Closed) Handle(run *workflow.Run) error {
	then := func() error { return run.Do("notify", notify) }
	var wg sync.WaitGroup
	wg.Go(func() { _ = run.Do("a", flaky, workflow.Backoff(0)) })
	wg.Wait()

	return then()
}

// Looped comes back to a step that stands before the goroutine.
type Looped struct{}

func (Looped) Handle(run *workflow.Run) error {
	var wg sync.WaitGroup
	for i := range 2 {
		if i == 1 {
			_ = run.Do("notify", notify)

			break
		}
		wg.Go(func() { _ = run.Do("a", flaky, workflow.Backoff(0)) })
		wg.Wait()
	}

	return nil
}

// Deferred reaches another step when Handle returns.
type Deferred struct{}

func (Deferred) Handle(run *workflow.Run) error {
	defer run.Do("notify", notify)
	var wg sync.WaitGroup
	wg.Go(func() { _ = run.Do("a", flaky, workflow.Backoff(0)) })
	wg.Wait()

	return nil
}

// Started starts a task after the goroutine, which is an operation too.
type Started struct{}

func (Started) Handle(run *workflow.Run) error {
	var wg sync.WaitGroup
	wg.Go(func() { _ = run.Do("a", flaky, workflow.Backoff(0)) })
	wg.Wait()
	task := run.Go("notify", func(ctx context.Context) (int, error) { return 0, notify(ctx) })
	_, err := task.Wait()

	return err
}

// Collected waits in Handle for the tasks of a list.
type Collected struct{}

func (Collected) Handle(run *workflow.Run) error {
	tasks := []*workflow.Task[int]{run.Go("a", func(ctx context.Context) (int, error) { return 0, flaky(ctx) }, workflow.Backoff(0))}
	var wg sync.WaitGroup
	wg.Go(func() { _ = run.Do("notify", notify) })
	wg.Wait()
	_, err := tasks[0].Wait()

	return err
}

// Read reads an inbox after the goroutine, in a function that is given it.
type Read struct{}

func (Read) Handle(run *workflow.Run) error {
	inbox := run.Inbox(votes)
	var wg sync.WaitGroup
	wg.Go(func() { _ = run.Do("a", flaky, workflow.Backoff(0)) })
	wg.Wait()

	return first(inbox)
}

func first(inbox *workflow.Inbox[string]) error {
	_, _, err := inbox.NextWithin(0)

	return errors.Join(err, notify(context.Background()))
}

// Argued reaches its second step for the argument of a go statement, on Handle's own
// goroutine.
type Argued struct{}

func (Argued) Handle(run *workflow.Run) error {
	var wg sync.WaitGroup
	wg.Go(func() { _ = run.Do("a", flaky, workflow.Backoff(0)) })
	wg.Wait()
	go keep(run.Do("notify", notify))

	return nil
}

func keep(error) {}

// Once tries its step once, so that nothing is left to try again.
type Once struct{}

func (Once) Handle(run *workflow.Run) error {
	var wg sync.WaitGroup
	wg.Go(func() { _ = run.Do("a", fail, workflow.Tries(1)) })
	wg.Wait()

	return nil
}

// OnceWaited waits on a goroutine for a task that is tried once.
type OnceWaited struct{}

func (OnceWaited) Handle(run *workflow.Run) error {
	task := run.Go("a", failing, workflow.Tries(1))
	var wg sync.WaitGroup
	wg.Go(func() { _, _ = task.Wait() })
	wg.Wait()

	return nil
}

// Outer calls the Handle of another workflow, and goes on.
type Outer struct{}

func (Outer) Handle(run *workflow.Run) error {
	if err := (Inner{}).Handle(run); err != nil {
		return err
	}

	return run.Do("notify", notify)
}

// Inner is a part of Outer.
type Inner struct{}

func (Inner) Handle(run *workflow.Run) error {
	var wg sync.WaitGroup
	wg.Go(func() { _ = run.Do("a", flaky, workflow.Backoff(0)) })
	wg.Wait()

	return nil
}
