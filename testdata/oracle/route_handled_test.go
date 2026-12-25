package oracle_test

import (
	"go/ast"
	"go/parser"
	"go/token"
	"log/slog"
	"maps"
	"net/http"
	"slices"
	"testing"

	"go.laravel.com"
	"go.laravel.com/config"
	"go.laravel.com/db"
	"go.laravel.com/db/sqlite"
	"go.laravel.com/laraveltest"
	"go.laravel.com/routing"
	"go.laravel.com/web"
	"go.laravel.com/webtest"

	"example.com/app/route/handled"
	"example.com/app/route/handled/mounts"
	"example.com/app/route/handled/sites"
	"example.com/app/route/handled/tenants"
)

// handledReported reports whether a case has a want: in its Routes, or in the function At.
func handledReported(t *testing.T, c handled.Case) bool {
	file, line := placeOf(c.Routes)
	if c.At != "" {
		file, line = placeOf(sitesOf[c.At])
	}
	fset := token.NewFileSet()
	f, err := parser.ParseFile(fset, file, nil, 0)
	if err != nil {
		t.Fatal(err)
	}
	reported := false
	ast.Inspect(f, func(n ast.Node) bool {
		switch n.(type) {
		case *ast.FuncDecl, *ast.FuncLit:
			from, to := fset.Position(n.Pos()).Line, fset.Position(n.End()).Line
			if from != line {
				return true
			}
			for ; from <= to; from++ {
				reported = len(wantsAt(t, file, from)) > 0 || reported
			}

			return false
		}

		return true
	})

	return reported
}

// sitesOf has the functions that a case names.
var sitesOf = map[string]any{"nested": handled.Nested, "grouped": handled.Grouped, "banner": mounts.Banner}

// ask sends a GET request to an application, whose tables each have the row 1.
func ask(t *testing.T, options laravel.Options, path string) *webtest.Response {
	t.Helper()
	options.Config = appConfig()
	options.Drivers = []db.Driver{sqlite.Driver}
	options.Logger = slog.New(slog.DiscardHandler)
	client := laraveltest.New(t, options)
	for _, table := range []string{"orders", "articles", "teams", "posts"} {
		for _, statement := range []string{"create table " + table + " (id integer primary key, slug text not null)", "insert into " + table + " values (1, 'first')"} {
			if _, err := db.Exec(client.Context(), statement); err != nil {
				t.Fatal(err)
			}
		}
	}

	return client.Get(path)
}

// TestAReportedHandlerGetsNoParameter sends a request to the route of each case. One with a
// want must be a 404 of the handler, though its row is there, or have an answer without the
// parameter, and one without must be a 200.
func TestAReportedHandlerGetsNoParameter(t *testing.T) {
	for _, c := range slices.Concat(handled.Cases, handled.Without, handled.Needing, mounts.Cases, tenants.Cases) {
		t.Run(c.Get, func(t *testing.T) {
			want := http.StatusOK
			if handledReported(t, c) && c.Body == "" {
				want = http.StatusNotFound
			}
			res := ask(t, laravel.Options{Routes: c.Routes()}, c.Get)
			if c.Body != "" && res.Body != c.Body {
				t.Errorf("the request gets %q, not %q", res.Body, c.Body)
			}
			if res.Status != want {
				t.Errorf("the request gets the status %d, and the reports say %d: %s", res.Status, want, res.Body)
			}
		})
	}
	for path, reported := range mounts.Requests {
		want := http.StatusOK
		if reported {
			want = http.StatusNotFound
		}
		if res := ask(t, laravel.Options{Packages: []laravel.Package{mounts.Shop{}}}, path); res.Status != want {
			t.Errorf("a request for %s gets the status %d, not %d: %s", path, res.Status, want, res.Body)
		}
	}
	// The route of this report is in a function that a case above gives too.
	if res := ask(t, laravel.Options{Routes: laravel.Routes{Web: sites.Posts}}, "/in/x/posts/1/edit"); res.Status != http.StatusNotFound {
		t.Errorf("blog.Edit answers with the status %d", res.Status)
	}
}

// TestAHandlerSeesOnlyItsRoute shows that a 404 of the cases is of the parameter, and not of the
// route: each parameter that a handler reads is empty, but for those of the route.
func TestAHandlerSeesOnlyItsRoute(t *testing.T) {
	seen := map[string]string{}
	options := laravel.Options{Routes: laravel.Routes{Web: func(route *routing.Router, _ *config.Config) {
		route.Prefix("/shop/{team}").Get("/orders/{order:slug}/{line?}", func(r *web.Request) *web.Response {
			for _, name := range []string{"team", "order", "line", "slug", "id"} {
				seen[name] = r.PathValue(name)
			}

			return web.Text("seen")
		})
	}}}
	if res := ask(t, options, "/shop/a/orders/b"); res.Status != http.StatusOK {
		t.Fatalf("the status is %d", res.Status)
	}
	want := map[string]string{"team": "a", "order": "b", "line": "", "slug": "", "id": ""}
	if !maps.Equal(seen, want) {
		t.Errorf("the handler reads %v, not %v", seen, want)
	}
}
