// Package limits holds limits that a run never reaches.
package limits

import (
	"context"

	"go.laravel.com/ai"
)

// Lookup is a tool that the fake model keeps calling.
var Lookup = ai.Dynamic("lookup", "Looks an order up.", ai.Schema{}, nil)

const many = 20

const unreached = "StepCountIs\\(20\\) never stops this run"

// Late are runs that fail before their condition holds.
var Late = []func(context.Context) error{
	func(ctx context.Context) error {
		_, err := ai.Prompt("go").Tools(Lookup).StopWhen(ai.StepCountIs(20)).Run(ctx) // want "StepCountIs\\(20\\) never stops this run, since the run fails with \\*ai\\.TooManyStepsError when it needs step 11: add MaxSteps\\(20\\)"

		return err
	},
	func(ctx context.Context) error {
		_, err := ai.Agent("support").Tools(Lookup).MaxSteps(5).StopWhen((ai.StepCountIs(many))).Prompt("go").Run(ctx) // want "StepCountIs\\(20\\) never stops this run, since the run fails with \\*ai\\.TooManyStepsError when it needs step 6: raise MaxSteps\\(20\\)"

		return err
	},
	func(ctx context.Context) error {
		// The last MaxSteps counts.
		_, err := ai.AgentOf[string]("support").MaxSteps(30).Tools(Lookup).Prompt("go").StopWhen(ai.StepCountIs(8)).MaxSteps(2).Run(ctx) // want "StepCountIs\\(8\\) never stops this run, since the run fails with \\*ai\\.TooManyStepsError when it needs step 3: raise MaxSteps\\(8\\)"

		return err
	},
	func(ctx context.Context) error {
		// A limit below 1 is 1.
		_, err := ai.Prompt("go").Tools(Lookup).MaxSteps(0).StopWhen(ai.StepCountIs(5)).Run(ctx) // want "StepCountIs\\(5\\) never stops this run, since the run fails with \\*ai\\.TooManyStepsError when it needs step 2: raise MaxSteps\\(5\\)"

		return err
	},
	func(ctx context.Context) error {
		_, err := ai.Prompt("go").Tools(Lookup).RepairUnknownTools(true).StopWhen(ai.StepCountIs(12)).Run(ctx) // want "StepCountIs\\(12\\) never stops this run, since the run fails with \\*ai\\.TooManyStepsError when it needs step 12: add MaxSteps\\(12\\)"

		return err
	},
	func(ctx context.Context) error {
		// The first condition to hold is the lower one.
		_, err := ai.Prompt("go").Tools(Lookup).StopWhen(ai.StepCountIs(30), ai.StepCountIs(15)).Run(ctx) // want "StepCountIs\\(15\\) never stops this run, since the run fails with \\*ai\\.TooManyStepsError when it needs step 11: add MaxSteps\\(15\\)"

		return err
	},
}

// Reached are runs that end at their condition.
var Reached = []func(context.Context) error{
	func(ctx context.Context) error {
		_, err := ai.Agent("support").Tools(Lookup).MaxSteps(-1).StopWhen(ai.StepCountIs(1)).Prompt("go").Run(ctx)

		return err
	},
	func(ctx context.Context) error {
		_, err := ai.Prompt("go").Tools(Lookup).StopWhen(ai.StepCountIs(10)).Run(ctx)

		return err
	},
	func(ctx context.Context) error {
		_, err := ai.Prompt("go").Tools(Lookup).MaxSteps(20).StopWhen(ai.StepCountIs(20)).Run(ctx)

		return err
	},
	func(ctx context.Context) error {
		_, err := ai.Prompt("go").Tools(Lookup).RepairUnknownTools(true).StopWhen(ai.StepCountIs(11)).Run(ctx)

		return err
	},
	func(ctx context.Context) error {
		// Another condition stops the run first.
		_, err := ai.Prompt("go").Tools(Lookup).StopWhen(ai.StepCountIs(20), ai.HasToolCall("lookup")).Run(ctx)

		return err
	},
	func(ctx context.Context) error {
		_, err := ai.Prompt("go").Tools(Lookup).StopWhen(ai.AnyStop(ai.StepCountIs(20), ai.HasToolCall("lookup"))).Run(ctx)

		return err
	},
}

// Unknown are chains whose limit or conditions aren't all written.
func Unknown(ctx context.Context, n int, agent ai.Definition[string], conditions []ai.StopCondition, repair bool) {
	_, _ = agent.Prompt("go").StopWhen(ai.StepCountIs(20)).Run(ctx)
	_, _ = ai.Prompt("go").MaxSteps(n).StopWhen(ai.StepCountIs(20)).Run(ctx)
	_, _ = ai.Prompt("go").StopWhen(ai.StepCountIs(n)).Run(ctx)
	_, _ = ai.Prompt("go").StopWhen(conditions...).Run(ctx)
	_, _ = ai.Prompt("go").RepairUnknownTools(repair).StopWhen(ai.StepCountIs(11)).Run(ctx)
	_, _ = ai.Prompt("go").Run(ctx)
	pending := ai.Prompt("go")
	_, _ = pending.StopWhen(ai.StepCountIs(20)).Run(ctx)
	_, _ = ai.Output[string](ai.Agent("a").Prompt("go")).StopWhen(ai.StepCountIs(20)).Run(ctx)
	// A definition may be given another limit later.
	_ = ai.Agent("support").StopWhen(ai.StepCountIs(20))
}

// Held has a condition that a variable holds, which may be any.
func Held(ctx context.Context, stop ai.StopCondition) error {
	_, err := ai.Prompt("go").Tools(Lookup).StopWhen(stop).Run(ctx)

	return err
}
