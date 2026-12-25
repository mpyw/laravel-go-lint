package oracle_test

import (
	"log/slog"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"

	"go.laravel.com"
	"go.laravel.com/auth"
	"go.laravel.com/config"
	"go.laravel.com/db"
	"go.laravel.com/db/sqlite"
	"go.laravel.com/routing"
	"go.laravel.com/web"

	"example.com/app/auth/user"
	"example.com/app/route/signed/signedlinks"
)

// TestAnUncheckedSignedLinkServesAnyone builds each link of package signedlinks, and
// follows it for another user without its signature. The route answers it. The
// wants are those of the command that uses the package. The command signer has
// wants too, which no case can import.
func TestAnUncheckedSignedLinkServesAnyone(t *testing.T) {
	var starts []int
	for _, c := range signedlinks.Cases {
		_, start, _ := linesOf(t, c)
		starts = append(starts, start)
	}
	wants := commandWants(t, "route/signed/linker", starts)
	for i, c := range signedlinks.Cases {
		if len(wants[starts[i]]) != 1 {
			t.Errorf("the link at line %d has %d wants", starts[i], len(wants[starts[i]]))
		}
		var link string
		cfg := appConfig()
		app, err := laravel.New(laravel.Options{
			Config:  cfg,
			Drivers: []db.Driver{sqlite.Driver},
			Logger:  slog.New(slog.DiscardHandler),
			Users:   []laravel.UserProvider{laravel.Users[user.Member](members{})},
			Middleware: func(m *laravel.Middleware, _ *config.Config) {
				m.Web.Append(auth.Session[user.Member]{})
			},
			Routes: laravel.Routes{Web: func(route *routing.Router, _ *config.Config) {
				signedlinks.Routes(route)
				signedlinks.Members(route)
				route.Get("/link", func(r *web.Request) *web.Response {
					built, err := c(r)
					if err != nil {
						return web.Fail(err)
					}
					link = built

					return web.NoContent()
				})
			}},
		})
		if err != nil {
			t.Fatal(err)
		}
		t.Cleanup(func() { _ = app.Close() })
		get := func(path string) int {
			recorder := httptest.NewRecorder()
			request := httptest.NewRequest("GET", path, nil)
			// A guest is refused, and not sent to a login page.
			request.Header.Set("Accept", "application/json")
			app.ServeHTTP(recorder, request)

			return recorder.Code
		}
		if status := get("/link"); status != http.StatusNoContent {
			t.Fatalf("the link isn't built: %d", status)
		}
		signed, err := url.Parse(link)
		if err != nil || signed.Query().Get("signature") == "" {
			t.Fatalf("the link %q isn't signed: %v", link, err)
		}
		if other := strings.TrimSuffix(signed.Path, "/1") + "/2"; get(other) != http.StatusNoContent {
			t.Errorf("the route refuses %s", other)
		}
		// A guest gets nothing of the route that has no report.
		if status := get("/account/2"); status != http.StatusUnauthorized {
			t.Errorf("the route of members answers a guest with %d", status)
		}
	}
}
