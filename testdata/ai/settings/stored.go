package settings

import (
	"context"

	"go.laravel.com/ai"
)

// Lost each set what only a stored conversation keeps, on a prompt that stores none.
var Lost = []func(ctx context.Context) error{
	func(ctx context.Context) error {
		_, err := ai.Agent("support").Prompt("q").Meta("ticket", "T-1").Run(ctx) // want `Meta is never stored, since this prompt stores no conversation: add Remember\(\) or ForUser`

		return err
	},
	func(ctx context.Context) error {
		_, err := ai.Prompt("q").ConversationTitle("Refunds").Run(ctx) // want `ConversationTitle is never stored, since this prompt stores no conversation: add Remember\(\) or ForUser`

		return err
	},
	func(ctx context.Context) error {
		for _, err := range Support.Messages().Meta("ticket", "T-1").MaxSteps(2).Stream(ctx).Events() { // want `Meta is never stored, since this prompt stores no conversation: add Remember\(\) or ForUser`
			if err != nil {
				return err
			}
		}

		return nil
	},
	func(ctx context.Context) error {
		_, err := ai.Structured[struct{}]("q").Meta("ticket", "T-1").Run(ctx) // want `Meta is never stored, since this prompt stores no conversation: add Remember\(\) or ForUser`

		return err
	},
}

// Stored each store the conversation that the setting is of.
var Stored = []func(ctx context.Context) error{
	func(ctx context.Context) error {
		_, err := ai.Prompt("q").Meta("ticket", "T-1").Remember().Run(ctx)

		return err
	},
	func(ctx context.Context) error {
		_, err := Support.Prompt("q").ForUser(ai.OwnerFor("7")).ConversationTitle("Refunds").Run(ctx)

		return err
	},
	func(ctx context.Context) error {
		_, err := Support.Prompt("q").Meta("ticket", "T-1").Conversation("", ai.OwnerFor("7")).Run(ctx)

		return err
	},
}

// Elsewhere may store, in a way that the chain doesn't show. The oracle runs none.
func Elsewhere(ctx context.Context, pending ai.Pending[string], agent ai.Definition[string], id ai.ConversationID, decisions ai.Decisions) {
	_, _ = pending.Meta("ticket", "T-1").Run(ctx)
	_, _ = ai.Output[struct{}](ai.Prompt("q").Meta("ticket", "T-1")).Run(ctx)
	_, _ = remembered(ai.Prompt("q")).Meta("ticket", "T-1").Run(ctx)
	_, _ = agent.Resume(id, decisions).Meta("ticket", "T-1").Run(ctx)
	_, _ = ai.Prompt("q").Continue(id).Meta("ticket", "T-1").Run(ctx)
	kept := ai.Prompt("q").Meta("ticket", "T-1")
	_, _ = kept.Remember().Run(ctx)
}

// Others start a chain at a call that isn't a method of ai.
func Others(ctx context.Context, make []func() ai.Pending[string], mine prompts) {
	_, _ = make[0]().Meta("ticket", "T-1").Run(ctx)
	_, _ = mine.of[0](ctx).Meta("ticket", "T-1").Run(ctx)
	_, _ = mine.pending().Meta("ticket", "T-1").Run(ctx)
}

type prompts struct {
	of []func(context.Context) ai.Pending[string]
}

func (prompts) pending() ai.Pending[string] { return ai.Prompt("q").Remember() }

func remembered(p ai.Pending[string]) ai.Pending[string] { return p.Remember() }
