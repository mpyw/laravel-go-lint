package oracle_test

import (
	"fmt"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"reflect"
	"runtime"
	"strings"
	"testing"

	"go.laravel.com"
	"go.laravel.com/db"
	"go.laravel.com/db/sqlite"

	"example.com/app/infra/response/chosen"
	refused "example.com/app/infra/response/dropped"
)

// The reports of httpresult aren't an area of the oracle: the framework says nothing of
// them, so they are in words of ours, and this test reads what each case gives when the
// server refuses its request.

// TestARefusedWriteGivesNoError runs each case of package sent against a server that
// answers with a 500. One with a want must get there and give no error. One that asks the
// client to fail must give one.
func TestARefusedWriteGivesNoError(t *testing.T) {
	requests := 0
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		requests++
		w.WriteHeader(http.StatusInternalServerError)
	}))
	t.Cleanup(server.Close)
	application := func(t *testing.T, options laravel.Options) *laravel.App {
		options.Config, options.Drivers, options.Logger = appConfig(), []db.Driver{sqlite.Driver}, slog.New(slog.DiscardHandler)
		app, err := laravel.New(options)
		if err != nil {
			t.Fatal(err)
		}
		t.Cleanup(func() { _ = app.Close() })

		return app
	}
	app := application(t, laravel.Options{})
	// The want of closure is in the function inside it, and no test asks for it.
	for _, c := range refused.Unnoticed {
		file, line := startOf(c)
		t.Run(fmt.Sprintf("Unnoticed:%d", line), func(t *testing.T) {
			before := requests
			if err := c(app.Context(t.Context()), server.URL); err != nil {
				t.Errorf("an analyzer says that the refusal goes unnoticed, but the case gives %v", err)
			}
			if requests == before {
				t.Error("the case sends no request")
			}
			if len(wantsAt(t, file, line)) == 0 && !strings.Contains(runtime.FuncForPC(reflect.ValueOf(c).Pointer()).Name(), "closure") {
				t.Error("no analyzer reports the case")
			}
		})
	}
	// The cases of Noticed whose client fails a refused request.
	for i, c := range refused.Noticed[:4] {
		t.Run(fmt.Sprintf("Noticed:%d", i), func(t *testing.T) {
			if err := c(app.Context(t.Context()), server.URL); err == nil {
				t.Error("no analyzer reports the request, but its refusal goes unnoticed")
			}
		})
	}
	t.Run("Options.HTTP", func(t *testing.T) {
		file, line := startOf(chosen.Own)
		if len(wantsAt(t, file, line)) == 0 {
			t.Error("no analyzer reports the request with a client of its own")
		}
		ctx := application(t, chosen.Options).Context(t.Context())
		if err := chosen.Ensured(ctx, server.URL); err == nil {
			t.Error("the client of the application doesn't fail a refused request")
		}
		if err := chosen.Own(ctx, server.URL); err != nil {
			t.Errorf("a client of its own gives %v", err)
		}
	})
}
