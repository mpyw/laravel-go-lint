package oracle_test

import (
	"bytes"
	"context"
	"fmt"
	"io/fs"
	"log/slog"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"slices"
	"testing"

	"go.laravel.com"
	"go.laravel.com/config"
	"go.laravel.com/db"
	"go.laravel.com/db/sqlite"
	"go.laravel.com/routing"
	"go.laravel.com/storage"
	"go.laravel.com/web"

	"example.com/app/infra/photoform"
	"example.com/app/infra/uploadform"
	"example.com/app/infra/uploadname"
)

// A storer stores the upload of a request, which its context is.
type storer = func(ctx context.Context, photo *web.Upload) (string, error)

// TestAnotherUploadOfTheNameOverwritesTheFile runs each case of package uploadname
// in two requests, each with an upload called me.txt. The two disks must then
// hold one file, with what the second request wrote. Most functions of
// right.go, where the analyzer is silent, aren't here.
func TestAnotherUploadOfTheNameOverwritesTheFile(t *testing.T) {
	for _, c := range uploadname.Cases {
		file, start, end := linesOf(t, c)
		t.Run(fmt.Sprintf("%d", start), func(t *testing.T) {
			wants := 0
			for line := start; line <= end; line++ {
				wants += len(wantsAt(t, file, line))
			}
			if wants != 1 {
				t.Fatalf("%d wants", wants)
			}
			stored := storing(t, func(ctx context.Context, _ *web.Upload) (string, error) { return c(ctx.(*web.Request)) })
			first := stored("first")
			second := stored("second")
			if len(first) != 1 || len(second) != 1 || first[0] == second[0] {
				t.Errorf("the disks hold %q, and then %q", first, second)
			}
		})
	}
}

// TestAnUploadThatIsLookedUpKeepsTheFile runs functions that give the name to the
// framework before they store, which have no report. The first file must stay.
func TestAnUploadThatIsLookedUpKeepsTheFile(t *testing.T) {
	for name, keep := range map[string]func(*web.Request) error{
		"Tabled": uploadname.Tabled, "Modeled": uploadname.Modeled, "Created": uploadname.Created,
		"Inserted": uploadname.Inserted, "Kept": uploadname.Kept, "Statted": uploadname.Statted,
		"Moved": uploadname.Moved,
	} {
		t.Run(name, func(t *testing.T) {
			stored := storing(t, func(ctx context.Context, photo *web.Upload) (string, error) {
				if _, err := db.Exec(ctx, "create table if not exists docs (id integer primary key, name text unique)"); err != nil {
					t.Fatal(err)
				}
				// Each request begins with the row of the file that is there.
				if there, _ := storage.Exists(ctx, "docs/me.txt"); there {
					t.Fatal("the file is on another disk")
				}
				there, err := storage.Use("public").Exists(ctx, "docs/me.txt")
				if err != nil {
					t.Fatal(err)
				}
				if _, err := db.Exec(ctx, "delete from docs"); err != nil {
					t.Fatal(err)
				}
				if there {
					if err := db.Table("docs").Insert(ctx, db.Values{"name": photo.Name}); err != nil {
						t.Fatal(err)
					}
				}
				// The second request may be refused by the unique index.
				_ = keep(ctx.(*web.Request))

				return "", nil
			})
			first := stored("first")
			second := stored("second")
			if len(first) != 1 || !slices.Contains(second, first[0]) {
				t.Errorf("the disks hold %q, and then %q", first, second)
			}
		})
	}
}

