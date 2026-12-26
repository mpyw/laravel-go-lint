package oracle_test

import (
	"fmt"
	"log/slog"
	"testing"

	"go.laravel.com"
	"go.laravel.com/db"
	"go.laravel.com/db/sqlite"

	"example.com/app/appcontext/startup"
)

// startsWith registers what the function registers.
type startsWith func(app *laravel.Registrar)

func (p startsWith) Register(app *laravel.Registrar) error {
	p(app)

	return nil
}

// TestAViewFuncsThatReadsTheApplicationFailsTheStart starts an application with each
// case of package startup, which must panic with the words of its want, or start.
func TestAViewFuncsThatReadsTheApplicationFailsTheStart(t *testing.T) {
	check := func(name string, place any, after int, options laravel.Options) {
		file, line := placeOf(place)
		line += after
		t.Run(fmt.Sprintf("%s:%d", name, line), func(t *testing.T) {
			options.Config, options.Drivers, options.Logger = appConfig(), []db.Driver{sqlite.Driver}, slog.New(slog.DiscardHandler)
			got, want := panicOf(func() {
				app, err := laravel.New(options)
				if err != nil {
					t.Fatal(err)
				}
				_ = app.Close()
			}), wantsAt(t, file, line)
			switch {
			case len(want) == 0 && got != "":
				t.Errorf("no analyzer reports the call, but the start panics with %q", got)
			case len(want) > 0 && matching(want, got) == nil:
				t.Errorf("the start panics with %q, which isn't what the analyzer says, %v", got, want)
			}
		})
	}
	for _, o := range startup.Options {
		check("Options", o.ViewFuncs, 0, o)
	}
	for _, o := range startup.Silent {
		check("Silent", o.ViewFuncs, 0, o)
	}
	assigned := startup.Assigned()
	check("Assigned", assigned.ViewFuncs, 0, assigned)
	// The literal begins on the line after that of the function.
	check("Register", startup.Register, 1, laravel.Options{Packages: []laravel.Package{startsWith(startup.Register)}})
	for _, run := range startup.Seeds {
		file, line := placeOf(run)
		if got, want := panicOf(run), wantsAt(t, file, line); matching(want, got) == nil {
			t.Errorf("the call panics with %q, which isn't what the analyzer says, %v", got, want)
		}
	}
	file, line := placeOf(startup.Of)
	if got, want := panicOf(func() { startup.Of(t) }), wantsAt(t, file, line); matching(want, got) == nil {
		t.Errorf("the call panics with %q, which isn't what the analyzer says, %v", got, want)
	}
}
