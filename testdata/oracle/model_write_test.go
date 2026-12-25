package oracle_test

import (
	"context"
	"fmt"
	"log/slog"
	"net/http/httptest"
	"reflect"
	"slices"
	"strings"
	"testing"

	"go.laravel.com"
	"go.laravel.com/db"
	"go.laravel.com/db/sqlite"
	"go.laravel.com/model"
	"go.laravel.com/web"

	"example.com/app/model/held"
	"example.com/app/model/requested"
	"example.com/app/model/trashed/handlers"
	"example.com/app/model/trashed/lost"
	"example.com/app/model/trashed/models"
)

// The writes of modelwrite aren't an area of the oracle: the framework says nothing of
// them, so the reports are in words of ours, and these tests read what is in the
// database after each case.

// writeContext returns the context of an application whose database has each table of
// the cases, with the row 1.
func writeContext(t *testing.T) context.Context {
	t.Helper()
	app, err := laravel.New(laravel.Options{Config: appConfig(), Drivers: []db.Driver{sqlite.Driver}, Logger: slog.New(slog.DiscardHandler)})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = app.Close() })
	ctx := app.Context(t.Context())
	statements := []string{
		"create table posts (id integer primary key, title text not null, slug text not null default 'old', editor text not null default 'old', thread_id integer not null default 0, body text, votes integer not null default 0, status text not null default 'old', published_at datetime, deleted_at datetime)",
		"insert into posts (id, title, body) values (1, 'old', 'old')",
		"create table threads (id integer primary key)",
		"insert into threads (id) values (1)",
	}
	for _, table := range []string{"comments", "replies"} {
		statements = append(statements, "create table "+table+" (id integer primary key, deleted_at datetime)", "insert into "+table+" (id) values (1)")
	}
	for _, statement := range statements {
		if _, err := db.Exec(ctx, statement); err != nil {
			t.Fatal(err)
		}
	}

	return ctx
}

// rowsOf counts the rows of a table with an ID.
func rowsOf(t *testing.T, ctx context.Context, table string, id int64) int {
	t.Helper()
	count, err := db.Table(table).WhereEq("id", id).Count(ctx)
	if err != nil {
		t.Fatal(err)
	}

	return count
}

// TestUpdateLeavesAValueThatTheModelHolds runs each case of package held. After one with
// a want, the model must hold what its row doesn't, though the case returned no error.
// After one of Written, the two must be the same. Those of Unsure have no report, and
// lose a value too.
func TestUpdateLeavesAValueThatTheModelHolds(t *testing.T) {
	for group, cases := range map[string][]held.Case{"Same": held.Same, "Before": held.Before, "Written": held.Written, "Unsure": held.Unsure} {
		for _, c := range cases {
			file, line := startOf(c)
			t.Run(fmt.Sprintf("%s:%d", group, line), func(t *testing.T) {
				if reported := len(wantsAt(t, file, line)) > 0; reported != (group == "Same" || group == "Before") {
					t.Fatalf("a case of %s has a want: %t", group, reported)
				}
				ctx := writeContext(t)
				post, err := model.Find[held.Post](ctx, 1)
				if err != nil {
					t.Fatal(err)
				}
				if err := c(ctx, &post); err != nil {
					t.Fatal(err)
				}
				row, err := model.Find[held.Post](ctx, 1)
				if err != nil {
					t.Fatal(err)
				}
				post.Model, row.Model = model.Model{}, model.Model{}
				if lost := !reflect.DeepEqual(post, row); lost != (group != "Written") {
					t.Errorf("the model is %+v, and its row %+v", post, row)
				}
			})
		}
	}
}

// TestAHookWritesAValueThatTheModelHolds shows why a model with a hook has no report.
func TestAHookWritesAValueThatTheModelHolds(t *testing.T) {
	ctx := writeContext(t)
	post, err := model.Find[held.Hooked](ctx, 1)
	if err != nil {
		t.Fatal(err)
	}
	if err := held.Hooks(ctx, &post); err != nil {
		t.Fatal(err)
	}
	if row, err := model.Find[held.Hooked](ctx, 1); err != nil || row.Title != "hooked" {
		t.Errorf("the title of the row is %q, with the error %v", row.Title, err)
	}
}

