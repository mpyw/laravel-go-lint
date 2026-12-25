package oracle_test

import (
	"bytes"
	"fmt"
	"io/fs"
	"log/slog"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"testing"

	"go.laravel.com"
	"go.laravel.com/config"
	"go.laravel.com/db"
	"go.laravel.com/db/sqlite"
	"go.laravel.com/routing"
	"go.laravel.com/web"

	"example.com/app/infra/uploadname"
)

// TestAnotherUploadOfTheNameOverwritesTheFile runs each case of package uploadname
// in two requests, each with an upload called me.txt. The two disks must then
// hold one file, with what the second request wrote. uploadname.Right and the
// functions beside it aren't here: the analyzer is silent.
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

			// stored are the contents of the files of the two disks.
			stored := func(content string) []string {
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
			first := stored("first")
			second := stored("second")
			if len(first) != 1 || len(second) != 1 || first[0] == second[0] {
				t.Errorf("the disks hold %q, and then %q", first, second)
			}
		})
	}
}

// namedUpload is a request with an upload called avatar, of the file me.txt.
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
	if err := form.Close(); err != nil {
		t.Fatal(err)
	}
	r := httptest.NewRequest("POST", "/", &body)
	r.Header.Set("Content-Type", form.FormDataContentType())

	return r
}
