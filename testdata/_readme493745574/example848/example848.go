package example848

import (
	"context"

	"go.laravel.com/lang"
)

var (
	ctx   context.Context
	name  string
	count int
	_     = []any{ctx, name, count, lang.Get}
)

func _() {
_ = lang.Get(ctx, "Welcome, :name!", "user", name)
}
