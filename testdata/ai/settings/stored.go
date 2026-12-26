// Package settings holds settings of agents and prompts that have no effect, for the
// analyzer aiagent. The wants are its words, since the framework says nothing.
package settings

import (
	"context"

	"go.laravel.com/ai"
)

// Support is an agent.
var Support = ai.Agent("support")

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

// Resumed each go on from the token of a paused run, which makes no conversation, so
// Remember is no fix. The oracle pauses a run of Asking, and gives each its token.
var Resumed = []func(ctx context.Context, token ai.ApprovalToken, decisions ai.Decisions) error{
	func(ctx context.Context, token ai.ApprovalToken, decisions ai.Decisions) error {
		_, err := Asking.ContinueWith(token, decisions).Meta("ticket", "T-1").Run(ctx) // want `Meta is never stored, since this prompt stores no conversation$`

		return err
	},
	func(ctx context.Context, token ai.ApprovalToken, decisions ai.Decisions) error {
		_, err := Asking.Prompt("").ConversationTitle("Refunds").Approvals(token, decisions).Run(ctx) // want `ConversationTitle is never stored, since this prompt stores no conversation$`

		return err
	},
}

// Misplaced each add Remember to a resumed run, which stores messages of no conversation.
var Misplaced = []func(ctx context.Context, token ai.ApprovalToken, decisions ai.Decisions) error{
	func(ctx context.Context, token ai.ApprovalToken, decisions ai.Decisions) error {
		_, err := Asking.ContinueWith(token, decisions).Meta("ticket", "T-1").Remember().Run(ctx)

		return err
	},
	func(ctx context.Context, token ai.ApprovalToken, decisions ai.Decisions) error {
		_, err := Asking.Prompt("").Approvals(token, decisions).Meta("ticket", "T-1").ForUser(ai.OwnerFor("7")).Run(ctx)

		return err
	},
}

// Asking has a tool that needs approval.
var Asking = ai.Agent("asking").Tools(ai.Function("refund", "Refunds an order.", func(context.Context, struct{}) (string, error) { return "refunded", nil }).NeedsApproval())

// Stored each store the conversation that the setting is of.
var Stored = []func(ctx context.Context) error{
	func(ctx context.Context) error {
		_, err := ai.Prompt("q").Meta("ticket", "T-1").Remember().Run(ctx)

		return err
	},
	func(ctx context.Context) error {
		for _, err := range Support.Messages(ai.UserMessage("q")).Meta("ticket", "T-1").Remember().Stream(ctx).Events() {
			if err != nil {
				return err
			}
		}

		return nil
	},
	func(ctx context.Context) error {
		_, err := ai.Structured[struct{}]("q").Meta("ticket", "T-1").ForUser(ai.OwnerFor("7")).Run(ctx)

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
