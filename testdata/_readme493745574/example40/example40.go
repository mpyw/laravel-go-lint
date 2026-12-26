package example40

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

type Rated struct {
	Level int `json:"level" ai:"enum=1|2"`
}

type Review struct {
	Rated
	Level string `json:"level" ai:"enum=low|high"`
}

func _() {
_ = ai.AgentOf[Review]("reviews")
}
