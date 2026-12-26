package oracle_test

import (
	"bytes"
	"context"
	"fmt"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"reflect"
	"runtime"
	"strings"
	"testing"
	"time"

	"go.laravel.com"
	"go.laravel.com/auth"
	"go.laravel.com/config"
	"go.laravel.com/db"
	"go.laravel.com/db/sqlite"
	"go.laravel.com/feature"
	"go.laravel.com/head"
	"go.laravel.com/log"
	"go.laravel.com/middleware"
	"go.laravel.com/routing"
	"go.laravel.com/view"
	"go.laravel.com/web"

	"example.com/app/route/builder"
)

// TestADroppedCopyHasNoEffect runs each case of package builder against the
// framework. The framework gives no message, so the cases aren't an area: a
// want of droppedresult is in our words. Instead each case shows what the
// framework does with the value: what a router answers, for example.
//
// It must do the same after Drop as with a value that Drop was never given
// when Drop has a want, and something else when it has none. With what Keep
// returns it must always do something else, so that the fix that a report
// gives works, and so that a setting nobody would see fails its case.
//
// builder.Unsure and builder.UnsureContexts aren't here: the analyzer is silent on
// them.
func TestADroppedCopyHasNoEffect(t *testing.T) {
	drops(t, "Routers", builder.Routers, newRouter, routerAnswers)
	drops(t, "Forms", builder.Forms, newRouter, routerAnswers)

	// A route doesn't give its router, which answers for it.
	var router *routing.Router
	newRoute := func() *routing.Route {
		router = newRouter()

		return router.Get("/posts/{post}", showPost).Name("show")
	}
	drops(t, "Routes", builder.Routes, newRoute, func(t *testing.T, _ *routing.Route) string { return answers(t, router) })

	drops(t, "Throttles", builder.Throttles, func() middleware.Throttle { return middleware.ThrottlePerMinute(2) }, middlewareAnswers)
	drops(t, "Scoped", builder.Scoped, func() middleware.FeatureRequirement[builder.Team, bool] {
		return middleware.RequireFeature(builder.Beta)
	}, middlewareAnswers)
	drops(t, "Fallbacks", builder.Fallbacks, func() middleware.FeatureRequirement[feature.Global, bool] {
		return middleware.RequireFeature(builder.Closed)
	}, middlewareAnswers)

	drops(t, "Handlers", builder.Handlers, func() web.Handler { return slow }, func(_ *testing.T, h web.Handler) string { return served(h, "/") })
	drops(t, "Responses", builder.Responses, func() *web.Response { return web.Text("ok") }, func(_ *testing.T, res *web.Response) string {
		return served(func(*web.Request) *web.Response { return res }, "/")
	})

	var logged bytes.Buffer
	drops(t, "LogHandlers", builder.LogHandlers, func() slog.Handler {
		logged.Reset()

		return slog.NewTextHandler(&logged, nil)
	}, func(_ *testing.T, h slog.Handler) string {
		r := web.NewRequest(httptest.NewRequest("GET", "/", nil))
		slog.New(h).InfoContext(r, "x")

		return fmt.Sprintf("logs the request's ID: %t", strings.Contains(logged.String(), r.ID()))
	})

	drops(t, "Requests", builder.Requests, func() *web.Request {
		return web.NewRequest(httptest.NewRequest("GET", "/", nil))
	}, func(_ *testing.T, r *web.Request) string {
		shared := view.Funcs(r)["shared"].(func(string) any)

		return fmt.Sprintf("%s %s, team %v, log values %v", r.Method, r.URL.Path, shared("team"), log.Attrs(r))
	})
	drops(t, "Captures", builder.Captures, func() *http.Request {
		builder.Into = &web.Captured{}

		return httptest.NewRequest("GET", "/", nil)
	}, func(_ *testing.T, r *http.Request) string {
		kernel(slow).ServeHTTP(httptest.NewRecorder(), r)

		return fmt.Sprintf("captured: %t", builder.Into.Request != nil)
	})
}

