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
	"go.laravel.com/middleware"
	"go.laravel.com/routing"
	"go.laravel.com/web"

	"example.com/app/app/loosened/appended"
	"example.com/app/app/loosened/bare"
	loosened "example.com/app/app/loosened/beside"
	"example.com/app/app/loosened/stateful"
	"example.com/app/app/loosened/stateless"
)

// The reports of middlewarestack aren't an area of the oracle: the framework says nothing
// of them, so they are in words of ours, and this test reads how an application with each
// case answers a request.

// TestAMiddlewareBesideADefaultOneLoosensNothing runs each case of package beside. With the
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
	theme := func(t *testing.T, o laravel.Options) bool {
		cookies := send(t, o, "GET", "/theme", "", "").Result().Cookies()

		return slices.ContainsFunc(cookies, func(c *http.Cookie) bool { return c.Name == "theme" && c.Value == "dark" })
	}
	probes := []func(t *testing.T, o laravel.Options) bool{
		passes(""),
		passes("same-site"),
		passes("same-site"),
		answers("/api/profile", `{"bio": "  hi  "}`, `bio="  hi  "`),
		answers("/api/profile", `{"note": ""}`, `note=""`),
		passes(""),
	}
	var starts []int
	for _, options := range loosened.Cases {
		_, line := startOf(options.Middleware)
		starts = append(starts, line)
	}
	wants := commandWants(t, "app/loosened/loosens", starts)
	if len(loosened.Cases) != len(probes) || len(loosened.Fixed) != len(probes) {
		t.Fatal("a case has no probe, or no options that follow its report")
	}
	for i, probe := range probes {
		t.Run(fmt.Sprint(i), func(t *testing.T) {
			if len(wants[starts[i]]) != 1 {
				t.Errorf("the case has the wants %v", wants[starts[i]])
			}
			if probe(t, loosened.Cases[i]) {
				t.Error("an analyzer says that the setting has no effect, but it works")
			}
			if !probe(t, loosened.Fixed[i]) {
				t.Error("the setting doesn't work as the report says to write it")
			}
		})
	}
	t.Run("a middleware that another package takes out", func(t *testing.T) {
		// appended.Options imports a package that takes a default middleware out, and
		// never calls it.
		_, line := startOf(appended.Options.Middleware)
		if len(commandWants(t, "app/loosened/stripped", []int{line})[line]) != 1 {
			t.Error("no analyzer reports the case")
		}
		if passes("")(t, appended.Options) {
			t.Error("an analyzer says that the setting has no effect, but it works")
		}
	})
	t.Run("a wrapper that takes the default one out", func(t *testing.T) {
		if passes("")(t, bare.Options()) {
			t.Error("the setting works without the wrapper")
		}
		if !passes("")(t, bare.Wrap(bare.Options())) {
			t.Error("the setting doesn't work with the wrapper, so the silence is wrong")
		}
	})
	t.Run("a Replace for each of two", func(t *testing.T) {
		options := laravel.Options{Middleware: func(m *laravel.Middleware, _ *config.Config) {
			m.Replace(middleware.ValidateCSRFToken{Except: []string{"webhooks/*"}})
			m.Replace(middleware.ValidateCSRFToken{Except: []string{"hooks/*"}})
		}}
		if passes("")(t, options) {
			t.Error("the first Replace isn't lost, so the report needn't say to join the two")
		}
	})
	t.Run("a cookie", func(t *testing.T) {
		add := laravel.Options{Middleware: func(m *laravel.Middleware, _ *config.Config) {
			m.Web.Append(middleware.EncryptCookies{Except: []string{"theme"}})
		}}
		replace := laravel.Options{Middleware: func(m *laravel.Middleware, _ *config.Config) {
			m.Replace(middleware.EncryptCookies{Except: []string{"theme"}})
		}}
		if theme(t, add) || !theme(t, replace) {
			t.Error("the setting of EncryptCookies doesn't work as the reports of the commands say")
		}
	})
}

// TestStatefulAPIRunsTheLastMiddlewareOfTheWebStack sends a request of a browser on another
// site of the same domain to an API route that package stateful excepts. The analyzer is silent
// on the application where the setting works, and reports the one where it doesn't.
func TestStatefulAPIRunsTheLastMiddlewareOfTheWebStack(t *testing.T) {
	excepted := func(t *testing.T, options laravel.Options, path string) bool {
		routes := func(route *routing.Router, _ *config.Config) {
			route.Post("/hooks/paid", func(*web.Request) *web.Response { return web.NoContent() })
		}
		options.Routes = laravel.Routes{API: routes, Web: routes}
		app, err := setUp(t, options)
		if err != nil {
			t.Fatal(err)
		}
		request := httptest.NewRequest("POST", path, nil)
		request.Header.Set("Sec-Fetch-Site", "same-site")
		request.AddCookie(&http.Cookie{Name: app.Config().Session.Cookie, Value: "a"})
		recorder := httptest.NewRecorder()
		app.ServeHTTP(recorder, request)
		if code := recorder.Code; code != http.StatusNoContent && code != http.StatusForbidden {
			t.Fatalf("the response is %d: %s", code, recorder.Body)
		}

		return recorder.Code == http.StatusNoContent
	}
	_, appended := startOf(stateful.Appended.Middleware)
	_, prepended := startOf(stateful.Prepended.Middleware)
	wants := commandWants(t, "app/loosened/statefulapp", []int{appended, prepended})
	if len(wants[appended]) != 0 || !excepted(t, stateful.Appended, "/api/hooks/paid") {
		t.Errorf("the appended middleware has no effect, or the wants %v", wants[appended])
	}
	if len(wants[prepended]) == 0 || excepted(t, stateful.Prepended, "/api/hooks/paid") {
		t.Errorf("the prepended middleware works, but has the wants %v", wants[prepended])
	}
	// Without it, API routes check nothing, and web routes run both.
	_, off := startOf(stateless.Off.Middleware)
	if len(commandWants(t, "app/loosened/statelessapp", []int{off})[off]) == 0 || excepted(t, stateless.Off, "/hooks/paid") {
		t.Error("the middleware works where StatefulAPI is false, or has no want")
	}
}
