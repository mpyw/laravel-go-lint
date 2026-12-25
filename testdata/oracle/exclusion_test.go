package oracle_test

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"reflect"
	"runtime"
	"strings"
	"testing"

	"go.laravel.com"
	"go.laravel.com/db"
	"go.laravel.com/db/sqlite"
	"go.laravel.com/routing"
	"go.laravel.com/web"

	"example.com/app/route/excluded/app/excluding"
	"example.com/app/route/excluded/literal"
	moved "example.com/app/route/excluded/moved/bootstrap"
)

// TestAFunctionLiteralMatchesNoMiddleware runs each case of package literal.
// The framework gives no message, so a want of middlewareexclusion is in our
// words. Instead a case with a want leaves the middleware in place, and one
// without takes it away, or replaces it with another of its code.
func TestAFunctionLiteralMatchesNoMiddleware(t *testing.T) {
	for _, c := range literal.Routes {
		exclusion(t, c, func() string {
			router := routing.New()
			c(router)
			handler, err := router.Handler()
			if err != nil {
				t.Fatal(err)
			}

			return stamp(handler)
		})
	}
	through := func(stack web.Stack) string {
		handler := web.Handler(func(*web.Request) *web.Response { return web.Text("ok") })

		return stamp(handler.Through(stack...))
	}
	for _, c := range literal.Stacks {
		exclusion(t, c, func() string {
			stack := web.Stack{literal.Stamps("set")}
			c(&stack)

			return through(stack)
		})
	}
	for _, c := range literal.Applications {
		exclusion(t, c, func() string {
			m := &laravel.Middleware{Web: web.Stack{literal.Stamps("set")}}
			c(m)

			return through(m.Web)
		})
	}
}

// stamp is what a middleware of package literal leaves on a response.
func stamp(h web.Handler) string {
	response := httptest.NewRecorder()
	kernel(h).ServeHTTP(response, httptest.NewRequest("GET", "/", nil))

	return response.Header().Get("X-Stamp")
}

// exclusion fails unless the case c has a want exactly when the framework
// leaves the middleware as it was, whose stamp is "set".
func exclusion(t *testing.T, c any, run func() string) {
	t.Helper()
	fn := runtime.FuncForPC(reflect.ValueOf(c).Pointer())
	file, line := fn.FileLine(fn.Entry())
	t.Run(fmt.Sprintf("%d", line), func(t *testing.T) {
		got := run()
		if reported := len(wantsAt(t, file, line)) > 0; reported != (got == "set") {
			t.Errorf("reported: %t, but the response is stamped %q", reported, got)
		}
	})
}

// TestAnExclusionOfAGlobalMiddlewareHasNoEffect serves the application of
// package app/excluding, whose routes each leave a global middleware out, and
// shows that it runs all the same. The application that moved one to the web
// group does leave it out.
func TestAnExclusionOfAGlobalMiddlewareHasNoEffect(t *testing.T) {
	served := func(o laravel.Options, request *http.Request) *httptest.ResponseRecorder {
		o.Config = appConfig()
		o.Drivers = []db.Driver{sqlite.Driver}
		app, err := laravel.New(o)
		if err != nil {
			t.Fatal(err)
		}
		defer func() { _ = app.Close() }()
		response := httptest.NewRecorder()
		app.ServeHTTP(response, request)

		return response
	}
	get := func(target string) *http.Request { return httptest.NewRequest("GET", target, nil) }

	for _, build := range []any{excluding.Options, moved.Options} {
		fn := runtime.FuncForPC(reflect.ValueOf(build).Pointer())
		file, line := fn.FileLine(fn.Entry())
		wantsAt(t, file, line)
	}
	if body := served(excluding.Options(), get("/trim?name=%20a%20")).Body.String(); body != "[a]" {
		t.Errorf("TrimStrings didn't run: %q", body)
	}
	if body := served(excluding.Options(), get("/empty?name=")).Body.String(); body != "none" {
		t.Errorf("ConvertEmptyStrings didn't run: %q", body)
	}
	if header := served(excluding.Options(), get("/headers")).Header(); header.Get("X-Content-Type-Options") == "" {
		t.Errorf("SecurityHeaders didn't run: %v", header)
	}

	// The call in the Bare routes is in a function of its own.
	bare := excluding.Options().Routes.Bare
	fn := runtime.FuncForPC(reflect.ValueOf(bare).Pointer())
	file, line := fn.FileLine(fn.Entry())
	if len(wantsAt(t, file, line)) == 0 {
		t.Error("the Bare routes have no want")
	}
	spoofed := httptest.NewRequest("POST", "/spoof", strings.NewReader("_method=PUT"))
	spoofed.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	if code := served(excluding.Options(), spoofed).Code; code != http.StatusOK {
		t.Errorf("SpoofMethods didn't run: %d", code)
	}

	if body := served(moved.Options(), get("/trim?name=%20a%20")).Body.String(); body != "[ a ]" {
		t.Errorf("Without didn't leave the moved TrimStrings out: %q", body)
	}
}