// TestADroppedContextHasNoEffect does the same with the functions that return a
// context. What the framework reads from one is mostly private to it, so the cases
// compare what the context holds, by the names of its keys, and the log values, the
// hidden value, the user, and the connection that the framework finds in it.
func TestADroppedContextHasNoEffect(t *testing.T) {
	cfg := appConfig()
	cfg.Database.Connections = map[string]config.Connection{"reporting": {URL: "sqlite::memory:"}}
	app, err := laravel.New(laravel.Options{Config: cfg, Drivers: []db.Driver{sqlite.Driver}, Logger: slog.New(slog.DiscardHandler)})
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = app.Close() }()
	base := log.WithHidden(log.With(app.Context(t.Context()), "plan", "pro"), "admin", "1")
	builder.Running, builder.Pool = app, db.From(db.Connection(base, "reporting"))

	holds := func(_ *testing.T, ctx context.Context) string {
		admin, _ := log.Hidden[string](ctx, "admin")
		user := "none"
		if member, ok := memberOf(ctx); ok {
			user = member.ID
		}

		return fmt.Sprintf("%v, log values %v, admin %q, user %s, in a transaction %t, on reporting %t",
			context.WithValue(ctx, holdsKey{}, ""), log.Attrs(ctx), admin, user, db.InTransaction(ctx), db.From(ctx).Pool() == builder.Pool.Pool())
	}
	drops(t, "Contexts", builder.Contexts, func() context.Context { return base }, holds)

	err = db.Transaction(base, func(tx context.Context) error {
		drops(t, "InTransaction", builder.InTransaction, func() context.Context { return tx }, holds)

		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
}

type holdsKey struct{}

// memberOf is the user that ctx carries. auth.User panics without a guard.
func memberOf(ctx context.Context) (member *builder.Member, ok bool) {
	defer func() {
		if recover() != nil {
			ok = false
		}
	}()

	return auth.User[builder.Member](ctx), true
}

// drops runs the cases of values that fresh gives. does says what the
// framework does with one.
func drops[T any](t *testing.T, group string, cases []builder.Case[T], fresh func() T, does func(*testing.T, T) string) {
	t.Helper()
	if len(cases) == 0 {
		t.Errorf("%s has no cases", group)
	}
	for _, c := range cases {
		fn := runtime.FuncForPC(reflect.ValueOf(c.Drop).Pointer())
		file, line := fn.FileLine(fn.Entry())
		t.Run(fmt.Sprintf("%s:%d", group, line), func(t *testing.T) {
			untouched := does(t, fresh())
			value := fresh()
			c.Drop(value)
			dropped := does(t, value)
			if kept := does(t, c.Keep(fresh())); kept == untouched {
				t.Errorf("with the value that Keep returns, the framework does what it does without it:\n%s", kept)
			}
			reported := len(wantsAt(t, file, line)) > 0
			if reported && dropped != untouched {
				t.Errorf("an analyzer reports the call, but it has an effect: the framework does\n%s\nand without the call\n%s", dropped, untouched)
			}
			if !reported && dropped == untouched {
				t.Errorf("the call has no effect, but no analyzer reports it: the framework does\n%s", dropped)
			}
		})
	}
}

func kernel(h web.Handler) *web.Kernel {
	return &web.Kernel{Handler: h, Logger: slog.New(slog.DiscardHandler)}
}

// served is how h answers a GET of target: the parts of the response that a
// case can change. The body of an error is a page, which only its type and
// its status tell apart.
func served(h web.Handler, target string) string {
	response := httptest.NewRecorder()
	kernel(h).ServeHTTP(response, httptest.NewRequest("GET", target, nil))
	body := ""
	if response.Code < 300 {
		body = response.Body.String()
	}
	header := response.Header()

	return fmt.Sprintf("%s: %d %s, stamp %q, ran %q, vary %q: %s", target, response.Code, header.Get("Content-Type"), header.Get("X-Stamp"), header.Get("X-Ran"), header.Get("Vary"), body)
}

// slow answers in a while, unless its request is canceled first.
func slow(r *web.Request) *web.Response {
	select {
	case <-r.Done():
	case <-time.After(20 * time.Millisecond):
	}

	return web.Text("ok")
}

// showPost is the handler of the one route of the routers.
func showPost(r *web.Request) *web.Response {
	switch r.PathValue("post") {
	case "missing":
		return web.Abort(http.StatusNotFound)
	case "slow":
		return slow(r)
	}
	tags, err := head.Render(r)
	if err != nil {
		return web.Fail(err)
	}

	return web.Text(fmt.Sprintf("up to %d fields, noindex %t", r.Limits().Fields, strings.Contains(tags, "noindex")))
}

func newRouter() *routing.Router { return routing.New().Middleware(builder.Stamp{}) }

// routerAnswers gives router a route, and returns how it answers.
func routerAnswers(t *testing.T, router *routing.Router) string {
	router.Get("/posts/{post}", showPost).Name("show")

	return answers(t, router)
}

// answers is how a router with a route for /posts/{post} answers requests
// that tell its settings apart, and whether it knows the route's name.
func answers(t *testing.T, router *routing.Router) string {
	t.Helper()
	handler, err := router.Handler()
	if err != nil {
		t.Fatal(err)
	}
	var out []string
	for _, target := range []string{"/posts/1", "/admin/posts/1", "/posts/a", "/posts/missing", "/posts/slow", "http://tenant.test/posts/1"} {
		out = append(out, served(handler, target))
	}
	_, named := router.Lookup("show")

	return strings.Join(append(out, fmt.Sprintf("a route named show: %t", named)), "\n")
}

// middlewareAnswers is how an application with a route behind m answers, by
// status. Two visits to a route with a throttle of the same limit as those of
// builder.Throttles come first. They count against m too when it is that
// throttle, since the two then share a count. Then three visitors come.
func middlewareAnswers[M web.Middleware](t *testing.T, m M) string {
	t.Helper()
	ok := func(*web.Request) *web.Response { return web.Text("ok") }
	app, err := laravel.New(laravel.Options{
		Config:   appConfig(),
		Drivers:  []db.Driver{sqlite.Driver},
		Logger:   slog.New(slog.DiscardHandler),
		Features: []feature.Definition{builder.Beta, builder.Closed},
		Routes: laravel.Routes{Web: func(route *routing.Router, _ *config.Config) {
			route.Middleware(middleware.ThrottlePerMinute(2)).Get("/other", ok)
			route.Middleware(m).Get("/", ok)
		}},
	})
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = app.Close() }()
	var codes []string
	for _, visit := range []struct{ path, ip string }{
		{"/other", "192.0.2.1"}, {"/other", "192.0.2.1"},
		{"/", "192.0.2.1"}, {"/", "192.0.2.2"}, {"/", "192.0.2.2"}, {"/", "192.0.2.3"},
	} {
		request := httptest.NewRequest("GET", visit.path, nil)
		request.RemoteAddr = visit.ip + ":1234"
		response := httptest.NewRecorder()
		app.ServeHTTP(response, request)
		codes = append(codes, fmt.Sprintf("%s from %s: %d", visit.path, visit.ip, response.Code))
	}

	return strings.Join(codes, "\n")
}
