package example35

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
_ = ai.AgentTool("billing", "Handles refunds.", ai.Agent("billing").Tools(refund.NeedsApproval()).OnStepStart(trim))
}
