package oracle_test

import (
	"context"
	"fmt"
	"log/slog"
	"strings"
	"testing"

	"go.laravel.com"
	"go.laravel.com/db"
	"go.laravel.com/db/sqlite"

	"example.com/app/search/columns"
	"example.com/app/search/hooks"
	"example.com/app/search/models"
	"example.com/app/search/reindex"
	"example.com/app/search/searchable"
	"example.com/app/search/tags"
)

// The cases of the search area aren't an area of the oracle: the framework joins the
// errors of a model's tags, one on each line, and each needs a want of its own.
//
// The Unsure functions aren't here: the analyzers are silent on them.

// searchApp builds an application whose search engine finds nothing, which checks a
// search before it asks the engine, as every engine does.
func searchApp(options laravel.Options) (*laravel.App, error) {
	options.Config = appConfig()
	options.Config.Search.Engine = "discard"
	options.Drivers = []db.Driver{sqlite.Driver}
	options.Logger = slog.New(slog.DiscardHandler)

	return laravel.New(options)
}

// checkSearch holds the wants of the case at place to err: each line of the error is
// the whole of one, and each is a line.
func checkSearch(t *testing.T, name string, place any, run func() error) {
	file, line := placeOf(place)
	t.Run(fmt.Sprintf("%s:%d", name, line), func(t *testing.T) {
		wants := wantsAt(t, file, line)
		var lines []string
		if err := run(); err != nil {
			lines = strings.Split(err.Error(), "\n")
		}
		said := map[string]bool{}
		for _, l := range lines {
			words, ok := strings.CutPrefix(l, "search: ")
			want := matching(wants, words)
			if !ok || want == nil {
				t.Errorf("the framework says %q, which no analyzer reports", l)
				continue
			}
			said[want.String()] = true
		}
		for _, want := range wants {
			if !said[want.String()] {
				t.Errorf("an analyzer reports %q, but the framework says %q", want, lines)
			}
		}
	})
}

// TestTheBootRefusesTheSearchableModelsReported boots an application with each list. A
// list with wants stops the boot with exactly those errors.
func TestTheBootRefusesTheSearchableModelsReported(t *testing.T) {
	for name, lists := range map[string][]func() laravel.Options{"tags": tags.Lists, "searchable": searchable.Lists, "hooks": hooks.Lists} {
		for _, list := range lists {
			checkSearch(t, name, list, func() error {
				app, err := searchApp(list())
				if err == nil {
					_ = app.Close()
				}

				return err
			})
		}
	}
}

// TestASearchFailsOnTheColumnReported runs each search on an application that lists its
// model. One with a want fails with exactly that error.
func TestASearchFailsOnTheColumnReported(t *testing.T) {
	app, err := searchApp(laravel.Options{Searchable: []any{models.Post{}, models.Ticket{}, models.Dated{}, models.Article{}}})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = app.Close() })
	for _, search := range columns.Searches {
		checkSearch(t, "columns", search, func() error { return search(app.Context(context.Background())) })
	}
}

// TestTheBootPanicsOnASearchNeedsReindexWithoutAStruct shows why the reports of package
// reindex are in our words: the boot doesn't return an error, but panics in reflect's.
func TestTheBootPanicsOnASearchNeedsReindexWithoutAStruct(t *testing.T) {
	for _, list := range reindex.Lists {
		file, line := placeOf(list)
		t.Run(fmt.Sprintf("reindex:%d", line), func(t *testing.T) {
			got := panicOf(func() {
				app, err := searchApp(list())
				if err != nil {
					t.Fatal(err)
				}
				_ = app.Close()
			})
			if reported := len(wantsAt(t, file, line)) > 0; reported != strings.HasPrefix(got, "reflect: FieldByName of non-struct type ") || !reported && got != "" {
				t.Errorf("an analyzer reports the list: %t, but the boot panics with %q", reported, got)
			}
		})
	}
}
