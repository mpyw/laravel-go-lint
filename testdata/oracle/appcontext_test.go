package oracle_test

import (
	"context"
	"fmt"
	"log/slog"
	"net/http/httptest"
	"testing"

	"go.laravel.com"
	"go.laravel.com/db"
	"go.laravel.com/db/sqlite"
	"go.laravel.com/laraveltest"
	"go.laravel.com/web"

	"example.com/app/appcontext/bare"
	"example.com/app/appcontext/started"
	"example.com/app/appcontext/unbound"
)

// TestAContextWithoutTheApplicationPanics runs each case of packages bare and
// unbound. One with a want must panic with its words, and one without must not
// panic. The test has a client of laraveltest, so its cases with t.Context()
// also show that the client leaves the test's context as it is.
//
// The cases aren't an area of the oracle, since some need the test itself. The
// functions called Unsure aren't here: the analyzer is silent on them, and the
// framework panics on most.
func TestAContextWithoutTheApplicationPanics(t *testing.T) {
	options := func() laravel.Options {
		return laravel.Options{Config: appConfig(), Drivers: []db.Driver{sqlite.Driver}, Logger: slog.New(slog.DiscardHandler)}
	}
	app, err := laravel.New(options())
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = app.Close() })
	conn, err := db.Open(db.Config{URL: "sqlite::memory:"}, sqlite.Driver)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = conn.Close() })
	bare.App, bare.Conn, bare.Client = app, conn, laraveltest.New(t, options())
	// NewRequest gives the request a context of its own.
	bare.Request = web.NewRequest(httptest.NewRequest("GET", "/", nil)).WithContext(app.Context(context.Background()))
	unbound.App, unbound.Conn, unbound.Request = app, conn, bare.Request

	check := func(name string, place any, run func()) {
		file, line := placeOf(place)
		t.Run(fmt.Sprintf("%s:%d", name, line), func(t *testing.T) {
			got, want := panicOf(run), wantsAt(t, file, line)
			switch {
			case len(want) == 0 && got != "":
				t.Errorf("no analyzer reports the call, but it panics with %q", got)
			case len(want) > 0 && matching(want, got) == nil:
				t.Errorf("the call panics with %q, which isn't what the analyzer says, %v", got, want)
			}
		})
	}
	for name, cases := range map[string][]func(){
		"Roots": bare.Roots, "Names": bare.Names, "Fine": bare.Fine,
		"Queries": unbound.Queries, "Receivers": unbound.Receivers, "Bound": unbound.Fine,
	} {
		for _, run := range cases {
			check(name, run, run)
		}
	}
	for _, run := range []func(*testing.T){bare.Test, bare.Attempt, bare.Kept, bare.Works} {
		check("Test", run, func() { run(t) })
	}
	check("Main", started.Main, started.Main)
	check("Helper", bare.Helper, func() { bare.Helper(bare.Served{TB: t}) })
	check("Embedded", bare.Embedded, func() { bare.Embedded(bare.Suite{T: t}) })
	check("Benchmark", bare.Benchmark, func() {
		// The benchmark runs in a goroutine of its own.
		var got string
		testing.Benchmark(func(b *testing.B) { got = panicOf(func() { bare.Benchmark(b) }) })
		if got != "" {
			panic(got)
		}
	})
}
