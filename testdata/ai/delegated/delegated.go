// Package delegated holds sub-agents with a tool that needs an approval, for the analyzer
// aiagent. The wants are its words, since the framework tells only the parent agent.
package delegated

import (
	"context"
	"encoding/json/jsontext"
	"time"

	"go.laravel.com/ai"
)

// Refunded counts the runs of the tool refund.
var Refunded int

// An Order has the argument of an agent, so that one call fits each tool.
type Order struct {
	Prompt string `json:"prompt"`
}

func refund(context.Context, Order) (string, error) {
	Refunded++

	return "refunded", nil
}

func refundRaw(ctx context.Context, _ jsontext.Value) (any, error) { return refund(ctx, Order{}) }

func never(context.Context, Order) (bool, error) { return false, nil }

const name = "refund"

var (
	plain  = ai.Function(name, "Refunds an order.", refund)
	lookup = ai.Function("lookup", "Looks an order up.", refund)
	// Refund and Billing are written as most programs write a tool and its agent.
	Refund  = ai.Function("refund", "Refunds an order.", refund).NeedsApproval()
	Billing = ai.Agent("billing").Tools(lookup, Refund)

	first, second = ai.Agent("billing"), ai.Agent("billing").Tools(plain.NeedsApproval())
)

// Answer is the output of an agent.
type Answer struct{}

// Refused are sub-agents that can't run refund.
var Refused = []func() ai.Tool{
	func() ai.Tool { return ai.AgentTool("ask_billing", "Investigates refunds.", Billing) }, // want `^"ask_billing" can never run its tool "refund", since the tool needs an approval and a sub-agent can't wait for one: move "refund" to the parent agent$`
	func() ai.Tool { return ai.AgentTool("ask_billing", "", first.Tools(Refund)) },          // want `can never run its tool "refund"`
	func() ai.Tool { return (ai.AgentTool("ask_billing", "", (second))) },                   // want `can never run its tool "refund"`
	func() ai.Tool { return ai.AgentTool("ask_billing", "", Billing).Timeout(time.Minute) }, // want `can never run its tool "refund"`
	// A local variable.
	func() ai.Tool {
		tool := ai.Dynamic("refund", "", ai.Schema{Raw: map[string]any{"type": "object"}}, refundRaw).NeedsApproval().Timeout(time.Minute)
		var agent = ai.Agent("billing").Tools(tool)

		return ai.AgentTool("ask_billing", "", agent) // want `can never run its tool "refund"`
	},
	// The last of the two counts.
	func() ai.Tool {
		return ai.AgentTool("ask_billing", "", ai.Agent("billing").Tools(plain.NeedsApprovalWhen(never).NeedsApproval())) // want `can never run its tool "refund"`
	},
	// A tool that is an agent needs the approval too.
	func() ai.Tool {
		return ai.AgentTool("ask_billing", "", ai.Agent("billing").Tools(ai.AgentTool("refund", "", first).NeedsApproval())) // want `can never run its tool "refund"`
	},
	// Another output keeps the tools.
	func() ai.Tool {
		return ai.AgentTool("ask_billing", "", ai.WithOutput[Answer](Billing)) // want `can never run its tool "refund"`
	},
	func() ai.Tool {
		return ai.AgentTool("ask_billing", "", Billing.Output[Answer]()) // want `can never run its tool "refund"`
	},
	// The tools after it have other names, and one before it is replaced.
	func() ai.Tool {
		return ai.AgentTool("ask_billing", "", ai.AgentOf[Answer]("billing").Tools(plain).Tools(Refund).Tools(lookup, ai.WebSearch())) // want `can never run its tool "refund"`
	},
	// A list has one tool of a name, so the one that isn't known is another.
	func() ai.Tool {
		return ai.AgentTool("ask_billing", "", first.Tools(Refund, given(lookup))) // want `can never run its tool "refund"`
	},
	// None of these changes the tools.
	func() ai.Tool {
		agent := Billing.
			CacheInstructions(true).CacheToolDefinitions(true).Header("X-Team", "billing").Instructions("Be kind.").
			MaxConversationMessages(5).MaxOutputTokens(100).MaxSteps(5).Model(ai.Smartest).
			OnStart(func(context.Context, ai.StartInfo) error { return nil }).
			OnStepFinish(func(context.Context, ai.Step) error { return nil }).
			OnToolStart(func(context.Context, ai.ToolCall) error { return nil }).
			OnToolFinish(func(context.Context, ai.ToolCall, ai.ToolResult) error { return nil }).
			RepairToolCall(func(context.Context, ai.ToolRepairContext) (*ai.ToolCall, error) { return nil, nil }).
			Option("user", "1").Provider(ai.Provider("openai")).Failover(ai.Provider("openai"), ai.Provider("gemini")).
			Reasoning(ai.ReasoningLow).RepairUnknownTools(true).Seed(1).StopSequences("END").StopWhen(ai.StepCountIs(4)).
			Temperature(0.5).Timeout(time.Minute).ToolChoice(ai.ToolChoiceAuto).ToolConcurrency(2).TopP(0.5)

		return ai.AgentTool("ask_billing", "", agent) // want `can never run its tool "refund"`
	},
}

