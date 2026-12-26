// Package settings holds settings of agents and prompts that have no effect, for the
// analyzer aiagent. The wants are its words, since the framework says nothing.
package settings

import (
	"context"
	"time"

	"go.laravel.com/ai"
)

// Support is an agent.
var Support = ai.Agent("support")

type wrapped struct{ ai.Definition[string] }

// Timeouts each set a Timeout that nothing reads.
var Timeouts = []func(ctx context.Context) error{
	func(ctx context.Context) error {
		_, err := ai.Prompt("q").Timeout(time.Second).Run(ctx) // want `Timeout is never read by ai, so it limits nothing: give Run a context from context\.WithTimeout instead`

		return err
	},
	func(ctx context.Context) error {
		agent := ai.Agent("a").Timeout(time.Second) // want `Timeout is never read by ai, so it limits nothing`
		_, err := agent.Prompt("q").Run(ctx)

		return err
	},
	func(ctx context.Context) error {
		_, err := ai.Agent("a").Timeout(time.Second).Prompt("q").MaxSteps(2).Run(ctx) // want `Timeout is never read by ai, so it limits nothing: give Run a context from context\.WithTimeout instead`

		return err
	},
	func(ctx context.Context) error {
		_, err := (Support.Prompt("q").Timeout(time.Second)).Run(ctx) // want `Timeout is never read by ai, so it limits nothing: give Run a context from context\.WithTimeout instead`

		return err
	},
	func(ctx context.Context) error {
		for _, err := range ai.Prompt("q").Timeout(time.Second).Stream(ctx).Events() { // want `Timeout is never read by ai, so it limits nothing`
			if err != nil {
				return err
			}
		}

		return nil
	},
	func(ctx context.Context) error {
		_, err := wrapped{Support}.Timeout(time.Second).Prompt("q").Run(ctx) // want `Timeout is never read by ai, so it limits nothing: give Run a context from context\.WithTimeout instead`

		return err
	},
	func(ctx context.Context) error {
		pending := ai.Prompt("q")
		pending = pending.Timeout(wait()) // want `Timeout is never read by ai, so it limits nothing`
		_, err := pending.Run(ctx)

		return err
	},
	func(ctx context.Context) error {
		return run(ctx, ai.Prompt("q").Timeout(time.Second)) // want `Timeout is never read by ai, so it limits nothing$`
	},
}

func run(ctx context.Context, p ai.Pending[string]) error {
	_, err := p.Run(ctx)

	return err
}

func wait() time.Duration { return time.Second }

// Dropped drop the copy that Timeout returns. builderresult leaves them to aiagent, since to
// use the copy wouldn't limit anything either.
func Dropped() {
	agent := ai.Agent("a")
	agent.Timeout(time.Second) // want `Timeout is never read by ai, so it limits nothing$`
	pending := ai.Prompt("q")
	_ = pending.Timeout(time.Second) // want `Timeout is never read by ai, so it limits nothing$`
}

// Limited set no limit that is lost: the Timeout of a tool, an image, and a
// classification work, and zero sets none anywhere. A method value isn't read.
func Limited(ctx context.Context, tool ai.FunctionTool[struct{}]) {
	_, _ = ai.Prompt("q").Timeout(0).Run(ctx)
	_, _ = ai.Prompt("q").Timeout(-time.Second).Run(ctx)
	_ = tool.Timeout(time.Second)
	_, _ = ai.Image("a cat").Timeout(time.Second).Run(ctx)
	_ = ai.Classify("x").Timeout(time.Second)
	timeout := ai.Prompt("q").Timeout
	_, _ = timeout(time.Second).Run(ctx)
	_, _ = ai.Pending[string].Timeout(ai.Prompt("q"), time.Second).Run(ctx)
}
