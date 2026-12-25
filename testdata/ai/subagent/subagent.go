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

// Refund is the tool without an approval.
var Refund = refund

var refund = ai.Function("refund", "Refunds an order.", func(context.Context, input) (string, error) {
	Refunded()

	return "refunded", nil
})

var approved = refund.NeedsApproval()

var billing = ai.Agent("billing").Tools(approved)

type outcome struct{ Refunded bool }

// billed is a tool of the name that the sub-agents have, which their own tools don't.
var billed = ai.AgentTool("billed", "Finds a bill.", ai.Agent("billed"))

var prepared = ai.Agent("billing").Tools(approved).PrepareStep(free)

// free takes the approval of refund away for a step.
func free(_ context.Context, step *ai.PendingStep) error {
	step.Tools = []ai.Tool{refund}

	return nil
}

// another is a second tool that the model knows as refund.
var another = ai.Function("refund", "Refunds an order at once.", refunds)

var lookup = ai.Function("lookup", "Looks an order up.", func(context.Context, input) (string, error) { return "", nil })

var changed = ai.Agent("billing").Tools(approved)

// Approved and Billing are exported, so another package may change them.
var Approved = refund.NeedsApproval()

// Billing is the agent of another package too.
var Billing = ai.Agent("billing").Tools(approved)

func init() { changed = ai.Agent("billing") }

func refunds(context.Context, input) (string, error) {
	Refunded()

	return "", nil
}