// Running are sub-agents that run refund.
var Running = []func() ai.Tool{
	func() ai.Tool { return ai.AgentTool("ask_billing", "", first.Tools(plain)) },
	func() ai.Tool { return ai.AgentTool("ask_billing", "", first.Tools(Refund.NeedsApprovalWhen(never))) },
	func() ai.Tool { return ai.AgentTool("ask_billing", "", first.Tools(Refund.NeedsApprovalWhen(nil))) },
	// The last tool of a name is the one that runs.
	func() ai.Tool { return ai.AgentTool("ask_billing", "", Billing.Tools(plain)) },
	func() ai.Tool { return ai.AgentTool("ask_billing", "", first.Tools(Refund, plain)) },
	func() ai.Tool { return ai.AgentTool("ask_billing", "", Billing.Tools(given(plain))) },
	func() ai.Tool { return ai.AgentTool("ask_billing", "", Billing.Tools([]ai.Tool{plain}...)) },
	// These replace the tools of a step.
	func() ai.Tool { return ai.AgentTool("ask_billing", "", Billing.PrepareStep(replace)) },
	func() ai.Tool { return ai.AgentTool("ask_billing", "", first.OnStepStart(replace).Tools(Refund)) },
	func() ai.Tool {
		return ai.AgentTool("ask_billing", "", Billing.Use(ai.Middleware{
			Step: func(ctx context.Context, step *ai.PendingStep, next ai.NextStep) (ai.StepOutcome, error) {
				_ = replace(ctx, step)

				return next(ctx, step)
			},
		}))
	},
	// The variable gets another value.
	func() ai.Tool {
		tool := Refund
		tool = plain

		return ai.AgentTool("ask_billing", "", first.Tools(tool))
	},
	func() ai.Tool { return ai.AgentTool("ask_billing", "", first.Tools(loosened)) },
}

var loosened = plain.NeedsApproval()

func init() { loosened = plain }

func given(tool ai.Tool) ai.Tool { return tool }

func replace(_ context.Context, step *ai.PendingStep) error {
	step.Tools = []ai.Tool{plain}

	return nil
}

func agents() (string, ai.Definition[string]) { return "", Billing }

func parts() (string, string, ai.Definition[string]) { return "ask_billing", "", Billing }

// Desk isn't a sub-agent, so a person can approve its call of ask_support.
var Desk = ai.Agent("desk").Tools(ai.AgentTool("ask_support", "", first).NeedsApproval())

// Unsure are agents and names that the code doesn't show in one place.
func Unsure(agent ai.Definition[string], title string) []ai.Tool {
	_, called := agents()
	var _, given = agents()
	var unset ai.Definition[string]

	return []ai.Tool{
		ai.AgentTool("ask_billing", "", agent.Tools(Refund)),
		ai.AgentTool("ask_billing", "", called),
		ai.AgentTool("ask_billing", "", given),
		ai.AgentTool("ask_billing", "", unset.Tools(Refund)),
		ai.AgentTool("ask_billing", "", struct{ ai.Definition[string] }{Billing}.Definition),
		ai.AgentTool(title, "", Billing),
		ai.AgentTool("ask_billing", "", first.Tools(ai.Function(title, "", refund).NeedsApproval())),
		ai.AgentTool(parts()),
	}
}
