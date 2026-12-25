package oracle_test

import (
	"context"
	"fmt"
	"log/slog"
	"net/http/httptest"
	"strings"
	"testing"

	"go.laravel.com"
	"go.laravel.com/config"
	"go.laravel.com/db"
	"go.laravel.com/db/sqlite"
	"go.laravel.com/routing"
	"go.laravel.com/web"

	"example.com/app/search/columns"
	"example.com/app/search/filtered"
	"example.com/app/search/hooks"
	"example.com/app/search/limited"
	"example.com/app/search/models"
	"example.com/app/search/ranked"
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

// TestASearchFailsOnTheRankingReported runs each search with both values of its
// condition. Each want is an error of one of them at least, and a search without a want
// fails with neither. A search with a want may fail in other words too with the other
// value, since a line of code has one report.
func TestASearchFailsOnTheRankingReported(t *testing.T) {
	app, err := searchApp(laravel.Options{Searchable: []any{models.Post{}, models.Ticket{}}})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = app.Close() })
	for _, search := range ranked.Searches {
		file, line := placeOf(search)
		t.Run(fmt.Sprintf("ranked:%d", line), func(t *testing.T) {
			said := ""
			for _, on := range []bool{false, true} {
				if err := search(app.Context(context.Background()), on); err != nil {
					said += err.Error() + "\n"
				}
			}
			checkSaid(t, file, line, said)
		})
	}
}

// checkSaid holds the wants of the case at line to the errors said, one on each line.
func checkSaid(t *testing.T, file string, line int, said string) {
	t.Helper()
	wants := wantsWithin(t, file, line)
	if len(wants) == 0 && said != "" {
		t.Errorf("no analyzer reports the search, but it fails with %q", said)
	}
	for _, want := range wants {
		found := false
		for l := range strings.Lines(said) {
			words, ok := strings.CutPrefix(strings.TrimSuffix(l, "\n"), "search: ")
			found = found || ok && matching(wants, words) == want
		}
		if !found {
			t.Errorf("an analyzer reports %q, but the framework says %q", want, said)
		}
	}
}

// TestASearchOfARequestWithoutTermsFails gives each search a request without a query
// string. One with a want fails with its words, and one without passes. A search of a
// request with terms passes, as its author sees it.
func TestASearchOfARequestWithoutTermsFails(t *testing.T) {
	for _, search := range ranked.Requests {
		file, line := placeOf(search)
		t.Run(fmt.Sprintf("request:%d", line), func(t *testing.T) {
			for _, url := range []string{"/", "/?q=go"} {
				said, reached := "", false
				app, err := searchApp(laravel.Options{
					Searchable: []any{models.Post{}},
					Routes: laravel.Routes{Web: func(route *routing.Router, _ *config.Config) {
						route.Get("/", func(r *web.Request) *web.Response {
							reached = true
							if err := search(r); err != nil {
								said = err.Error() + "\n"
							}

							return web.Text("")
						})
					}},
				})
				if err != nil {
					t.Fatal(err)
				}
				app.ServeHTTP(httptest.NewRecorder(), httptest.NewRequest("GET", url, nil))
				_ = app.Close()
				switch {
				case !reached:
					t.Fatalf("no route answers %s", url)
				case url == "/":
					checkSaid(t, file, line, said)
				case said != "":
					t.Errorf("the search fails with terms too: %q", said)
				}
			}
		})
	}
}

// databaseApp builds an application whose searches run on the database engine, with the
// tables that statements make.
func databaseApp(t *testing.T, searchable []any, statements ...string) context.Context {
	t.Helper()
	_, url := openFile(t, statements...)
	cfg := appConfig()
	cfg.Database.URL = url
	app, err := laravel.New(laravel.Options{
		Config:     cfg,
		Drivers:    []db.Driver{sqlite.Driver},
		Logger:     slog.New(slog.DiscardHandler),
		Searchable: searchable,
	})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = app.Close() })

	return app.Context(context.Background())
}

// TestAPaginatorIgnoresALimit runs each search of two of five tickets in pages of three.
// One with a want finds three, and has more pages, and one without finds two.
func TestAPaginatorIgnoresALimit(t *testing.T) {
	ctx := databaseApp(t, []any{models.Ticket{}},
		"create table tickets (code text primary key, title text not null)",
		"insert into tickets (code, title) values ('a', 'a'), ('b', 'b'), ('c', 'c'), ('d', 'd'), ('e', 'e')")
	for _, search := range limited.Searches {
		file, line := placeOf(search)
		t.Run(fmt.Sprintf("limited:%d", line), func(t *testing.T) {
			n, more, err := search(ctx)
			if err != nil {
				t.Fatal(err)
			}
			reported := len(wantsAt(t, file, line)) > 0
			if reported && (n != 3 || !more) || !reported && (n != 2 || more) {
				t.Errorf("an analyzer reports the limit: %t, but the search finds %d, with more pages: %t", reported, n, more)
			}
		})
	}
}

// TestTheDatabaseEngineDoesNotCallASearchIndexedOfItsOwnBuilder searches a table with a
// public row and a hidden one. A model with a want finds both.
func TestTheDatabaseEngineDoesNotCallASearchIndexedOfItsOwnBuilder(t *testing.T) {
	for _, c := range filtered.Cases {
		file, line := placeOf(c.List)
		t.Run(fmt.Sprintf("filtered:%d", line), func(t *testing.T) {
			var statements []string
			for _, table := range []string{"hiddens", "showns"} {
				statements = append(statements,
					"create table "+table+" (id integer primary key, title text not null, public boolean not null)",
					"insert into "+table+" (id, title, public) values (1, 'a', true), (2, 'a', false)")
			}
			n, err := c.Search(databaseApp(t, c.List().Searchable, statements...))
			if err != nil {
				t.Fatal(err)
			}
			if reported := len(wantsAt(t, file, line)) > 0; reported != (n == 2) {
				t.Errorf("an analyzer reports the model: %t, but its search finds %d rows", reported, n)
			}
		})
	}
}
