package repeated

import (
	"context"
	"fmt"
	"time"

	"go.laravel.com/workflow"
)

// A Steps has methods with the names of a run's.
type Steps struct{ run *workflow.Run }

// Do does nothing.
func (Steps) Do(string, func(context.Context) error) error { return nil }

func (s Steps) inbox(string) *workflow.Inbox[int] { return s.run.Inbox(votes) }

func decision(id int64) workflow.Token[string] {
	return workflow.Token[string](fmt.Sprintf("orders.%d.decision", id))
}

func current(run *workflow.Run) *workflow.Run { return run }

type pointer = *workflow.Run

// Unsure runs operations that reach a name twice, where that isn't certain, or isn't
// shown. The framework refuses many of them.
func Unsure(run, other *workflow.Run, name string, id int64, orders []int64, options []workflow.SleepOption) error {
	// The name isn't a constant.
	_ = run.Do(name, work)
	_ = run.Do(name, work)
	_, _ = run.WaitFor(decision(id))
	_, _ = run.WaitFor(decision(id))
	_ = run.Sleep(time.Hour, workflow.Named(name))
	_ = run.Sleep(time.Hour, workflow.Named(name))
	_ = run.Sleep(time.Hour, options...)
	_ = run.Sleep(time.Hour, options...)
	named := workflow.Named
	_ = run.Sleep(time.Hour, named("grace"))
	_ = run.Sleep(time.Hour, named("grace"))
	_ = run.Sleep(time.Hour, func(name *string) { *name = "grace" })

	// The run isn't a variable, or is another.
	steps := Steps{run}
	_ = steps.run.Do("send", work)
	_ = steps.run.Do("send", work)
	_ = current(run).Do("send", work)
	_ = (*workflow.Run).Do(run, "send", work)
	_ = pointer.Do(run, "send", work)
	_ = other.Do("send", work)
	_ = run.Do("send", work)

	// These are other functions.
	_ = steps.Do("send", work)
	_ = steps.Do("send", work)
	do := run.Do
	_ = do("send", work)
	_, _ = steps.inbox("votes").Next()
	_, _ = steps.inbox("votes").Next()

	// Two inboxes of one token are in variables.
	first, second := run.Inbox(votes), run.Inbox(votes)
	_, _ = first.Next()
	_, _ = second.Next()

	// The statements between them may leave.
	_ = run.Do("pay", work)
	if name == "" {
		panic("no name")
	}
	_ = run.Do("pay", work)
	if err := check(); err != nil || name == "" {
		return err
	}
	_ = run.Do("pay", work)
	{
		_ = run.Do("pay", work)
	}
	defer func() { _ = run.Do("pay", work) }()

	// The loop may run once, or never.
	for range orders {
		_ = run.Do("ship", work)
	}
	for range len(orders) {
		_ = run.Do("ship", work)
	}
	for range "ab" {
		_ = run.Do("ship", work)
	}
	for range map[string]int{name: 1, "b": 2} {
		_ = run.Do("ship", work)
	}
	for i := 0; i < 2; i++ {
		_ = run.Do("ship", work)
	}

	return nil
}
