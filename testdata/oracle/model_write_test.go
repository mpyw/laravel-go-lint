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
	"time"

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
		"create table posts (id integer primary key, title text not null, slug text not null default 'old', editor text not null default 'old', thread_id integer not null default 0, body text, votes integer not null default 0, pinned boolean not null default false, status text not null default 'old', published_at datetime, edited_at datetime not null default '2026-01-01 00:00:00', note text, code text not null default 'aa', tags text not null default '[]', updated_at datetime, deleted_at datetime)",
		"insert into posts (id, title, body, published_at, updated_at) values (1, 'old', 'old', '2026-01-01 00:00:00', '2026-01-01 00:00:00')",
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

// TestASharedSliceIsWritten shows why a pointer to a value with a slice in it has no report.
func TestASharedSliceIsWritten(t *testing.T) {
	ctx := writeContext(t)
	if _, err := db.Exec(ctx, "create table labeleds (id integer primary key, tags text)"); err != nil {
		t.Fatal(err)
	}
	post := held.Labeled{}
	if err := model.Create(ctx, &post); err != nil {
		t.Fatal(err)
	}
	if err := held.Labels(ctx, &post, db.JSON[[]string]{V: []string{"new"}}); err != nil {
		t.Fatal(err)
	}
	if row, err := model.Find[held.Labeled](ctx, post.ID); err != nil || row.Tags == nil || !slices.Equal(row.Tags.V, []string{"new"}) {
		t.Errorf("the row is %+v, %v", row, err)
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

// TestAnUpdatedAtIsWrittenWithAnotherValue shows why an updated_at has a report only when it
// is the call's only value.
func TestAnUpdatedAtIsWrittenWithAnotherValue(t *testing.T) {
	at := time.Date(2025, 1, 2, 3, 4, 5, 0, time.UTC)
	for i, update := range []func(context.Context, *held.Stamped, time.Time) error{held.Date, held.Dates} {
		file, line := placeOf(update)
		reported := len(wantsAt(t, file, line)) > 0
		if reported != (i == 0) {
			t.Errorf("%s:%d has a want: %t", file, line, reported)
		}
		ctx := writeContext(t)
		post, err := model.Find[held.Stamped](ctx, 1)
		if err != nil {
			t.Fatal(err)
		}
		if err := update(ctx, &post, at); err != nil {
			t.Fatal(err)
		}
		if row, err := model.Find[held.Stamped](ctx, 1); err != nil || row.UpdatedAt.Equal(at) == reported {
			t.Errorf("the updated_at of the row is %s, with the error %v", row.UpdatedAt, err)
		}
	}
}

// TestARequestChoosesTheIDOfItsModel sends {"id": 7, "ID": 7, "title": "sent"} to each case of
// package requested. The case with a want must store, change, or delete the row 7, and one of
// Safe must not.
func TestARequestChoosesTheIDOfItsModel(t *testing.T) {
	for group, cases := range map[string][]requested.Case{"Created": requested.Created, "Loaded": slices.Concat(requested.Loaded, requested.Reloaded, requested.Guarded), "Safe": requested.Safe} {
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
				if err := c(sent(ctx, `{"id": 7, "ID": 7, "title": "sent"}`)); err != nil {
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

// sent gives a request with a body of JSON.
func sent(ctx context.Context, body string) *web.Request {
	request := httptest.NewRequest("POST", "/", strings.NewReader(body))
	request.Header.Set("Content-Type", "application/json")

	return web.NewRequest(request).WithContext(ctx)
}

// TestARequestThatLeavesAFieldOut shows why JSONInto has a fix of its own: it keeps what the
// model holds, so the struct in its place has to hold it too. ValidateInto empties the
// field, the ID included, so Save finds no row for a request without one.
func TestARequestThatLeavesAFieldOut(t *testing.T) {
	for _, c := range requested.Partial {
		ctx := writeContext(t)
		if err := c(sent(ctx, `{"id": 7}`)); err != nil {
			t.Fatal(err)
		}
		if row, err := model.Find[requested.Post](ctx, 1); err != nil || row.Title != "old" {
			t.Errorf("the row is %+v, with the error %v", row, err)
		}
	}
	ctx := writeContext(t)
	post, err := model.Find[requested.Post](ctx, 1)
	if err != nil {
		t.Fatal(err)
	}
	if err := sent(ctx, `{"title": "sent"}`).ValidateInto(&post); err != nil || post.ID != 0 {
		t.Errorf("the post is %+v, with the error %v", post, err)
	}
	if err := model.Save(ctx, &post); err == nil {
		t.Error("a post without an ID is saved")
	}
}

// TestDeleteRemovesARowThatHasDeletedAt runs the functions that the command server has
// reports on. Each must remove the row of a model with a deleted_at column, and not set it.
func TestDeleteRemovesARowThatHasDeletedAt(t *testing.T) {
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
