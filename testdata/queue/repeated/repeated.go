// Package repeated holds the cases of the operations of a workflow that reach a name.
// A run of one with a report fails.
package repeated

import (
	"context"
	"errors"
	"fmt"
	"time"

	"go.laravel.com/workflow"
)

// A Flow is a workflow that runs one of Cases.
type Flow struct{ Case int }

// Handle runs the case.
func (f Flow) Handle(run *workflow.Run) error { return Cases[f.Case](run) }

// Run is another name of the framework's type.
type Run = workflow.Run

const (
	send     = "send"
	approved = workflow.Token[string]("orders.1.approved")
	votes    = workflow.Token[int]("orders.1.votes")
)

func work(context.Context) error { return nil }

func count(context.Context) (int, error) { return 1, nil }

func refused(context.Context) error { return workflow.Fatal(errors.New("the card was declined")) }

func check() error { return nil }

func ready() bool { return true }

var errClosed = errors.New("the shop is closed")

// Cases are what a workflow does.
var Cases = []func(run *workflow.Run) error{
	// Two steps have one name.
	func(run *workflow.Run) error {
		if err := run.Do("send", work); err != nil {
			return err
		}

		return run.Do("send", work) // want "the step `send` runs twice: give each step its own name"
	},
	func(run *Run) error {
		n, err := run.Step("count", count)
		if err != nil {
			return err
		}
		task := run.Go("count", count) // want "the step `count` runs twice: give each step its own name"
		m, err := task.Wait()
		_ = n + m

		return err
	},
	func(run *workflow.Run) error {
		_, err := (run).Step[int](send, count)
		if failed := check(); failed != nil {
			return failed
		}
		var again = run.Do("send", work) // want "the step `send` runs twice: give each step its own name"

		return errors.Join(err, again)
	},
	func(run *workflow.Run) error {
		return errors.Join(run.Do("send", work), run.Do("send", work)) // want "the step `send` runs twice: give each step its own name"
	},

	func(run *workflow.Run) error {
		if run.Do("send", work) != nil {
			return errClosed
		}
		if run.Do("send", work) != nil { // want "the step `send` runs twice: give each step its own name"
			return errClosed
		}

		return nil
	},

	// What is between them doesn't leave.
	func(run *workflow.Run) error {
		_ = run.Do("send", work)
		done := func() bool { return true }
		if done() {
			if err := run.Do("thank", work); err != nil {
				return err
			}
		}
		for range 3 {
			_ = done()
		}
		_ = run.Do("send", work) // want "the step `send` runs twice: give each step its own name"
		_ = run.Do("send", work) // want "the step `send` runs twice: give each step its own name"

		return nil
	},

	// The two are in a block of their own.
	func(run *workflow.Run) error {
		if ready() {
			_ = run.Do("send", work)
			_ = run.Do("send", work) // want "the step `send` runs twice: give each step its own name"
		}

		return nil
	},
	func(run *workflow.Run) error {
		switch {
		case ready():
			_ = run.Do("send", work)
			_ = run.Do("send", work) // want "the step `send` runs twice: give each step its own name"
		}

		return nil
	},
	func(run *workflow.Run) error {
		select {
		default:
			_ = run.Do("send", work)
			_ = run.Do("send", work) // want "the step `send` runs twice: give each step its own name"
		}

		return nil
	},

	// Two sleeps have one name.
	func(run *workflow.Run) error {
		if err := run.Sleep(0, workflow.Named("grace")); err != nil {
			return err
		}

		return run.SleepUntil(time.Time{}, workflow.Named("grace")) // want "the sleep `grace` is reached twice: give each sleep its own name"
	},
	func(run *workflow.Run) error {
		_ = run.Sleep(0, workflow.Named("trial"), workflow.Named("grace"))

		return run.Sleep(0, workflow.Named("grace")) // want "the sleep `grace` is reached twice: give each sleep its own name"
	},

	// One token is waited for twice, or its inbox is opened twice.
	func(run *workflow.Run) error {
		if _, _, err := run.WaitWithin(approved, 0); err != nil {
			return err
		}
		_, err := run.WaitFor(workflow.Token[int]("orders.1.approved")) // want "the token `orders.1.approved` is waited for twice: give each wait its own token"

		return err
	},
	func(run *workflow.Run) error {
		if _, _, err := run.Inbox(votes).NextWithin(0); err != nil {
			return err
		}
		_, err := run.Inbox(votes).Next() // want "the inbox read `orders.1.votes #1` is reached twice: read each token's inbox once(?<hint> \\(open the inbox once, before any loop, and read each value from it\\))$"

		return err
	},

	// A loop is certain to run twice.
	func(run *workflow.Run) error {
		for range 2 {
			if err := run.Do("send", work); err != nil { // want "the step `send` runs twice: give each step its own name(?<hint> \\(it is in a loop: put the index of each loop around it in the name\\))$"
				return err
			}
		}

		return nil
	},
	func(run *workflow.Run) error {
		for range []string{"a@example.com", "b@example.com"} {
			if err := check(); err != nil {
				continue
			}
			_ = run.Do("send", work) // want "the step `send` runs twice: give each step its own name(?<hint> \\(it is in a loop: put the index of each loop around it in the name\\))$"
		}

		return nil
	},
	func(run *workflow.Run) error {
		for range 3 {
			_, _, _ = run.Inbox(votes).NextWithin(0) // want "the inbox read `orders.1.votes #1` is reached twice: read each token's inbox once(?<hint> \\(open the inbox once, before any loop, and read each value from it\\))$"
		}

		return nil
	},

	func(run *workflow.Run) error {
		for range 2 {
			_ = run.Sleep(0, workflow.Named("grace")) // want "the sleep `grace` is reached twice: give each sleep its own name(?<hint> \\(it is in a loop: put the index of each loop around it in the name\\))$"
		}

		return nil
	},
	func(run *workflow.Run) error {
		for range 2 {
			_, _, _ = run.WaitWithin(approved, 0) // want "the token `orders\\.1\\.approved` is waited for twice: give each wait its own token(?<hint> \\(it is in a loop: put the index of each loop around it in the token, here and where the run is resumed\\))$"
		}

		return nil
	},

	// One mistake in a loop has one report.
	func(run *workflow.Run) error {
		for range 2 {
			_ = run.Do("send", work)
			_ = run.Do("send", work) // want "the step `send` runs twice: give each step its own name"
		}

		return nil
	},

	// Each has a name of its own, or no name.
	func(run *workflow.Run) error {
		_ = run.Do("send", work)
		_ = run.Do("send again", work)
		_ = run.Sleep(0, workflow.Named("send"))
		_ = run.Sleep(0)
		_ = run.Sleep(0)
		_ = run.Sleep(0, workflow.Named(""))
		_ = run.Sleep(0, workflow.Named(""))
		_, _, _ = run.WaitWithin(approved, 0)
		_, _, _ = run.Inbox(approved).NextWithin(0)

		return nil
	},
	func(run *workflow.Run) error {
		inbox := run.Inbox(votes)
		for range 3 {
			_, _, _ = inbox.NextWithin(0)
		}
		_, _, _ = inbox.NextWithin(0)

		return nil
	},
	func(run *workflow.Run) error {
		for _, name := range []string{"first", "second"} {
			_ = run.Do(name, work)
		}

		return nil
	},

	func(run *workflow.Run) error {
		for day := range 2 {
			for i := range 2 {
				_ = run.Do(fmt.Sprintf("send-%d-%d", day, i), work)
				_ = run.Sleep(0, workflow.Named(fmt.Sprintf("grace-%d-%d", day, i)))
				_, _, _ = run.WaitWithin(workflow.Token[string](fmt.Sprintf("%s.%d.%d", approved, day, i)), 0)
			}
		}

		return nil
	},

	// Only one of the two runs.
	func(run *workflow.Run) error {
		if ready() {
			return run.Do("send", work)
		}

		return run.Do("send", work)
	},
	func(run *workflow.Run) error {
		if ready() {
			_ = run.Do("send", work)
		} else {
			_ = run.Do("send", work)
		}

		return nil
	},
	func(run *workflow.Run) error {
		switch {
		case ready():
			_ = run.Do("send", work)
		default:
			_ = run.Do("send", work)
		}

		return nil
	},
	func(run *workflow.Run) error {
		_ = run.Do("send", work)
		if ready() {
			return nil
		}

		return run.Do("send", work)
	},
	func(run *workflow.Run) error {
		_ = run.Do("send", work)
		if err := check(); err != errClosed {
			return nil
		}

		return run.Do("send", work)
	},
	func(run *workflow.Run) error {
		_ = run.Do("send", work)
		if run != nil {
			return nil
		}

		return run.Do("send", work)
	},
	func(run *workflow.Run) error {
		_ = !ready() && run.Do("send", work) == nil
		_ = ready() || run.Do("send", work) == nil

		return run.Do("send", work)
	},
	func(run *workflow.Run) error {
		later := func() error { return run.Do("send", work) }
		_ = later

		return run.Do("send", work)
	},

	// The second try runs only when the first fails.
	func(run *workflow.Run) error {
		if run.Do("charge", work) == nil {
			return nil
		}

		return run.Do("charge", work)
	},
	func(run *workflow.Run) error {
		err := run.Do("charge", work)
		if err == nil {
			return nil
		}

		return run.Do("charge", work)
	},
	func(run *workflow.Run) error {
		if err := run.Do("charge", refused); err != nil {
			return run.Do("refund", work)
		}

		return run.Do("refund", work)
	},

	// The loop ends early, or runs once.
	func(run *workflow.Run) error {
		for range 3 {
			if err := run.Do("send", work); err == nil {
				break
			}
		}

		return nil
	},
	func(run *workflow.Run) error {
		for range 3 {
			if err := run.Do("send", work); err != nil {
				continue
			} else {
				return nil
			}
		}

		return nil
	},
	func(run *workflow.Run) error {
		for range 1 {
			_ = run.Do("send", work)
		}
		for range []string{"a@example.com"} {
			_ = run.Do("tell", work)
		}

		return nil
	},
	func(run *workflow.Run) error {
		for i := range 2 {
			if i == 0 {
				_ = run.Do("send", work)
			}
		}

		return nil
	},
}
