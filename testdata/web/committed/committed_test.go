package committed

import (
	"context"
	"testing"

	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/web"
)

// TestCommit commits a failed response on purpose, which no analyzer reports.
func TestCommit(t *testing.T) {
	_, _ = db.TransactionValue(t.Context(), func(ctx context.Context) (*web.Response, error) {
		if err := model.Create(ctx, order(ctx)); err != nil {
			return nil, err
		}
		if err := model.Create(ctx, item(ctx)); err != nil {
			return web.Fail(err), nil
		}
		return web.NoContent(), nil
	})
}
