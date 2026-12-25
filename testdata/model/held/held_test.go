package held

import (
	"context"
	"testing"

	"go.laravel.com/db"
	"go.laravel.com/model"
)

// A test may show that Update does nothing.
func unchanged(ctx context.Context, t *testing.T, post *Post) {
	if err := model.Update(ctx, post, db.Values{"title": post.Title}); err != nil {
		t.Fatal(err)
	}
}

var _ = unchanged
