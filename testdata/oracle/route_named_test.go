package oracle_test

import (
	"context"
	"fmt"
	"log/slog"
	"net/http/httptest"
	"strings"

	"go.laravel.com"
	"go.laravel.com/config"
	"go.laravel.com/db"
	"go.laravel.com/db/sqlite"
	"go.laravel.com/routing"
	"go.laravel.com/web"

	"example.com/app/route/named"
	"example.com/app/route/named/bootstrap"
	"example.com/app/route/named/dynamic"
	"example.com/app/route/named/feature"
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
