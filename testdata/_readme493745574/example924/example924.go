package example924

import (
	"context"
	"strings"

	"go.laravel.com/db"
)

func slug(s string) string { return strings.ToLower(s) }

var (
	_ context.Context
	_ db.Values
)

type Article struct {
	ID    int64
	Title string
	Slug  string
}

func (a *Article) Updating(
	ctx context.Context,
	values db.Values,
) error {
	if title, ok := values["title"].(string); ok {
		values["slug"] = slug(title)
	}
	return nil
}
