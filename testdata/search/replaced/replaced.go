// Package replaced holds the searches whose filter option replaces their conditions, and
// those that keep them.
package replaced

import (
	"context"
	"errors"
	"fmt"
	"strings"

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
			Options(map[string]any{"filter": "shared = true"}). // want `the condition on team_id is never sent to Meilisearch, since the option "filter" replaces the filter built of it: remove the option, and call a Where method for each condition in it$`
			Get(ctx)
		return err
	},
	func(ctx context.Context) error {
		_, err := search.Query[Document]("x").
			Options(map[string]any{"filter": "shared = true"}). // want `the conditions on team_id and status are never sent to Meilisearch, since the option "filter" replaces the filter built of them: remove the option, and call a Where method for each condition in it$`
			WhereEq("team_id", team).WhereIn("status", []string{"open"}).Get(ctx)
		return err
	},
	func(ctx context.Context) error {
		q := search.Query[Document]("x").WhereNe("team_id", team)
		_, err := q.Options(map[string]any{"filter_by": "shared:=true"}).Get(ctx) // want `the condition on team_id is never sent to Typesense, since the option "filter_by" replaces the filter built of it: remove the option, and call a Where method for each condition in it$`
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
			Options(map[string]any{"filter": nil}). // want `the condition on team_id is never sent to Meilisearch, since the option "filter" replaces the filter built of it: remove the option$`
			Get(ctx)
		return err
	},
	func(ctx context.Context) error {
		_, err := search.Query[Document]("x").
			WhereEq("team_id", team).
			Options(map[string]any{"filter": ""}). // want `the condition on team_id is never sent to Meilisearch, since the option "filter" replaces the filter built of it: remove the option$`
			Get(ctx)

		return err
	},
	// No Where method says what these filters do.
	func(ctx context.Context) error {
		_, err := search.Query[Document]("x").WhereEq("team_id", team).
			Options(map[string]any{"filter": "shared = true OR title = \"a\""}). // want `the condition on team_id is never sent to Meilisearch, since the option "filter" replaces the filter built of it: put the rest of the option in parentheses, and join each condition to it with AND, its value escaped$`
			Get(ctx)
		return err
	},
	func(ctx context.Context) error {
		_, err := search.Query[Document]("x").WhereEq("team_id", team).
			Options(map[string]any{"filter_by": "shared:=true || title:=a"}). // want `the condition on team_id is never sent to Typesense, since the option "filter_by" replaces the filter built of it: put the rest of the option in parentheses, and join each condition to it with &&, its value escaped$`
			Get(ctx)
		return err
	},
	// The later option is given to an administrator only, or is another.
	func(ctx context.Context) error {
		_, err := search.Query[Document]("x").WhereEq("team_id", team).
			Options(map[string]any{"filter": "shared = true"}). // want `the condition on team_id is never sent to Meilisearch`
			Options(map[string]any{"facets": []string{"title"}}).
			When(Admin, func(b *search.Builder[Document]) *search.Builder[Document] {
				return b.Options(map[string]any{"filter": "team_id = 1"})
			}).Get(ctx)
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

// ByStatus keeps the condition on the team beside a text of a request, which the Where method
// escapes.
func ByStatus(ctx context.Context, status string) error {
	_, err := search.Query[Document]("x").WhereEq("team_id", team).WhereEq("status", status).Get(ctx)
	return err
}

var escaper = strings.NewReplacer(`\`, `\\`, `"`, `\"`)

// MeilisearchOr is the filter of the docs for what no Where method says.
func MeilisearchOr(ctx context.Context, status string) error {
	filter := fmt.Sprintf(`team_id = %d AND (shared = true OR status = "%s")`, team, escaper.Replace(status))
	_, err := search.Query[Document]("x").Options(map[string]any{"filter": filter}).Get(ctx)
	return err
}

// ErrStatus is of a text that Typesense can't escape.
var ErrStatus = errors.New("a backtick in the status")

// TypesenseOr is the same for Typesense.
func TypesenseOr(ctx context.Context, status string) error {
	if strings.Contains(status, "`") {
		return ErrStatus
	}
	filter := fmt.Sprintf("team_id:=%d && (shared:=true || status:=`%s`)", team, status)
	_, err := search.Query[Document]("x").Options(map[string]any{"filter_by": filter}).Get(ctx)
	return err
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
	// The later option replaces the earlier one, or may.
	func(ctx context.Context) error {
		_, err := search.Query[Document]("x").WhereEq("team_id", team).
			Options(map[string]any{"filter": "shared = true"}).
			Options(map[string]any{"filter": "team_id = 1 AND shared = true"}).Get(ctx)
		return err
	},
	func(ctx context.Context) error {
		_, err := search.Query[Document]("x").WhereEq("team_id", team).
			Options(map[string]any{"filter": "shared = true"}).Options(opts).Get(ctx)
		return err
	},
	func(ctx context.Context) error {
		key := "filter" + column
		_, err := search.Query[Document]("x").WhereEq("team_id", team).
			Options(map[string]any{"filter": "shared = true"}).Options(map[string]any{key: "team_id = 1"}).Get(ctx)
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
