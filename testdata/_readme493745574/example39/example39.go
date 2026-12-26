package example39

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

type Choice struct {
	Name string  `json:"name" ai:"enum=a|b"`
	Raw  []byte  `json:"raw" ai:"enum=YQ=="`
	Any  any     `json:"any" ai:"enum=a"`
}

func _() {
_ = ai.AgentOf[Choice]("choices")
}