// TestARequestChoosesTheIDOfItsModel sends {"id": 7, "ID": 7, "title": "sent"} to each case of
// package requested. The case with a want must store, change, or delete the row 7, and one of
// Safe must not.
func TestARequestChoosesTheIDOfItsModel(t *testing.T) {
	for group, cases := range map[string][]requested.Case{"Created": requested.Created, "Loaded": slices.Concat(requested.Loaded, requested.Reloaded), "Safe": requested.Safe} {
		for _, c := range cases {
			file, line := startOf(c)
			t.Run(fmt.Sprintf("%s:%d", group, line), func(t *testing.T) {
				if reported := len(wantsAt(t, file, line)) > 0; reported != (group != "Safe") {
					t.Fatalf("a case of %s has a want: %t", group, reported)
				}
				ctx := writeContext(t)
				if group == "Loaded" {
					if _, err := db.Exec(ctx, "insert into posts (id, title) values (7, 'another')"); err != nil {
						t.Fatal(err)
					}
				}
				request := httptest.NewRequest("POST", "/", strings.NewReader(`{"id": 7, "ID": 7, "title": "sent"}`))
				request.Header.Set("Content-Type", "application/json")
				if err := c(web.NewRequest(request).WithContext(ctx)); err != nil {
					// The rule of a note refuses the ID.
					if group == "Safe" && rowsOf(t, ctx, "posts", 7) == 0 {
						return
					}
					t.Fatal(err)
				}
				titles, err := db.Table("posts").WhereEq("id", 7).Pluck[string](ctx, "title")
				if err != nil {
					t.Fatal(err)
				}
				chosen := len(titles) == 1
				if group == "Loaded" {
					chosen = len(titles) == 0 || titles[0] != "another"
					if row, err := model.Find[requested.Post](ctx, 1); err != nil || row.Title != "old" {
						t.Errorf("the row that was loaded is %+v, with the error %v", row, err)
					}
				}
				if chosen != (group != "Safe") {
					t.Errorf("the row 7 has the titles %q", titles)
				}
			})
		}
	}
}

// TestDeleteRemovesARowThatHasDeletedAt runs the functions that package lost has reports
// on. Each must remove the row of a model with a deleted_at column, and not set it.
func TestDeleteRemovesARowThatHasDeletedAt(t *testing.T) {
	for _, site := range []any{lost.Options, lost.Remove} {
		if file, line := startOf(site); len(wantsAt(t, file, line)) == 0 {
			t.Errorf("%s:%d has no want", file, line)
		}
	}
	for name, c := range map[string]struct {
		table  string
		remove func(ctx context.Context) error
	}{
		"Destroy":    {"posts", func(ctx context.Context) error { return handlers.Destroy(ctx, &models.Post{ID: 1}) }},
		"APIDestroy": {"posts", func(ctx context.Context) error { return handlers.APIDestroy(ctx, &models.Post{ID: 1}) }},
		"Remove":     {"posts", func(ctx context.Context) error { return lost.Remove(ctx, &models.Post{ID: 1}) }},
		"Clear": {"comments", func(ctx context.Context) error {
			_, err := handlers.Clear(ctx, []int64{1})

			return err
		}},
		"Remover": {"replies", func(ctx context.Context) error { return handlers.Remover(ctx, &models.Reply{ID: 1}) }},
		"Empty": {"replies", func(ctx context.Context) error {
			_, err := handlers.Empty(ctx)

			return err
		}},
	} {
		t.Run(name, func(t *testing.T) {
			ctx := writeContext(t)
			if err := c.remove(ctx); err != nil {
				t.Fatal(err)
			}
			if rows := rowsOf(t, ctx, c.table, 1); rows != 0 {
				t.Errorf("%s still has the row", c.table)
			}
		})
	}
}
