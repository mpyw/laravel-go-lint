package oracle_test

import (
	"bytes"
	"context"
	"fmt"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"runtime"
	"strings"
	"testing"
	"time"

	"go.laravel.com"
	"go.laravel.com/cache"
	"go.laravel.com/config"
	"go.laravel.com/db"
	"go.laravel.com/db/sqlite"
	"go.laravel.com/routing"
	"go.laravel.com/web"

	"example.com/app/app/background"
	"example.com/app/app/outlived"
)

// TestWorkWithTheRequestFailsAfterTheResponse runs each case of package
// background in an application. The work waits in background.Sent until the
// response is sent. Then a work with a want must fail since its context is
// canceled, and one without must pass. The reports are in words of ours, since
// the framework only logs that error.
//
// A case of Refreshes is a request twice. The first one runs the function at once,
// where it must pass, with a want too: such a mistake doesn't fail each time.
//
// A case of Cleanups doesn't wait: the request returns after its function has run.
// Laravel gets no error of that function, so background.Cleaned is given it.
func TestWorkWithTheRequestFailsAfterTheResponse(t *testing.T) {
	endpoint := httptest.NewServer(http.HandlerFunc(func(http.ResponseWriter, *http.Request) {}))
	defer endpoint.Close()
	background.URL = endpoint.URL
	for group, handlers := range map[string][]web.Handler{"Handlers": background.Handlers, "Refreshes": background.Refreshes, "Cleanups": background.Cleanups} {
		if len(handlers) == 0 {
			t.Errorf("%s has no cases", group)
		}
		for _, handler := range handlers {
			_, line := placeOf(handler)
			t.Run(fmt.Sprintf("%s:%d", group, line), func(t *testing.T) {
				var failures bytes.Buffer
				app := backgroundApp(t, handler, slog.New(slog.NewTextHandler(&failures, &slog.HandlerOptions{Level: slog.LevelError})))
				request := func() {
					response := httptest.NewRecorder()
					app.ServeHTTP(response, httptest.NewRequest("GET", "/orders/1", nil))
					if response.Code >= 400 {
						t.Fatalf("the request fails with %d: %s", response.Code, failures.String())
					}
				}
				if group == "Refreshes" {
					background.Sent = func() {}
					request()
					if failures.Len() > 0 {
						t.Fatalf("the first request, which has no work, logs %s", failures.String())
					}
				}

				var works []place
				sent := make(chan struct{})
				background.Sent = func() {
					// The wants of a function are read by the line it starts on.
					pc, _, _, _ := runtime.Caller(1)
					fn := runtime.FuncForPC(pc)
					file, line := fn.FileLine(fn.Entry())
					works = append(works, place{file, line})
					<-sent
				}
				background.Cleaned = func(err error) {
					if err != nil {
						failures.WriteString(err.Error())
					}
				}
				if group == "Cleanups" {
					close(sent)
					request()
				} else {
					request()
					close(sent)
				}
				if err := app.WaitBackground(t.Context()); err != nil {
					t.Fatal(err)
				}
				if len(works) != 1 {
					t.Fatalf("the case runs %d works, not one", len(works))
				}
				wants := wantsAt(t, works[0].file, works[0].line)
				switch logged := failures.String(); {
				case len(wants) == 0 && logged != "":
					t.Errorf("no analyzer reports the work, but it logs %s", logged)
				case len(wants) > 0 && !strings.Contains(logged, "context canceled"):
					t.Errorf("an analyzer reports the work, but no context canceled is logged, only %q", logged)
				}
			})
		}
	}
}

// TestWorkWithAnEndedTransactionFails runs each case of package outlived in an
// application. The work runs after the commit. One with a want must then fail each
// time, with the framework's words, and one without must pass.
func TestWorkWithAnEndedTransactionFails(t *testing.T) {
	endpoint := httptest.NewServer(http.HandlerFunc(func(http.ResponseWriter, *http.Request) {}))
	defer endpoint.Close()
	outlived.URL = endpoint.URL
	if len(outlived.Handlers) == 0 {
		t.Error("Handlers has no cases")
	}
	for _, handler := range outlived.Handlers {
		_, line := placeOf(handler)
		t.Run(fmt.Sprintf("Handlers:%d", line), func(t *testing.T) {
			var failures bytes.Buffer
			app := backgroundApp(t, func(r *web.Request) *web.Response {
				// The cache holds an old value, so that Flexible refreshes it in work.
				if _, err := cache.Flexible(r, "orders", 0, time.Hour, func(context.Context) (int, error) { return 0, nil }); err != nil {
					return web.Fail(err)
				}
				if err := handler(r); err != nil {
					return web.Fail(err)
				}

				return web.NoContent()
			}, slog.New(slog.NewTextHandler(&failures, &slog.HandlerOptions{Level: slog.LevelError})))
			var works []place
			outlived.Ran = func() {
				// The wants of a function are read by the line it starts on.
				pc, _, _, _ := runtime.Caller(1)
				fn := runtime.FuncForPC(pc)
				file, line := fn.FileLine(fn.Entry())
				works = append(works, place{file, line})
			}
			response := httptest.NewRecorder()
			app.ServeHTTP(response, httptest.NewRequest("GET", "/orders/1", nil))
			if response.Code >= 400 {
				t.Fatalf("the request fails with %d: %s", response.Code, failures.String())
			}
			if err := app.WaitBackground(t.Context()); err != nil {
				t.Fatal(err)
			}
			if len(works) != 1 {
				t.Fatalf("the case runs %d works, not one", len(works))
			}
			wants := wantsAt(t, works[0].file, works[0].line)
			words := strings.TrimPrefix(db.ErrTransactionEnded.Error(), "db: ")
			switch logged := failures.String(); {
			case len(wants) == 0 && logged != "":
				t.Errorf("no analyzer reports the work, but it logs %s", logged)
			case len(wants) > 0 && !strings.Contains(logged, words):
				t.Errorf("an analyzer reports the work, but it logs %q, not %q", logged, words)
			case len(wants) > 0 && matching(wants, words) == nil:
				t.Errorf("the work fails with %q, which isn't what the analyzer says, %v", words, wants)
			}
		})
	}
}

// backgroundApp builds an application with handler, and a table of orders.
func backgroundApp(t *testing.T, handler web.Handler, logger *slog.Logger) *laravel.App {
	t.Helper()
	app, err := laravel.New(laravel.Options{
		Config:  appConfig(),
		Drivers: []db.Driver{sqlite.Driver},
		Logger:  logger,
		Routes: laravel.Routes{Web: func(route *routing.Router, _ *config.Config) {
			route.Get("/orders/{id}", handler)
		}},
	})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = app.Close() })
	if _, err := db.Exec(app.Context(t.Context()), "create table orders (id integer primary key, path text not null)"); err != nil {
		t.Fatal(err)
	}

	return app
}
