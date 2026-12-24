package migrations // want "The migration in `database/migrations/2026_11_11_080000_create_tags_table.go` isn't in `All`, so `migrate` doesn't run it\\.$"

import "context"

// It uses the rest of its file, and only its test calls it.
func createTagsTable(ctx context.Context) error { return fillTagsTable(ctx) }

func fillTagsTable(context.Context) error {
	_ = tags

	return nil
}

type tag struct{ name string }

var tags = []tag{{name: "go"}}
