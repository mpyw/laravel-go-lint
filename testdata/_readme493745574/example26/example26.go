package example26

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

type Bill struct {
	Total numeric.Decimal `json:"total"`
}

func _() {
_ = ai.AgentOf[Bill]("bills")
}
