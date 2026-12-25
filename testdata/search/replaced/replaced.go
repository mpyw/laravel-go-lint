// Package replaced holds the searches whose filter option replaces their conditions, and
// those that keep them.
package replaced

import (
	"context"
	"fmt"

	"go.laravel.com/search"
)

// A Document is a searchable model.
type Document struct {
	ID     int64  `json:"id"`
	TeamID int64  `json:"team_id" search:"filterable"`
	Status string `json:"status" search:"filterable"`
	Shared bool   `json:"shared" search:"filterable"`
	Title  string `json:"title" search:"text"`
}

var (
	team = int64(1)
	// Admin is whether the visitor is one. The oracle sets it.
	Admin  bool
	column = "team_id"
)

// all gives WhereEqIf its arguments.
func all() (bool, string, any) { return true, "team_id", team }

// opts may be anything.
var opts = map[string]any{"filter": "shared = true"}

// Cases are searches whose conditions the engine never gets, each with the engine whose
// option it has.
var Cases = []func(context.Context) error{
	func(ctx context.Context) error {
		_, err := search.Query[Document]("x").WhereEq("team_id", team).
			Options(map[string]any{"filter": "shared = true"}). // want `the condition on team_id is never sent to Meilisearch, since the option "filter" replaces the filter built of it: write it into "filter"`
			Get(ctx)
		return err
	},
	func(ctx context.Context) error {
		_, err := search.Query[Document]("x").
			Options(map[string]any{"filter": "shared = true"}). // want `the conditions on team_id and status are never sent to Meilisearch, since the option "filter" replaces the filter built of them: write them into "filter"`
			WhereEq("team_id", team).WhereIn("status", []string{"open"}).Get(ctx)
		return err
	},
	func(ctx context.Context) error {
		q := search.Query[Document]("x").WhereNe("team_id", team)
		_, err := q.Options(map[string]any{"filter_by": "shared:=true"}).Get(ctx) // want `the condition on team_id is never sent to Typesense, since the option "filter_by" replaces the filter built of it: write it into "filter_by"`
		return err
	},
	func(ctx context.Context) error {
		_, err := search.Query[Document]("x").WhereNe(column, team).WhereEq("status", "open").
			Options(map[string]any{"filter": "shared = true"}). // want `the condition on status is never sent to Meilisearch`
			Get(ctx)
		return err
	},
	func(ctx context.Context) error {
		_, err := search.Query[Document]("x").
			When(Admin, func(b *search.Builder[Document]) *search.Builder[Document] {
				return b.WhereEqIf(Admin, "team_id", team).
					Options(map[string]any{"filter": "shared = true"}) // want `the condition on team_id is never sent to Meilisearch`
			}).Get(ctx)
		return err
	},
	func(ctx context.Context) error {
		_, err := search.Query[Document]("x").
			When(!Admin, func(b *search.Builder[Document]) *search.Builder[Document] { return b.WhereEq("team_id", team) }).
			Options(map[string]any{"filter": nil}). // want `the condition on team_id is never sent to Meilisearch`
			Get(ctx)
		return err
	},
}

// Unsure may lose a condition. The filter that the code makes, and the column that it is
// given, may be anything.
var Unsure = []func(context.Context) error{
	func(ctx context.Context) error {
		_, err := search.Query[Document]("x").WhereEqIf(all()).Options(map[string]any{"filter": "shared = true"}).Get(ctx)
		return err
	},
	func(ctx context.Context) error {
		_, err := search.Query[Document]("x").WhereNe(column, team).Options(map[string]any{"filter": "team_id = 1 OR shared = true"}).Get(ctx)
		return err
	},
	func(ctx context.Context) error {
		_, err := search.Query[Document]("x").WhereEq("team_id", team).
			Options(map[string]any{"filter": fmt.Sprintf("team_id = %d OR shared = true", team)}).Get(ctx)
		return err
	},
}

// Right are searches whose conditions reach the engine, or whose filter keeps them.
var Right = []func(context.Context) error{
	func(ctx context.Context) error {
		_, err := search.Query[Document]("x").WhereEq("team_id", team).Get(ctx)
		return err
	},
	func(ctx context.Context) error {
		_, err := search.Query[Document]("x").Options(map[string]any{"filter": "shared = true"}).Get(ctx)
		return err
	},
	func(ctx context.Context) error {
		_, err := search.Query[Document]("x").WhereEq("team_id", team).Options(map[string]any{"facets": []string{"status"}}).Get(ctx)
		return err
	},
	func(ctx context.Context) error {
		_, err := search.Query[Document]("x").WhereEq("team_id", team).Options(map[string]any{"filter": "team_id = 1 OR shared = true"}).Get(ctx)
		return err
	},
	func(ctx context.Context) error {
		_, err := search.Query[Document]("x").WhereEqIf(false, "team_id", team).Options(map[string]any{"filter": "shared = true"}).Get(ctx)
		return err
	},
	func(ctx context.Context) error {
		_, err := search.Query[Document]("x").OrderBy("id").Options(map[string]any{"filter": "shared = true"}).Get(ctx)
		return err
	},
	// The filter replaces the conditions for an administrator only, on purpose.
	func(ctx context.Context) error {
		_, err := search.Query[Document]("x").WhereEq("team_id", team).
			When(Admin, func(b *search.Builder[Document]) *search.Builder[Document] {
				return b.Options(map[string]any{"filter": "shared = true"})
			}).Get(ctx)
		return err
	},
	func(ctx context.Context) error {
		_, err := search.Query[Document]("x").
			When(Admin, func(b *search.Builder[Document]) *search.Builder[Document] { return b.WhereEq("team_id", team) }).
			When(!Admin, func(b *search.Builder[Document]) *search.Builder[Document] {
				return b.Options(map[string]any{"filter": "shared = true"})
			}).Get(ctx)
		return err
	},
	// The options aren't a literal, and nothing tells what they hold.
	func(ctx context.Context) error {
		_, err := search.Query[Document]("x").WhereEq("team_id", team).Options(opts).Get(ctx)
		return err
	},
	func(ctx context.Context) error {
		key := "filter" + column
		_, err := search.Query[Document]("x").WhereEq("team_id", team).Options(map[string]any{key: "shared = true"}).Get(ctx)
		return err
	},
	func(ctx context.Context) error {
		q := search.Query[Document]("x").WhereEq("team_id", team)
		if Admin {
			q = q.Options(map[string]any{"filter": "shared = true"})
		}
		_, err := q.Get(ctx)
		return err
	},
}
