package example29

import (
	"context"
	"time"

	"go.laravel.com/ai"
	"go.laravel.com/numeric"
)

type input struct{}

var (
	ctx     context.Context
	q, id   string
	support ai.Definition[string]
	refund  ai.FunctionTool[input]
	lookup  ai.Tool
	trim    ai.StepStartHookFn
	owner   ai.Owner
	_       = []any{ctx, q, id, support, refund, lookup, trim, owner, time.Second, numeric.Parse}
)

func _() {
agent := support.Provider(ai.Provider("openai"))
_, _ = agent.Prompt(q).Failover(ai.Provider("anthropic")).Run(ctx)
}
