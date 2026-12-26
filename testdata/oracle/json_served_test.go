package oracle_test

import (
	"context"
	"encoding/json/jsontext"
	"encoding/json/v2"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"reflect"
	"strings"
	"testing"

	"go.laravel.com"
	"go.laravel.com/config"
	"go.laravel.com/db"
	"go.laravel.com/db/sqlite"
	"go.laravel.com/queue"
	"go.laravel.com/routing"
	"go.laravel.com/slack"
	"go.laravel.com/web"
	"go.laravel.com/workflow"

	"example.com/app/json/acted"
	"example.com/app/json/answered"
	"example.com/app/json/broadcasted"
	"example.com/app/json/cached"
	"example.com/app/json/carried"
	"example.com/app/json/cases"
	"example.com/app/json/flagged"
	"example.com/app/json/jsoncolumn"
	jsonmailed "example.com/app/json/mailed"
	jsonposted "example.com/app/json/posted"
	"example.com/app/json/sessioned"
)

// TestAValueThatCantBeStoredOrSentFails runs each case of the fixtures of the JSON
// area that store or send a value outside a job, in a handler of an application. One
// with a want must fail with what its Fails names, and each other must do neither fail
// nor log an error. The words of encoding/json/v2 vary, so jsontype reports them in
// words of ours, and the cases aren't an area of the oracle.
func TestAValueThatCantBeStoredOrSentFails(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(http.ResponseWriter, *http.Request) {}))
	defer server.Close()
	jsonposted.URL = server.URL
	acted.Clicks(clickSlack)

	for name, list := range map[string][]cases.Case{
		"acted": acted.Cases, "answered": answered.Cases, "broadcasted": broadcasted.Cases, "cached": cached.Cases, "carried": carried.Cases,
		"column": jsoncolumn.Cases, "flagged": flagged.Cases, "mailed": jsonmailed.Cases, "session": sessioned.Cases, "posted": jsonposted.Cases,
	} {
		for _, c := range list {
			at := c.At
			if at == nil {
				at = c.Run
			}
			file, line := placeOf(at)
			t.Run(fmt.Sprintf("%s:%d", name, line), func(t *testing.T) {
				wants := wantsAt(t, file, line)
				if (len(wants) > 0) != (c.Fails != "") {
					t.Fatalf("the case has %d wants, and fails with %q", len(wants), c.Fails)
				}
				switch status, failure := serveCase(t, c); {
				case c.Fails == "" && (status >= 400 || failure != ""):
					t.Errorf("no analyzer reports the case, but it gives %d: %s", status, failure)
				case c.Fails != "" && !strings.Contains(failure, c.Fails):
					t.Errorf("an analyzer reports the case, but it gives %d without %q: %s", status, c.Fails, failure)
				}
			})
		}
	}
}

// serveCase runs c in a handler, and returns the status of the response, and each
// error that the handler returns, panics with, or logs.
func serveCase(t *testing.T, c cases.Case) (status int, failure string) {
	t.Helper()
	var failures []string
	options := laravel.Options{
		Config:   appConfig(),
		Drivers:  []db.Driver{sqlite.Driver},
		Features: c.Flags, Jobs: c.Jobs, Workflows: c.Workflows,
		Logger: slog.New(failureLog{&failures}),
		Routes: laravel.Routes{Web: func(route *routing.Router, _ *config.Config) {
			route.Get("/", func(r *web.Request) *web.Response {
				defer func() {
					if recovered := recover(); recovered != nil {
						failures = append(failures, fmt.Sprint(recovered))
						panic(recovered)
					}
				}()
				res, err := c.Run(r)
				switch {
				case err != nil:
					failures = append(failures, err.Error())
					return web.Fail(err)
				case res != nil:
					return res
				}

				return web.Text("ok")
			})
		}},
	}
	options.Config.Queue.Default = "sync"
	if c.Queued {
		options.Config.Queue.Default = "database"
	}
	app, err := laravel.New(options)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = app.Close() }()
	if _, err := db.Exec(app.Context(context.Background()), "create table named (id integer primary key, name text, meta text)"); err != nil {
		t.Fatal(err)
	}
	if c.Queued {
		if err := errors.Join(queue.CreateTables(app.Context(context.Background())), workflow.CreateTables(app.Context(context.Background()))); err != nil {
			t.Fatal(err)
		}
	}
	if c.Start != nil {
		c.Start()
	}
	requests := 1
	if c.Again {
		requests = 2
	}
	for range requests {
		status = max(status, answerTo(app))
	}

	return status, strings.Join(failures, "\n")
}

// request gives app a request, and returns the status of its answer.
func answerTo(app *laravel.App) int {
	recorder := httptest.NewRecorder()
	request := httptest.NewRequest(http.MethodGet, "/", nil)
	request.Header.Set("Referer", "/back")
	// A stream that fails is cut short by a panic, once it has logged why.
	func() {
		defer func() {
			if recovered := recover(); recovered != nil && recovered != http.ErrAbortHandler {
				panic(recovered)
			}
		}()
		app.ServeHTTP(recorder, request)
	}()

	return recorder.Code
}

// failureLog keeps the message and the attributes of each error that is logged.
type failureLog struct{ failures *[]string }

func (failureLog) Enabled(_ context.Context, level slog.Level) bool { return level >= slog.LevelError }

func (l failureLog) WithAttrs([]slog.Attr) slog.Handler { return l }

func (l failureLog) WithGroup(string) slog.Handler { return l }

func (l failureLog) Handle(_ context.Context, r slog.Record) error {
	words := []string{r.Message}
	r.Attrs(func(a slog.Attr) bool {
		words = append(words, a.Value.String())

		return true
	})
	*l.failures = append(*l.failures, strings.Join(words, " "))

	return nil
}

// clickSlack runs the job that a click on an element with action queues: it decodes
// the action that the element carries into the type that the bot lists.
func clickSlack(ctx context.Context, action slack.Action) error {
	// The list has a value of each name. What decodes the action is only its type.
	bot, err := slack.New(slack.Options{Actions: []slack.Action{action}})
	if err != nil {
		return err
	}
	carried, err := json.Marshal(action, json.Deterministic(true))
	if err != nil {
		return err
	}
	data, err := json.Marshal(map[string]jsontext.Value{"action": carried, "interaction": jsontext.Value("{}")})
	if err != nil {
		return err
	}
	of := reflect.TypeOf(action)
	name := of.PkgPath() + "." + of.Name()
	if named, ok := action.(interface{ ActionName() string }); ok {
		name = named.ActionName()
	}

	return bot.Run(ctx, name, data)
}
