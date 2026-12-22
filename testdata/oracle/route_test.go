package oracle_test

import (
	"context"
	"fmt"
	"slices"
	"strings"

	"go.laravel.com/routing"

	"example.com/app/route/path"
)

// routeArea is the cases of go.laravel.com/routing's routes, which
// (*routing.Router).Handler rejects with a fixed error that stops the
// application from booting. path.Unsure isn't here (see its comment).
var routeArea = func() area {
	var register func(*routing.Router) *routing.Route
	a := area{
		groups:  map[string][]func(){},
		origins: map[string][]any{},
		use:     func(context.Context) {},
		outcome: func(run func()) (string, bool) {
			run()

			return routeOutcome(register)
		},
	}
	for name, cases := range map[string][]func(*routing.Router) *routing.Route{
		"route/path.Paths":    path.Paths,
		"route/path.Methods":  path.Methods,
		"route/path.Prefixes": path.Prefixes,
		"route/path.Places":   path.Places,
		"route/path.Others":   path.Others,
	} {
		for _, c := range cases {
			a.groups[name] = append(a.groups[name], func() { register = c })
			a.origins[name] = append(a.origins[name], c)
		}
	}

	return a
}()

// otherRouteErrors are the starts of the errors of a route whose path the
// framework can read, and of a route without a handler
// (routing/table.go:182, :192, :234, routing/pattern.go:192). An error
// of any other words is taken as one of a path, so that a case without a
// want fails on it.
var otherRouteErrors = []string{"the handler is nil", "it redirects to ", "parsing "}

// routeOutcome registers a route on a new router, and returns the error
// that Handler gives it. The analyzer can't see the prefix that a routes
// function's router has, so a report must be the error under a prefix too.
func routeOutcome(register func(*routing.Router) *routing.Route) (string, bool) {
	got := routeError(routing.New(), register)
	if got == "" || slices.ContainsFunc(otherRouteErrors, func(s string) bool { return strings.HasPrefix(got, s) }) {
		return got, false
	}
	if under := routeError(routing.New().Prefix("/area/{zone}"), register); under != got {
		return fmt.Sprintf("%s, but under a prefix %q", got, under), true
	}

	return got, true
}

// routeError is what Handler says of the one route that register adds to
// router, "" for nothing: its error without the count of the wrong routes,
// and without the place and the route that start the line
// (routing/table.go:29, :49).
func routeError(router *routing.Router, register func(*routing.Router) *routing.Route) string {
	route := register(router)
	_, err := router.Handler()
	if err == nil {
		return ""
	}
	line := strings.TrimPrefix(err.Error(), "routing: 1 of the routes can't be registered:\n")
	_, message, ok := strings.Cut(line, ": "+route.String()+": ")
	if !ok {
		return line
	}

	return message
}
