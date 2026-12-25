package unread_test

import (
	"reflect"
	"testing"

	"github.com/mpyw/laravel-go-lint/internal/infra/unread"
	"github.com/mpyw/laravel-go-lint/internal/program/vetted"
)

const (
	handlers = `package handlers

import (
	"context"

	"go.laravel.com/httpclient"
)

func Send(ctx context.Context) error {
	_, err := httpclient.Post(ctx, "")

	return err
}
`
	message = "a status such as 500 from the Post at example.com/app/infra/response/handlers/handlers.go:10 goes unnoticed, since the response is dropped and the error is nil for any status: call httpclient.EnsureSuccessful().Post instead"
)

// options is package name with the options of an application, and imports others.
func options(name, options string, imports ...string) string {
	source := "package " + name + "\n\nimport (\n\t\"go.laravel.com\"\n\t\"go.laravel.com/httpclient\"\n"
	for _, path := range imports {
		source += "\t_ \"example.com/app/infra/response/" + path + "\"\n"
	}

	return source + ")\n\nvar _ httpclient.Options\n\nfunc main() { _ = laravel.Options{" + options + "} }\n"
}

func imports(name, path string) string {
	return "package " + name + "\n\nimport _ \"example.com/app/infra/response/" + path + "\"\n"
}

// TestWholePrograms runs the analyzer as go vet does, on programs that have the write, the
// options, and what sets the client up in different packages, some of them below others.
func TestWholePrograms(t *testing.T) {
	const custom = "HTTP: func(c *httpclient.Client) *httpclient.Client { return c.EnsureSuccessful() }"
	sources := map[string]string{
		"handlers": handlers,
		"routes":   imports("routes", "handlers"),
		"setup":    options("setup", custom),
		"boot":     options("boot", "Config: nil"),
		"below":    imports("below", "setup"),
		"above":    imports("above", "boot"),

		"lost":      options("main", "Config: nil", "routes"),
		"twice":     options("main", "Config: nil", "routes", "handlers"),
		"booted":    "package main\n\nimport (\n\t_ \"example.com/app/infra/response/above\"\n\t_ \"example.com/app/infra/response/routes\"\n)\n\nfunc main() {}\n",
		"own":       options("main", custom, "routes"),
		"elsewhere": options("main", "Config: nil", "routes", "below"),
		"empty":     options("main", "", "routes"),
		"quiet":     options("main", "Config: nil"),
	}
	run := func(module string) map[string][]string {
		in := map[string]string{}
		for name, source := range sources {
			in["infra/response/"+name] = source
		}

		return vetted.Messages(t, unread.Analyzer, module, in)
	}
	want := map[string][]string{"infra/response/lost": {message}, "infra/response/twice": {message}, "infra/response/booted": {message}}
	if got := run("example.com/app"); !reflect.DeepEqual(got, want) {
		t.Errorf("the reports are %q, not %q", got, want)
	}
	// A write in another module isn't the user's.
	if got := run("example.com/other"); len(got) > 0 {
		t.Errorf("a write of another module has the reports %q", got)
	}
}

func TestFact(*testing.T) { new(unread.Fact).AFact() }
