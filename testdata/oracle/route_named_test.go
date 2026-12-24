package oracle_test

import (
	"context"
	"fmt"
	"log/slog"
	"net/http/httptest"
	"path"
	"path/filepath"
	"reflect"
	"regexp"
	"runtime"
	"slices"
	"strings"
	"testing"

	"go.laravel.com"
	"go.laravel.com/config"
	"go.laravel.com/db"
	"go.laravel.com/db/sqlite"
	"go.laravel.com/routing"
	"go.laravel.com/web"

	"example.com/app/route/named"
	"example.com/app/route/named/admin"
	"example.com/app/route/named/admin/condition"
	"example.com/app/route/named/admin/has"
	"example.com/app/route/named/admin/helper"
	"example.com/app/route/named/admin/resource"
	"example.com/app/route/named/bootstrap"
	"example.com/app/route/named/dynamic"
	"example.com/app/route/named/feature"
	"example.com/app/route/named/handlers"
	"example.com/app/route/named/mall"
	"example.com/app/route/named/mounted"
	"example.com/app/route/named/open"
	"example.com/app/route/named/open/start"
	"example.com/app/route/named/routes"
	"example.com/app/route/named/shop"
	"example.com/app/route/named/twice"
)

// routeNamedArea is the cases of the URLs of named routes, each built with an
// application that registers the routes. urls refuses one without a parameter
// that its route needs with a fixed error. Every case without a want must have
// a URL. named.Unsure isn't here: the analyzer is silent on it, and the
// framework refuses most.
var routeNamedArea = func() area {
	var build named.Case
	contexts := map[string]context.Context{}
	var ctx context.Context
	a := area{
		groups:  map[string][]func(){},
		origins: map[string][]any{},
		use: func(context.Context) {
			contexts["named"] = serveNamed(laravel.Options{
				Packages: []laravel.Package{named.Package{}},
				Routes: laravel.Routes{Web: func(route *routing.Router, _ *config.Config) {
					route.Get("/response", func(*web.Request) *web.Response { return namedResponse })
				}},
			})
			contexts["bootstrap"] = serveNamed(bootstrap.Options())
			contexts["feature"] = serveNamed(feature.Options())
			contexts["shop"] = serveNamed(laravel.Options{Routes: laravel.Routes{Web: shop.Routes}})
			contexts["mounted"] = serveNamed(laravel.Options{Routes: laravel.Routes{Web: mounted.Web}})
			contexts["open"] = serveNamed(laravel.Options{Routes: laravel.Routes{Web: open.Kinds, Bare: start.Routes}})
			contexts["twice"] = serveNamed(laravel.Options{Routes: twice.Site})
			contexts["dynamic"] = serveNamed(laravel.Options{Routes: dynamic.Site})
		},
		outcome: func(run func()) (string, bool) {
			run()
			if _, err := build(ctx); err != nil {
				return strings.TrimPrefix(err.Error(), "urls: "), true
			}

			return "", false
		},
	}
	for _, group := range []struct {
		name, app string
		cases     []named.Case
	}{
		{"route/named.Missing", "named", named.Missing},
		{"route/named.Fine", "named", named.Fine},
		{"route/named/bootstrap.Cases", "bootstrap", bootstrap.Cases},
		{"route/named/feature.Cases", "feature", feature.Cases},
		{"route/named/shop.Cases", "shop", shop.Cases},
		{"route/named/admin.Cases", "mounted", admin.Cases},
		{"route/named/admin/helper.Cases", "mounted", helper.Cases},
		{"route/named/admin/resource.Cases", "mounted", resource.Cases},
		{"route/named/admin/condition.Cases", "mounted", condition.Cases},
		{"route/named/admin/has.Cases", "mounted", has.Cases},
		{"route/named/open.Cases", "open", open.Cases},
		{"route/named/open/start.Cases", "open", start.Cases},
		{"route/named/twice.Cases", "twice", twice.Cases},
		{"route/named/dynamic.Cases", "dynamic", dynamic.Cases},
	} {
		for _, c := range group.cases {
			a.groups[group.name] = append(a.groups[group.name], func() { build, ctx = c, contexts[group.app] })
			a.origins[group.name] = append(a.origins[group.name], c)
		}
	}

	return a
}()

