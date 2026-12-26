package oracle_test

import (
	"fmt"
	"go/ast"
	"go/parser"
	"go/token"
	"log/slog"
	"net/url"
	"path/filepath"
	"testing"

	"go.laravel.com"
	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/db/sqlite"
	"go.laravel.com/mail"
	"go.laravel.com/model"
	"go.laravel.com/numeric"
	"go.laravel.com/pagination"
	"go.laravel.com/web"

	"example.com/app/route/builder"
)

// TestADroppedQueryHasNoEffect does what TestADroppedCopyHasNoEffect does with the
// methods of queries, pages, mailers, dates, and decimals: a query is what its SQL is.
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
	for i, c := range builder.Groups {
		t.Run("Groups", func(t *testing.T) {
			reportedAt(t, "Groups", i)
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
	drops(t, "Mailers", builder.Mailers, func() *mail.Mailer { return mail.To(mail.Address{Email: "jane@example.com"}) },
		func(_ *testing.T, m *mail.Mailer) string { return fmt.Sprintf("%+v", *m) })
	drops(t, "Dates", builder.Dates, func() date.Date { return date.Date{Year: 2026, Month: 12, Day: 25} }, func(_ *testing.T, d date.Date) string { return d.String() })
	drops(t, "Decimals", builder.Decimals, func() numeric.Decimal { return numeric.MustParse("1.25") }, func(_ *testing.T, n numeric.Decimal) string { return n.String() })
}

// TestADroppedAnswerSendsNothing shows that a handler that only makes a response, and a
// function that only makes an error, go on as without it.
func TestADroppedAnswerSendsNothing(t *testing.T) {
	secret := served(func(*web.Request) *web.Response { return web.Text("the secret") }, "/")
	for i, c := range builder.Answers {
		t.Run("Answers", func(t *testing.T) {
			reportedAt(t, "Answers", i)
			if dropped := served(c.Drop, "/"); dropped != secret {
				t.Errorf("the response is sent without a return: %s", dropped)
			}
			if kept := served(c.Keep, "/"); kept == secret {
				t.Errorf("the response isn't sent when the handler returns it")
			}
		})
	}
	for i, c := range builder.Verdicts {
		t.Run("Verdicts", func(t *testing.T) {
			reportedAt(t, "Verdicts", i)
			if err := c.Drop(); err != nil {
				t.Errorf("the error is returned without a return: %v", err)
			}
			if err := c.Keep(); err == nil {
				t.Errorf("the error isn't returned")
			}
		})
	}
	for i, fn := range builder.Without {
		reportedAt(t, "Without", i)
		fn()
	}
}

// reportedAt fails when the nth case of a group in queries.go has no want. It finds the
// case in the source: once the compiler has removed a call without an effect, the line of
// the function's entry is a later one.
func reportedAt(t *testing.T, group string, n int) {
	t.Helper()
	file, err := filepath.Abs("../route/builder/queries.go")
	if err != nil {
		t.Fatal(err)
	}
	fset := token.NewFileSet()
	f, err := parser.ParseFile(fset, file, nil, 0)
	if err != nil {
		t.Fatal(err)
	}
	cases := f.Scope.Lookup(group).Decl.(*ast.ValueSpec).Values[0].(*ast.CompositeLit).Elts
	line := 0
	ast.Inspect(cases[n], func(node ast.Node) bool {
		if lit, ok := node.(*ast.FuncLit); ok && line == 0 {
			line = fset.Position(lit.Pos()).Line
		}

		return line == 0
	})
	if len(wantsAt(t, file, line)) == 0 {
		t.Errorf("%s:%d: no analyzer reports the case", file, line)
	}
}
