package oracle_test

import (
	"fmt"
	"log/slog"
	"net/url"
	"reflect"
	"runtime"
	"testing"

	"go.laravel.com"
	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/db/sqlite"
	"go.laravel.com/model"
	"go.laravel.com/numeric"
	"go.laravel.com/pagination"
	"go.laravel.com/web"

	"example.com/app/route/builder"
)

// TestADroppedQueryHasNoEffect does what TestADroppedCopyHasNoEffect does with the
// methods of queries, pages, dates, and decimals: a query is what its SQL is.
func TestADroppedQueryHasNoEffect(t *testing.T) {
	app, err := laravel.New(laravel.Options{Config: appConfig(), Drivers: []db.Driver{sqlite.Driver}, Logger: slog.New(slog.DiscardHandler)})
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = app.Close() }()
	ctx := app.Context(t.Context())

	posts := func() *db.Query { return db.Table("posts").Where("team_id", "=", 1) }
	sqlOf := func(t *testing.T, q *db.Query) string {
		sql, args, err := q.ToSQL(ctx)
		if err != nil {
			t.Fatal(err)
		}

		return fmt.Sprint(sql, args)
	}
	drops(t, "Queries", builder.Queries, posts, sqlOf)
	drops(t, "Models", builder.Models, func() *model.Builder[builder.Post] {
		return model.Query[builder.Post]().Where("team_id", "=", 1)
	}, func(t *testing.T, q *model.Builder[builder.Post]) string {
		sql, args, err := q.ToSQL(ctx)
		if err != nil {
			t.Fatal(err)
		}

		return fmt.Sprint(sql, args)
	})
	for _, c := range builder.Groups {
		t.Run("Groups", func(t *testing.T) {
			reportedAt(t, c.Drop)
			if dropped, without := sqlOf(t, posts().WhereGroup(c.Drop)), sqlOf(t, posts()); dropped != without {
				t.Errorf("the group has an effect: the query is\n%s\nand without it\n%s", dropped, without)
			}
			if kept, without := sqlOf(t, posts().WhereGroup(c.Keep)), sqlOf(t, posts()); kept == without {
				t.Errorf("the group that returns its query has no effect: the query is\n%s", kept)
			}
		})
	}

	drops(t, "Pages", builder.Pages, func() *pagination.Paginator[builder.Post] {
		return pagination.New(make([]builder.Post, 5), 20, pagination.Page{Number: 1, Size: 5, URL: &url.URL{Path: "/posts"}})
	}, func(_ *testing.T, p *pagination.Paginator[builder.Post]) string { return p.NextPageURL() })
	drops(t, "Dates", builder.Dates, func() date.Date { return date.Date{Year: 2026, Month: 12, Day: 25} }, func(_ *testing.T, d date.Date) string { return d.String() })
	drops(t, "Decimals", builder.Decimals, func() numeric.Decimal { return numeric.MustParse("1.25") }, func(_ *testing.T, n numeric.Decimal) string { return n.String() })
}

// TestADroppedAnswerSendsNothing shows that a handler that only makes a response, and a
// function that only makes an error, go on as without it.
func TestADroppedAnswerSendsNothing(t *testing.T) {
	secret := served(func(*web.Request) *web.Response { return web.Text("the secret") }, "/")
	for _, c := range builder.Answers {
		t.Run("Answers", func(t *testing.T) {
			reportedAt(t, c.Drop)
			if dropped := served(c.Drop, "/"); dropped != secret {
				t.Errorf("the response is sent without a return: %s", dropped)
			}
			if kept := served(c.Keep, "/"); kept == secret {
				t.Errorf("the response isn't sent when the handler returns it")
			}
		})
	}
	for _, c := range builder.Verdicts {
		t.Run("Verdicts", func(t *testing.T) {
			reportedAt(t, c.Drop)
			if err := c.Drop(); err != nil {
				t.Errorf("the error is returned without a return: %v", err)
			}
			if err := c.Keep(); err == nil {
				t.Errorf("the error isn't returned")
			}
		})
	}
}

// reportedAt fails when the function literal of a case has no want.
func reportedAt(t *testing.T, fn any) {
	t.Helper()
	f := runtime.FuncForPC(reflect.ValueOf(fn).Pointer())
	file, line := f.FileLine(f.Entry())
	if len(wantsAt(t, file, line)) == 0 {
		t.Errorf("%s:%d: no analyzer reports the case", file, line)
	}
}
