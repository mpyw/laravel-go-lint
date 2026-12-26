package oracle_test

import (
	"context"
	"io"
	"log/slog"
	"regexp"
	"strings"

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

// servicesArea is the cases of package registered. Each builds an application, and asks
// it for the services.
//
// Package unsure isn't here, nor are those in loose: the analyzer is silent on them.
var servicesArea = func() area {
	a := area{
		groups:  map[string][]func(){},
		origins: map[string][]any{},
		use:     func(context.Context) {},
		outcome: func(run func()) (string, bool) {
			got := strings.TrimPrefix(panicOf(run), "laravel: ")

			return got, strings.HasPrefix(got, "the application has ")
		},
	}
	add := func(name string, place any, options func() laravel.Options) {
		a.groups[name] = append(a.groups[name], func() {
			o := options()
			o.Config, o.Drivers, o.Logger = appConfig(), []db.Driver{sqlite.Driver}, slog.New(slog.DiscardHandler)
			app, err := laravel.New(o)
			if err != nil {
				panic(err)
			}
			defer func() { _ = app.Close() }()
			registered.Ask(app.Context(context.Background()))
		})
		a.origins[name] = append(a.origins[name], place)
	}
	for _, built := range registered.Built {
		add("app/registered.Built", built, func() laravel.Options { return laravel.Options{Services: built()} })
	}
	for _, register := range registered.Registered {
		add("app/registered.Registered", register, func() laravel.Options {
			return laravel.Options{Register: func(app *laravel.Registrar) error {
				register(app)

				return nil
			}}
		})
	}

	return a
}()
