package oracle_test

import (
	"context"
	"fmt"
	"io"
	"log/slog"
	"regexp"
	"strings"
	"testing"

	"go.laravel.com"
	"go.laravel.com/console"
	"go.laravel.com/db"
	"go.laravel.com/db/sqlite"

	"example.com/app/app/prompted"
	"example.com/app/app/registered"
)

// promptWords matches the errors that consoleprompt reports.
var promptWords = regexp.MustCompile(`^the default .* of the prompt .* is a |^the prompt .* validates its answers as |^the search prompt .* doesn't accept a default$`)

// promptArea is the cases of the prompts of a command. Nobody answers them, so one
// that asks gives its default, or fails since it has none, in other words.
// prompted.Unsure isn't here: the analyzer is silent on it.
var promptArea = func() area {
	var failed error
	a := area{
		groups:  map[string][]func(){},
		origins: map[string][]any{},
		use:     func(context.Context) {},
		outcome: func(run func()) (string, bool) {
			if run(); failed == nil {
				return "", false
			}
			got := strings.TrimPrefix(failed.Error(), "console: ")

			return got, promptWords.MatchString(got)
		},
	}
	for _, ask := range prompted.Prompts {
		a.groups["app/prompted.Prompts"] = append(a.groups["app/prompted.Prompts"], func() {
			failed = ask(context.Background(), console.New(nil, io.Discard, io.Discard))
		})
		a.origins["app/prompted.Prompts"] = append(a.origins["app/prompted.Prompts"], ask)
	}

	return a
}()

// The services aren't an area of the oracle: servicetype reports in words of ours,
// since the framework doesn't say that the application holds services of nearly
// that type.
//
// Package unsure isn't here, nor are those in loose: the analyzer is silent on them.

// heldType matches the types in a want of package registered: the one that is
// asked for, the one that the application holds, the one that the function should
// return, and the one that it returns.
var heldType = regexp.MustCompile(`^laravel\.ServicesOf\[(.+)\] panics, since .+ returns a pointer and laravel\.BuildServices adds another, which makes a (.+): declare .+ to return (.+), not (.+)\$$`)

// TestServicesOfAnotherTypeAreNotFound builds an application with each case of
// package registered. When the case has a want, asking for the services must panic
// with the type that the want says is asked for, and the application must hold
// one of the type that it says it does. A pointer to what the function should
// return must be of the type asked for. Without a want, it must not panic.
func TestServicesOfAnotherTypeAreNotFound(t *testing.T) {
	check := func(name string, place any, options func() laravel.Options, held func() any) {
		file, line := placeOf(place)
		t.Run(fmt.Sprintf("%s:%d", name, line), func(t *testing.T) {
			o := options()
			o.Config, o.Drivers, o.Logger = appConfig(), []db.Driver{sqlite.Driver}, slog.New(slog.DiscardHandler)
			app, err := laravel.New(o)
			if err != nil {
				t.Fatal(err)
			}
			defer func() { _ = app.Close() }()
			ctx := app.Context(context.Background())
			got := panicOf(func() { registered.Ask(ctx) })
			wants := wantsAt(t, file, line)
			if len(wants) == 0 {
				if got != "" {
					t.Errorf("no analyzer reports the services, but asking for them panics with %q", got)
				}
				return
			}
			types := heldType.FindStringSubmatch(regexp.MustCompile(`\\(.)`).ReplaceAllString(wants[0].String(), "$1"))
			if types == nil {
				t.Fatalf("the want %q names no types", wants[0])
			}
			if words := "laravel: the application has no services of type " + types[1] + ": "; !strings.HasPrefix(got, words) {
				t.Errorf("asking for the services panics with %q, not with %q", got, words)
			}
			if got := fmt.Sprintf("%T", held()); got != types[2] {
				t.Errorf("the application holds a %s, not a %s", got, types[2])
			}
			if "*"+types[3] != types[1] || types[4] != types[1] {
				t.Errorf("a function that returns a %s, not a %s, doesn't give the application a %s", types[3], types[4], types[1])
			}
		})
	}
	for _, built := range registered.Built {
		check("Built", built, func() laravel.Options { return laravel.Options{Services: built()} }, func() any { return built()(nil, nil) })
	}
	for _, register := range registered.Registered {
		check("Registered", register, func() laravel.Options {
			return laravel.Options{Register: func(app *laravel.Registrar) error {
				register(app)

				return nil
			}}
		}, nil)
	}
}