// TestAFormThatLooksNothingUpOverwritesTheFile runs each case of package uploadform
// in two requests, whose rules both pass, and the handlers that give what a form
// held to a helper that has the want.
func TestAFormThatLooksNothingUpOverwritesTheFile(t *testing.T) {
	// Each case, and the function that has its want.
	type given struct {
		run storer
		at  any
	}
	overwrites := func(t *testing.T, run storer) {
		stored := storing(t, run)
		first := stored("first")
		second := stored("second")
		if len(first) != 1 || len(second) != 1 || first[0] == second[0] {
			t.Errorf("the disks hold %q, and then %q", first, second)
		}
	}
	t.Run("photoform.Handle", func(t *testing.T) {
		overwrites(t, func(ctx context.Context, _ *web.Upload) (string, error) {
			return "", photoform.Handle(ctx.(*web.Request))
		})
	})
	t.Run("uploadform.Handle", func(t *testing.T) {
		overwrites(t, func(ctx context.Context, photo *web.Upload) (string, error) {
			return "", uploadform.Handle(ctx.(*web.Request))
		})
	})
	var cases []given
	for _, c := range uploadform.Cases {
		cases = append(cases, given{func(ctx context.Context, _ *web.Upload) (string, error) {
			return "", c(ctx.(*web.Request))
		}, c})
	}
	for _, c := range cases {
		file, start, end := linesOf(t, c.at)
		t.Run(fmt.Sprintf("%s:%d", filepath.Base(file), start), func(t *testing.T) {
			wants := 0
			for line := start; line <= end; line++ {
				wants += len(wantsAt(t, file, line))
			}
			if wants != 1 {
				t.Fatalf("%d wants", wants)
			}
			overwrites(t, c.run)
		})
	}
}

// TestAFormThatLooksTheNameUpKeepsTheFile runs handlers whose forms refuse a name
// that is taken, which have no report. The second request must fail, and the
// first file stay.
func TestAFormThatLooksTheNameUpKeepsTheFile(t *testing.T) {
	for name, c := range uploadform.Right {
		t.Run(name, func(t *testing.T) {
			var refused error
			stored := storing(t, func(ctx context.Context, _ *web.Upload) (string, error) {
				refused = c(ctx.(*web.Request))

				return "", nil
			})
			first := stored("first")
			if refused != nil {
				t.Fatal(refused)
			}
			second := stored("second")
			if refused == nil || len(first) != 1 || !slices.Equal(first, second) {
				t.Errorf("the disks hold %q, and then %q: %v", first, second, refused)
			}
		})
	}
}

// storing gives a function that sends an upload with a content to a route that
// runs c, and returns the contents of the files of two disks.
func storing(t *testing.T, c storer) func(content string) []string {
	t.Helper()
	cfg := appConfig()
	roots := []string{t.TempDir(), t.TempDir()}
	cfg.Filesystems = config.Filesystems{Default: "local", Disks: map[string]config.Disk{
		"local":  config.LocalDisk{Root: roots[0]},
		"public": config.LocalDisk{Root: roots[1]},
	}}
	app, err := laravel.New(laravel.Options{
		Config:  cfg,
		Drivers: []db.Driver{sqlite.Driver},
		Logger:  slog.New(slog.DiscardHandler),
		Routes: laravel.Routes{Bare: func(route *routing.Router, _ *config.Config) {
			route.Post("/", func(r *web.Request) *web.Response {
				form, err := r.Bind[struct {
					Avatar *web.Upload `json:"avatar"`
				}]()
				if err != nil {
					return web.Fail(err)
				}
				if _, err := c(r, form.Avatar); err != nil {
					return web.Fail(err)
				}

				return web.NoContent()
			})
		}},
	})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = app.Close() })

	return func(content string) []string {
		recorder := httptest.NewRecorder()
		app.ServeHTTP(recorder, namedUpload(t, content))
		if recorder.Code != http.StatusNoContent {
			t.Fatalf("the status is %d: %s", recorder.Code, recorder.Body)
		}
		var found []string
		for _, root := range roots {
			err := filepath.WalkDir(root, func(path string, entry fs.DirEntry, err error) error {
				if err != nil || entry.IsDir() {
					return err
				}
				data, err := os.ReadFile(path)
				found = append(found, string(data))

				return err
			})
			if err != nil {
				t.Fatal(err)
			}
		}

		return found
	}
}

// namedUpload is a request with an upload called avatar, of the file me.txt, and a title.
func namedUpload(t *testing.T, content string) *http.Request {
	t.Helper()
	var body bytes.Buffer
	form := multipart.NewWriter(&body)
	part, err := form.CreateFormFile("avatar", "me.txt")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := part.Write([]byte(content)); err != nil {
		t.Fatal(err)
	}
	if err := form.WriteField("title", "me"); err != nil {
		t.Fatal(err)
	}
	if err := form.Close(); err != nil {
		t.Fatal(err)
	}
	r := httptest.NewRequest("POST", "/", &body)
	r.Header.Set("Content-Type", form.FormDataContentType())

	return r
}