// namedResponse is what the application of package named answers /response
// with.
var namedResponse *web.Response

// serveNamed builds an application with options, and returns its context. It
// lets the cases of package named answer a request of the one that has
// /response, the first.
func serveNamed(options laravel.Options) context.Context {
	options.Config = appConfig()
	options.Drivers = []db.Driver{sqlite.Driver}
	options.Logger = slog.New(slog.DiscardHandler)
	app, err := laravel.New(options)
	if err != nil {
		panic(err)
	}
	if named.Send == nil {
		named.Send = func(res *web.Response) (string, error) {
			namedResponse = res
			var captured web.Captured
			recorder := httptest.NewRecorder()
			app.ServeHTTP(recorder, web.Capture(httptest.NewRequest("GET", "/response", nil), &captured))
			if captured.Cause == nil && recorder.Code != 302 {
				return "", fmt.Errorf("the response is a %d without a cause", recorder.Code)
			}

			return recorder.Header().Get("Location"), captured.Cause
		}
	}

	return app.Context(context.Background())
}

var (
	belowRoute = regexp.MustCompile(`^route "[^"]*": `)
	belowParam = regexp.MustCompile(`^(missing the "[^"]*" parameter), in the calls? at (.*)$`)
)

// TestTheCallsBelowARouteFail builds the URL of each case of package handlers,
// which the analyzer reports at the routes of package routes. The wants there
// must be of exactly the cases that lack a parameter, each with the framework's
// words and the place of the case.
func TestTheCallsBelowARouteFail(t *testing.T) {
	var want []string
	for _, register := range []any{routes.Web, routes.Staff, routes.API} {
		file, line := runtime.FuncForPC(reflect.ValueOf(register).Pointer()).FileLine(reflect.ValueOf(register).Pointer())
		for _, w := range wantsAt(t, file, line) {
			message := strings.ReplaceAll(w.String(), `\`, "")
			route := belowRoute.FindString(message)
			for _, part := range strings.Split(message[len(route):], "; ") {
				m := belowParam.FindStringSubmatch(part)
				if m == nil {
					t.Fatalf("can't read the want %q", message)
				}
				for _, place := range strings.Split(m[2], ", ") {
					want = append(want, route+m[1]+" at "+place)
				}
			}
		}
	}
	ctx := serveNamed(bootstrap.Options())
	var got []string
	for _, build := range handlers.Cases {
		if _, err := build(ctx); err != nil {
			fn := runtime.FuncForPC(reflect.ValueOf(build).Pointer())
			file, line := fn.FileLine(fn.Entry())
			dir := path.Join("example.com/app/route/named", filepath.Base(filepath.Dir(file)))
			got = append(got, fmt.Sprintf("%s at %s/%s:%d", strings.TrimPrefix(err.Error(), "urls: "), dir, filepath.Base(file), line))
		}
	}
	slices.Sort(got)
	slices.Sort(want)
	if len(got) == 0 || !slices.Equal(got, want) {
		t.Errorf("the framework refuses\n%s\nbut the wants are\n%s", strings.Join(got, "\n"), strings.Join(want, "\n"))
	}
}

// The call of package shop fails with the application of package mall too,
// which is why its report isn't given twice.
func TestTheCallOfTwoApplicationsFailsInBoth(t *testing.T) {
	ctx := serveNamed(laravel.Options{Routes: laravel.Routes{Web: mall.Routes}})
	if _, err := mall.Cases[0](ctx); err == nil {
		t.Error("the framework builds the URL")
	}
}
