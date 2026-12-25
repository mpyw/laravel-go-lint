// Package subagent holds sub-agents whose tools need an approval, for the analyzer
// aiagent. The wants are its words, since the framework says nothing.
package subagent

import (
	"context"

	"go.laravel.com/ai"
)

// Refunded is called by the refund tool. The oracle sets it.
var Refunded = func() {}

type input struct{}

var refund = ai.Function("refund", "Refunds an order.", func(context.Context, input) (string, error) {
	Refunded()

	return "refunded", nil
})

var approved = refund.NeedsApproval()

var billing = ai.Agent("billing").Tools(approved)

var lookup = ai.Function("lookup", "Looks an order up.", func(context.Context, input) (string, error) { return "", nil })

var changed = ai.Agent("billing").Tools(approved)

func init() { changed = ai.Agent("billing") }

func refunds(context.Context, input) (string, error) {
	Refunded()

	return "", nil
}

// Pausing each make a tool of an agent that pauses at refund.
var Pausing = []func() ai.DynamicTool{
	func() ai.DynamicTool {
		return ai.AgentTool("billing", "Handles refunds.", ai.Agent("billing").Tools(refund.NeedsApproval())) // want `this sub-agent answers with nothing once it calls refund, since refund needs approval, and AgentTool drops the pause that asks for it`
	},
	func() ai.DynamicTool {
		return ai.AgentTool("billing", "Handles refunds.", billing) // want `this sub-agent answers with nothing once it calls refund, since refund needs approval, and AgentTool drops the pause that asks for it`
	},
	func() ai.DynamicTool {
		return ai.AgentTool("billing", "Handles refunds.", billing.Instructions("Be kind.").Tools(lookup)) // want `this sub-agent answers with nothing once it calls refund, since refund needs approval, and AgentTool drops the pause that asks for it`
	},
	func() ai.DynamicTool {
		return ai.AgentTool("billing", "Handles refunds.", ai.Agent("billing").Tools(lookup, approved.Timeout(0))) // want `this sub-agent answers with nothing once it calls refund, since refund needs approval, and AgentTool drops the pause that asks for it`
	},
	func() ai.DynamicTool {
		return ai.AgentTool("billing", "Handles refunds.", ai.WithOutput[struct{}](billing)) // want `this sub-agent answers with nothing once it calls refund, since refund needs approval, and AgentTool drops the pause that asks for it`
	},
	func() ai.DynamicTool {
		return ai.AgentTool("billing", "Handles refunds.", billing.Output[struct{}]()) // want `this sub-agent answers with nothing once it calls refund, since refund needs approval, and AgentTool drops the pause that asks for it`
	},
	func() ai.DynamicTool {
		return ai.AgentTool("billing", "Handles refunds.", ai.Agent("billing").Tools(ai.Function("refund", "Refunds.", refunds).NeedsApproval())) // want `this sub-agent answers with nothing once it calls a tool that needs approval, since AgentTool drops the pause that asks for it`
	},
	func() ai.DynamicTool {
		extra := lookup

		return ai.AgentTool("billing", "Handles refunds.", billing.Tools(extra)) // want `this sub-agent answers with nothing once it calls refund, since refund needs approval, and AgentTool drops the pause that asks for it`
	},
	func() ai.DynamicTool {
		return ai.AgentTool("billing", "Handles refunds.", ai.Agent("billing").Tools(refund.NeedsApproval().Timeout(0))) // want `this sub-agent answers with nothing once it calls refund, since refund needs approval, and AgentTool drops the pause that asks for it`
	},
}

// Running each make a tool of an agent whose tools run.
var Running = []func() ai.DynamicTool{
	func() ai.DynamicTool {
		return ai.AgentTool("billing", "Handles refunds.", ai.Agent("billing").Tools(refund))
	},
	func() ai.DynamicTool {
		return ai.AgentTool("billing", "Handles refunds.", ai.Agent("billing").Tools(refund.NeedsApprovalWhen(never)))
	},
	func() ai.DynamicTool {
		return ai.AgentTool("billing", "Handles refunds.", ai.Agent("billing").Tools(approved.NeedsApprovalWhen(never)))
	},
	// The later tool of one name takes the place of the earlier one.
	func() ai.DynamicTool {
		return ai.AgentTool("billing", "Handles refunds.", ai.Agent("billing").Tools(refund.NeedsApproval(), refund))
	},
	func() ai.DynamicTool {
		return ai.AgentTool("billing", "Handles refunds.", billing.Tools(refund))
	},
}

func never(context.Context, input) (bool, error) { return false, nil }

// Unknown are sub-agents whose tools aren't known. The oracle runs none.
func Unknown(agent ai.Definition[string], tools []ai.Tool, prepare ai.PrepareStepFn) []ai.DynamicTool {
	local := ai.Agent("billing").Tools(approved)

	return []ai.DynamicTool{
		ai.AgentTool("a", "b", agent),
		ai.AgentTool("a", "b", local),
		ai.AgentTool("a", "b", changed),
		ai.AgentTool("a", "b", ai.Agent("billing").Tools(tools...)),
		ai.AgentTool("a", "b", billing.PrepareStep(prepare)),
		ai.AgentTool("a", "b", billing.ToolChoice(ai.ToolChoiceNone)),
		ai.AgentTool("a", "b", billing.Tools(tools...)),
		ai.AgentTool("a", "b", made()),
		ai.AgentTool("a", "b", ai.Agent("billing").Tools(nil)),
		ai.AgentTool("a", "b", cycle),
	}
}

func made() ai.Definition[string] { return ai.Agent("billing") }

// cycle is made of itself in a function, which the compiler allows.
var cycle = ai.Agent("billing").Tools(ai.AgentTool("a", "b", itself()))

func itself() ai.Definition[string] { return ai.Agent("billing") }
