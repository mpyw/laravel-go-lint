package oracle_test

import (
	"context"
	"fmt"
	"log/slog"
	"net/http/httptest"
	"slices"
	"strings"

	"go.laravel.com"
	"go.laravel.com/config"
	"go.laravel.com/db"
	"go.laravel.com/db/sqlite"
	"go.laravel.com/model"
	"go.laravel.com/routing"
	"go.laravel.com/urls"
	"go.laravel.com/web"

	"example.com/app/route/params"
)

// namedRoutes are the routes that each case of package params builds a URL
// of, by name: of no parameter, of one, and of several, in the path and in
// the domain, optional or not.
var namedRoutes = map[string]urls.NamedRoute{
	"none":     {URI: "/posts"},
	"one":      {URI: "/posts/{post}"},
	"rest":     {URI: "/files/{path...}"},
	"optional": {URI: "/archive/{year?}/{tab?}"},
	"two":      {URI: "/posts/{post}/comments/{comment}"},
	"three":    {URI: "/posts/{post}/comments/{comment}/replies/{reply}"},
	"domain":   {URI: "/tabs/{tab}", Domain: "{post}.example.com"},
}

// parameterErrors are the starts of the errors of parameters that aren't
// names and values in pairs (urls/urls.go:270, :277).
var parameterErrors = []string{"give the parameters as ", "the parameter name "}

// routeParamsArea is the cases of the parameters of a named route's URL,
// which urls refuses with a fixed error. A report must be the error for
// every route, so an error is the area's only when all routes have it.
// params.Unsure isn't here: the analyzer is silent on it, and the framework
// refuses most.
var routeParamsArea = func() area {
	var build params.Case
	var fine bool
	var ctx context.Context
	a := area{
		groups:  map[string][]func(){},
		origins: map[string][]any{},
		use:     func(context.Context) { ctx = serveNamedRoutes() },
		outcome: func(run func()) (string, bool) {
			run()
			messages := routeParamsErrors(ctx, build)
			if fine && !slices.Contains(messages, "") {
				return fmt.Sprintf("no route takes the parameters: %q", messages), true
			}
			if len(messages) > 1 {
				return strings.Join(messages, "; "), false
			}

			return messages[0], slices.ContainsFunc(parameterErrors, func(s string) bool { return strings.HasPrefix(messages[0], s) })
		},
	}
	for name, cases := range map[string][]params.Case{
		"route/params.Counts":  params.Counts,
		"route/params.Names":   params.Names,
		"route/params.Fine":    params.Fine,
		"route/params.Depends": params.Depends,
	} {
		for _, c := range cases {
			a.groups[name] = append(a.groups[name], func() { build, fine = c, name == "route/params.Fine" })
			a.origins[name] = append(a.origins[name], c)
		}
	}

	return a
}()

// serveNamedRoutes builds an application with namedRoutes, and returns its
// context. It lets the cases answer a request of it with a response.
func serveNamedRoutes() context.Context {
	var response *web.Response
	app, err := laravel.New(laravel.Options{
		Config:  appConfig(),
		Drivers: []db.Driver{sqlite.Driver},
		Logger:  slog.New(slog.DiscardHandler),
		Routes: laravel.Routes{Web: func(route *routing.Router, _ *config.Config) {
			for name, named := range namedRoutes {
				on := route
				if named.Domain != "" {
					on = route.Domain(named.Domain)
				}
				on.Get(named.URI, func(*web.Request) *web.Response { return web.NoContent() }).Name(name)
			}
			route.Get("/response", func(*web.Request) *web.Response { return response })
		}},
	})
	if err != nil {
		panic(err)
	}
	params.Send = func(res *web.Response) (string, error) {
		response = res
		var captured web.Captured
		recorder := httptest.NewRecorder()
		app.ServeHTTP(recorder, web.Capture(httptest.NewRequest("GET", "/response", nil), &captured))
		if captured.Cause == nil && recorder.Code != 302 {
			return "", fmt.Errorf("the response is a %d without a cause", recorder.Code)
		}

		return recorder.Header().Get("Location"), captured.Cause
	}

	return app.Context(context.Background())
}

// routeParamsErrors are the errors that build gives for each of namedRoutes,
// each once, without the start that names the route (urls/urls.go:318), and
// "" for a URL. The generator that build is given matches models to a route's
// parameters, as the application's does, or doesn't.
func routeParamsErrors(ctx context.Context, build params.Case) []string {
	var messages []string
	for _, match := range []func(any) string{model.RouteParameter, nil} {
		generator := &urls.Generator{
			Root:           "http://example.com",
			Key:            "key",
			Lookup:         func(name string) (urls.NamedRoute, bool) { route, ok := namedRoutes[name]; return route, ok },
			RouteParameter: match,
			RouteKey:       model.RouteKey,
		}
		for name := range namedRoutes {
			message := ""
			if _, err := build(ctx, generator, name); err != nil {
				message = strings.TrimPrefix(err.Error(), fmt.Sprintf("urls: route %q: ", name))
			}
			if !slices.Contains(messages, message) {
				messages = append(messages, message)
			}
		}
	}

	return messages
}
