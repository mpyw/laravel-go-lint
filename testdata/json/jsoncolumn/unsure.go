package jsoncolumn

import (
	"context"
	"time"

	"go.laravel.com/db"
)

// A Row has fields that are no columns, or whose types aren't known.
type Row[T any] struct {
	Value   db.JSON[T]
	Skipped db.JSON[time.Duration] `db:"-"`
	Listed  []db.JSON[time.Duration]
	Wait    time.Duration
}

// Unsure are writes that may be encoded, or whose mistake isn't read.
func Unsure(ctx context.Context, value any, column string) {
	_ = db.NewJSON(value)
	_ = db.Values{column: time.Second, "wait": time.Second, "meta->raw": db.Expr{SQL: "?", Args: []any{time.Second}}}
	_ = map[string]any{"meta->wait": time.Second}
}
