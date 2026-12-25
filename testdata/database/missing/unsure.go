package missing

import (
	"context"
	"database/sql"
	"errors"

	"go.laravel.com/model"
)

// Unsure compares errors that may be sql.ErrNoRows itself, or another value.
func Unsure(ctx context.Context, conn *sql.DB, find func() error, given error) []bool {
	var id int
	scanned := conn.QueryRowContext(ctx, "select 1").Scan(&id)

	mixed := scanned
	if id > 0 {
		_, mixed = model.Find[User](ctx, id)
	}

	_, captured := model.Find[User](ctx, id)
	defer func() { captured = find() }()

	// Delete runs hooks, which may return sql.ErrNoRows.
	deleted := model.Delete(ctx, &User{ID: 1})
	_, many := model.FindMany[User](ctx, []int{1})

	var none error
	_, other := model.Find[User](ctx, id)

	// A value of a map is of no query.
	looked, _ := map[string]error{}["a"]

	return []bool{
		scanned == sql.ErrNoRows,
		mixed == sql.ErrNoRows,
		captured == sql.ErrNoRows,
		deleted == sql.ErrNoRows,
		many == sql.ErrNoRows,
		find() == sql.ErrNoRows,
		given == sql.ErrNoRows,
		none == sql.ErrNoRows,
		looked == sql.ErrNoRows,
		other == sql.ErrTxDone,
		other == nil,
		errors.Unwrap(other) == sql.ErrNoRows,
	}
}
