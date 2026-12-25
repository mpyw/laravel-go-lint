package oracle_test

import (
	"fmt"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"slices"
	"strings"
	"testing"

	"go.laravel.com"
	"go.laravel.com/config"
	"go.laravel.com/db"
	"go.laravel.com/db/sqlite"
	"go.laravel.com/routing"
	"go.laravel.com/web"

	"example.com/app/app/loosened/appended"
	loosened "example.com/app/app/loosened/beside"
)

// The reports of middlewarestack aren't an area of the oracle: the framework says nothing
// of them, so they are in words of ours, and this test reads how an application with each
// case answers a request.

// TestAMiddlewareBesideADefaultOneLoosensNothing runs each case of package sent. With the
// options of one with a want, the application must answer as if the setting weren't
// there. With those that follow the report, the setting must work.
func TestAMiddlewareBesideADefaultOneLoosensNothing(t *testing.T) {
	// send gives the response of an application with options to one request.
	send := func(t *testing.T, options laravel.Options, method, path, body, site string) *httptest.ResponseRecorder {
		cfg := appConfig()
		cfg.App.Debug = true
		options.Config, options.Drivers, options.Logger = cfg, []db.Driver{sqlite.Driver}, slog.New(slog.DiscardHandler)
		echo := func(r *web.Request) *web.Response {
			input, err := r.Bind[struct {
				Bio  string  `json:"bio"`
				Note *string `json:"note"`
			}]()
			if err != nil {
				return web.Fail(err)
			}
			note := "nil"
			if input.Note != nil {
				note = fmt.Sprintf("%q", *input.Note)
			}

			return web.Text(fmt.Sprintf("bio=%q note=%s", input.Bio, note))
		}
		options.Routes = laravel.Routes{
			Web: func(route *routing.Router, _ *config.Config) {
				route.Post("/webhooks/stripe", echo)
				route.Get("/theme", func(*web.Request) *web.Response {
					return web.Text("").WithCookie(&http.Cookie{Name: "theme", Value: "dark"})
				})
			},
			API: func(route *routing.Router, _ *config.Config) { route.Post("/profile", echo) },
		}
		app, err := laravel.New(options)
		if err != nil {
			t.Fatal(err)
		}
		t.Cleanup(func() { _ = app.Close() })
		request := httptest.NewRequest(method, path, strings.NewReader(body))
		if body != "" {
			request.Header.Set("Content-Type", "application/json")
		}
		if site != "" {
			request.Header.Set("Sec-Fetch-Site", site)
		}
		recorder := httptest.NewRecorder()
		app.ServeHTTP(recorder, request)

		return recorder
	}
	// loosened reports whether the setting of each case works.
	passes := func(site string) func(t *testing.T, o laravel.Options) bool {
		return func(t *testing.T, o laravel.Options) bool {
			switch code := send(t, o, "POST", "/webhooks/stripe", "{}", site).Code; code {
			case http.StatusOK:
				return true
			case http.StatusForbidden:
				return false
			default:
				t.Fatalf("the response is %d", code)

				return false
			}
		}
	}
	answers := func(path, body, want string) func(t *testing.T, o laravel.Options) bool {
		return func(t *testing.T, o laravel.Options) bool {
			return strings.Contains(send(t, o, "POST", path, body, "").Body.String(), want)
		}
	}
	probes := []func(t *testing.T, o laravel.Options) bool{
		passes(""),
		passes("same-site"),
		passes("same-site"),
		answers("/api/profile", `{"bio": "  hi  "}`, `bio="  hi  "`),
		answers("/api/profile", `{"note": ""}`, `note=""`),
		func(t *testing.T, o laravel.Options) bool {
			cookies := send(t, o, "GET", "/theme", "", "").Result().Cookies()

			return slices.ContainsFunc(cookies, func(c *http.Cookie) bool { return c.Name == "theme" && c.Value == "dark" })
		},
	}
	cases := append(slices.Clone(loosened.Cases), loosened.Assigned())
	fixed := slices.Clone(loosened.Fixed)
	// appended.Options imports a package that takes a default middleware out, and
	// never calls it.
	cases, fixed, probes = append(cases, appended.Options), append(fixed, loosened.Fixed[0]), append(probes, passes(""))
	if len(cases) != len(probes) || len(fixed) != len(probes) {
		t.Fatal("a case has no probe, or no options that follow its report")
	}
	for i, probe := range probes {
		t.Run(fmt.Sprint(i), func(t *testing.T) {
			if file, line := startOf(cases[i].Middleware); len(wantsAt(t, file, line)) == 0 {
				t.Error("no analyzer reports the case")
			}
			if probe(t, cases[i]) {
				t.Error("an analyzer says that the setting has no effect, but it works")
			}
			if !probe(t, fixed[i]) {
				t.Error("the setting doesn't work as the report says to write it")
			}
		})
	}
}
