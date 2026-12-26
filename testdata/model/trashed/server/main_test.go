package main

import (
	"context"
	"testing"
	"time"

	"go.laravel.com/model"

	"example.com/app/model/trashed/faked"
	"example.com/app/model/trashed/models"
)

// What a test sets doesn't count, and what it deletes has no report. Only a program has
// reports, so the test is of one.
func trash(ctx context.Context, t *testing.T, post *models.Post) {
	now := time.Now()
	post.DeletedAt = &now
	if err := model.Delete(ctx, post); err != nil {
		t.Fatal(err)
	}
}

var _ = trash

// What a package that only a test imports sets doesn't count either.
var _ = faked.Trashed