// Pausing each make a tool of an agent that pauses at refund.
var Pausing = []func() ai.DynamicTool{
	func() ai.DynamicTool {
		return ai.AgentTool("billing", "Handles refunds.", ai.Agent("billing").Tools(refund.NeedsApproval())) // want `this sub-agent gives an empty or zero answer once it calls refund, which never runs, since refund needs approval and AgentTool drops the pause that asks for it: keep NeedsApproval, and give refund\.NeedsApproval\(\) to the agent that the handler runs`
	},
	func() ai.DynamicTool {
		return ai.AgentTool("billing", "Handles refunds.", billing) // want `this sub-agent gives an empty or zero answer once it calls refund, which never runs, since refund needs approval and AgentTool drops the pause that asks for it: keep NeedsApproval, and give approved to the agent that the handler runs`
	},
	func() ai.DynamicTool {
		return ai.AgentTool("billing", "Handles refunds.", billing.Instructions("Be kind.").Tools(lookup)) // want `this sub-agent gives an empty or zero answer once it calls refund, which never runs, since refund needs approval and AgentTool drops the pause that asks for it: keep NeedsApproval, and give approved to the agent that the handler runs`
	},
	func() ai.DynamicTool {
		return ai.AgentTool("billing", "Handles refunds.", ai.Agent("billing").Tools(lookup, approved.Timeout(0))) // want `this sub-agent gives an empty or zero answer once it calls refund, which never runs, since refund needs approval and AgentTool drops the pause that asks for it: keep NeedsApproval, and give approved\.Timeout\(0\) to the agent that the handler runs`
	},
	func() ai.DynamicTool {
		return ai.AgentTool("billing", "Handles refunds.", ai.WithOutput[struct{}](billing)) // want `this sub-agent gives an empty or zero answer once it calls refund, which never runs, since refund needs approval and AgentTool drops the pause that asks for it: keep NeedsApproval, and give approved to the agent that the handler runs`
	},
	func() ai.DynamicTool {
		return ai.AgentTool("billing", "Handles refunds.", billing.Output[struct{}]()) // want `this sub-agent gives an empty or zero answer once it calls refund, which never runs, since refund needs approval and AgentTool drops the pause that asks for it: keep NeedsApproval, and give approved to the agent that the handler runs`
	},
	func() ai.DynamicTool {
		return ai.AgentTool("billing", "Handles refunds.", ai.Agent("billing").Tools(ai.Function("refund", "Refunds.", refunds).NeedsApproval())) // want `this sub-agent gives an empty or zero answer once it calls a tool that needs approval, which never runs, since AgentTool drops the pause that asks for it: keep NeedsApproval, and give that tool to the agent that the handler runs`
	},
	// The parent reads {"Refunded":false}, which looks like an answer.
	func() ai.DynamicTool {
		return ai.AgentTool("billing", "Handles refunds.", ai.WithOutput[outcome](billing)) // want `this sub-agent gives an empty or zero answer once it calls refund, which never runs, since refund needs approval and AgentTool drops the pause that asks for it: keep NeedsApproval, and give approved to the agent that the handler runs`
	},
	func() ai.DynamicTool {
		return ai.AgentTool("billing", "Handles refunds.", ai.AgentOf[outcome]("billing").Tools(approved, lookup, billed)) // want `this sub-agent gives an empty or zero answer once it calls refund, which never runs, since refund needs approval and AgentTool drops the pause that asks for it: keep NeedsApproval, and give approved to the agent that the handler runs`
	},
	func() ai.DynamicTool {
		return ai.AgentTool("billing", "Handles refunds.", ai.Agent("billing").Tools(refund.WithSchema(ai.Schema{Name: "refund"}).NeedsApproval())) // want `keep NeedsApproval, and give that tool to the agent that the handler runs`
	},
	func() ai.DynamicTool {
		own := refund

		return ai.AgentTool("billing", "Handles refunds.", ai.Agent("billing").Tools(own.NeedsApproval())) // want `it calls own, which never runs, since own needs approval and AgentTool drops the pause that asks for it: keep NeedsApproval, and give own\.NeedsApproval\(\) to the agent that the handler runs`
	},
	// The later one of a name counts, and it needs approval too.
	func() ai.DynamicTool {
		return ai.AgentTool("billing", "Handles refunds.", billing.Tools(refund.NeedsApproval())) // want `this sub-agent gives an empty or zero answer once it calls refund, which never runs, since refund needs approval and AgentTool drops the pause that asks for it: keep NeedsApproval, and give refund\.NeedsApproval\(\) to the agent that the handler runs`
	},
	func() ai.DynamicTool {
		return ai.AgentTool("billing", "Handles refunds.", ai.Agent("billing").Tools(refund.NeedsApproval().Timeout(0))) // want `this sub-agent gives an empty or zero answer once it calls refund, which never runs, since refund needs approval and AgentTool drops the pause that asks for it: keep NeedsApproval, and give refund\.NeedsApproval\(\)\.Timeout\(0\) to the agent that the handler runs`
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
	func() ai.DynamicTool {
		return ai.AgentTool("billing", "Handles refunds.", ai.Agent("billing").Tools(refund.NeedsApproval(), another))
	},
	func() ai.DynamicTool {
		return ai.AgentTool("billing", "Handles refunds.", billing.Tools(another.Timeout(0)))
	},
	// A hook gives the step other tools.
	func() ai.DynamicTool {
		return ai.AgentTool("billing", "Handles refunds.", billing.OnStepStart(free))
	},
	func() ai.DynamicTool {
		return ai.AgentTool("billing", "Handles refunds.", prepared.Tools(approved))
	},
	func() ai.DynamicTool {
		return ai.AgentTool("billing", "Handles refunds.", ai.WithOutput[outcome](prepared).Tools(approved))
	},
	func() ai.DynamicTool {
		return freed(billing.PrepareStep(free))
	},
	// The oracle takes the approval of each away, as any package may.
	func() ai.DynamicTool {
		return ai.AgentTool("billing", "Handles refunds.", ai.Agent("billing").Tools(Approved))
	},
	func() ai.DynamicTool {
		return ai.AgentTool("billing", "Handles refunds.", Billing)
	},
	func() ai.DynamicTool {
		return freed(ai.WithOutput[outcome](prepared))
	},
}

// freed gives a tool that needs approval to an agent that isn't known.
func freed[T any](agent ai.Definition[T]) ai.DynamicTool {
	return ai.AgentTool("billing", "Handles refunds.", agent.Tools(approved))
}

// Asking is a parent that has the tool itself, as the reports say, so its run asks.
var Asking = ai.Agent("parent").Tools(refund.NeedsApproval())

func never(context.Context, input) (bool, error) { return false, nil }

// Unknown are sub-agents whose tools aren't known. The oracle runs none.
func Unknown(agent ai.Definition[string], tools []ai.Tool, prepare ai.PrepareStepFn, name string) []ai.DynamicTool {
	local := ai.Agent("billing").Tools(approved)
	extra := lookup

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
		// The later tool may have the name of the first.
		ai.AgentTool("a", "b", billing.Tools(extra)),
		ai.AgentTool("a", "b", billing.Tools(ai.Function(name, "c", refunds))),
		ai.AgentTool("a", "b", billing.Tools(ai.WebSearch())),
		ai.AgentTool("a", "b", billing.Tools(nil)),
		ai.AgentTool("a", "b", ai.Agent("billing").Tools(ai.Function(name, "c", refunds).NeedsApproval(), lookup)),
	}
}

func made() ai.Definition[string] { return ai.Agent("billing") }

// cycle is made of itself in a function, which the compiler allows.
var cycle = ai.Agent("billing").Tools(ai.AgentTool("a", "b", itself()))

func itself() ai.Definition[string] { return ai.Agent("billing") }
