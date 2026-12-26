package example21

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

type Label string

func (Label) Schema() ai.Schema {
	return ai.Schema{Raw: map[string]any{"type": "string", "enum": []any{"billing", "shipping"}}}
}

type Ticket struct {
	Labels []Label `json:"labels"`
}

func _() {
_ = ai.AgentOf[Ticket]("triage")
}
