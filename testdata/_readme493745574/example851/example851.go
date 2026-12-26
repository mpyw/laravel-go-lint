package example851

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
_ = lang.Choice(ctx, count, "One of :total files", ":count of :total files", "total", 9)
}
