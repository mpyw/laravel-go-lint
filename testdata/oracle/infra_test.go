package oracle_test

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"io/fs"
	"log/slog"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"go.laravel.com"
	"go.laravel.com/config"
	"go.laravel.com/db"
	"go.laravel.com/db/sqlite"
	"go.laravel.com/routing"
	"go.laravel.com/web"

	"example.com/app/infra/decimal"
	"example.com/app/infra/disk"
)

// infraArea is the cases of the texts that are read as a decimal number, each of
// which panics, or returns an error. Those of the paths that a disk is given need
// an application, so TestADiskRefusesThePath runs them.
var infraArea = func() area {
	a := area{
		groups:  map[string][]func(){},
		origins: map[string][]any{},
		use:     func(context.Context) {},
	}
	// A case only notes its error, since it can't return it.
	var failed error
	for _, read := range decimal.Texts {
		a.groups["infra/decimal.Texts"] = append(a.groups["infra/decimal.Texts"], func() { failed = read() })
		a.origins["infra/decimal.Texts"] = append(a.origins["infra/decimal.Texts"], read)
	}
	a.outcome = func(run func()) (string, bool) {
		failed = nil
		got := panicOf(run)
		if failed != nil {
			got = failed.Error()
		}

		return strings.CutPrefix(got, "numeric: ")
	}

	return a
}()

// TestADiskRefusesThePath runs each case of package disk in a request to an
// application with two local disks. One with a want must fail with the error of a
// path that a disk refuses, whose reason is the want. The rest of that error is
// the path, which a report leaves out. One without a want must pass.
func TestADiskRefusesThePath(t *testing.T) {
	local := t.TempDir()
	if err := os.MkdirAll(filepath.Join(local, "avatars"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(local, "avatars", "1.png"), []byte("x"), 0o644); err != nil {
		t.Fatal(err)
	}
	cfg := appConfig()
	cfg.Filesystems = config.Filesystems{Default: "local", Disks: map[string]config.Disk{
		"local":  config.LocalDisk{Root: local},
		"public": config.LocalDisk{Root: t.TempDir()},
	}}
	var handler web.Handler
	app, err := laravel.New(laravel.Options{
		Config:  cfg,
		Drivers: []db.Driver{sqlite.Driver},
		Logger:  slog.New(slog.DiscardHandler),
		Routes: laravel.Routes{Bare: func(route *routing.Router, _ *config.Config) {
			route.Post("/", func(r *web.Request) *web.Response { return handler(r) })
		}},
	})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = app.Close() })

	check := func(name string, origin any, run func(r *web.Request) error) {
		file, line := placeOf(origin)
		t.Run(fmt.Sprintf("%s:%d", name, line), func(t *testing.T) {
			reached := false
			var failed error
			handler = func(r *web.Request) *web.Response {
				reached, failed = true, run(r)

				return web.Text("")
			}
			app.ServeHTTP(httptest.NewRecorder(), avatarUpload(t))
			if !reached {
				t.Fatal("the case isn't reached")
			}
			wants := wantsAt(t, file, line)
			if len(wants) == 0 {
				if failed != nil {
					t.Errorf("no analyzer reports the path, but the call fails with %q", failed)
				}
				return
			}
			refusal, ok := errors.AsType[*fs.PathError](failed)
			if !ok {
				t.Fatalf("an analyzer reports the path, but the call gives %v", failed)
			}
			if got := refusal.Err.Error(); len(wants) != 1 || matching(wants, got) == nil {
				t.Errorf("the framework refuses the path with %q, which isn't what the analyzer says, %v", got, wants)
			}
		})
	}
	for _, call := range disk.Paths {
		check("Paths", call, call)
	}
	for _, call := range disk.Uploads {
		check("Uploads", call, func(r *web.Request) error {
			form, err := r.Bind[struct {
				Avatar *web.Upload `json:"avatar"`
			}]()
			if err != nil {
				t.Fatal(err)
			}

			return call(r, form.Avatar)
		})
	}
	for _, page := range disk.Responses {
		check("Responses", page, func(r *web.Request) error {
			res := page.Respond(r)
			if res.Cause() != nil && res.Status != http.StatusNotFound {
				t.Errorf("the response has the status %d, not 404", res.Status)
			}

			return res.Cause()
		})
	}
}

// avatarUpload is a request with an upload called avatar.
func avatarUpload(t *testing.T) *http.Request {
	t.Helper()
	var body bytes.Buffer
	form := multipart.NewWriter(&body)
	part, err := form.CreateFormFile("avatar", "me.txt")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := part.Write([]byte("x")); err != nil {
		t.Fatal(err)
	}
	if err := form.Close(); err != nil {
		t.Fatal(err)
	}
	r := httptest.NewRequest("POST", "/", &body)
	r.Header.Set("Content-Type", form.FormDataContentType())

	return r
}
