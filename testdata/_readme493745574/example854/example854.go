package example854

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
var text, key string
_ = lang.Get(ctx, text, "user", name)
_ = lang.Get(ctx, "Welcome, :name!", key, name)
}
