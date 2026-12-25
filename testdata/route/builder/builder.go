// Package builder holds calls of functions that return a changed copy.
package builder

import (
	"context"
	"errors"
	"log/slog"
	"net/http"
	"net/url"
	"time"

	"go.laravel.com/feature"
	"go.laravel.com/head"
	"go.laravel.com/log"
	"go.laravel.com/middleware"
	"go.laravel.com/rate"
	"go.laravel.com/routing"
	"go.laravel.com/view"
	"go.laravel.com/web"
)

// A Case gives one value to a function twice: Drop drops the result, and Keep
// returns it. When Drop has a want, the framework treats the value after it as
// one that Drop was never given. When it has none, Drop changed the value.
type Case[T any] struct {
	Drop func(T)
	Keep func(T) T
}

// Stamp marks each response.
type Stamp struct{}

// Handle adds the mark.
func (Stamp) Handle(r *web.Request, next web.Next) *web.Response {
	return next(r).WithHeader("X-Stamp", "yes")
}

// Ran marks each response too, in a header of its own.
type Ran struct{}

// Handle adds the mark.
func (Ran) Handle(r *web.Request, next web.Next) *web.Response {
	return next(r).WithHeader("X-Ran", "yes")
}

// Routers are the methods of a router. The router has the middleware Stamp.
var Routers = []Case[*routing.Router]{
	{
		func(route *routing.Router) { route.Domain("tenant.test") }, // want "Domain returns a new router and leaves the old one as it was, so this call has no effect: use the router it returns"
		func(route *routing.Router) *routing.Router { return route.Domain("tenant.test") },
	},
	{
		func(route *routing.Router) { route.JSON() }, // want "JSON returns a new router and leaves the old one as it was, so this call has no effect: use the router it returns"
		func(route *routing.Router) *routing.Router { return route.JSON() },
	},
	{
		func(route *routing.Router) { route.Limits(web.Limits{Fields: 7}) }, // want "Limits returns a new router and leaves the old one as it was, so this call has no effect: use the router it returns"
		func(route *routing.Router) *routing.Router { return route.Limits(web.Limits{Fields: 7}) },
	},
	{
		func(route *routing.Router) { route.Middleware(Ran{}) }, // want "Middleware returns a new router and leaves the old one as it was, so this call has no effect: use the router it returns"
		func(route *routing.Router) *routing.Router { return route.Middleware(Ran{}) },
	},
	{
		func(route *routing.Router) { route.Name("admin.") }, // want "Name returns a new router and leaves the old one as it was, so this call has no effect: use the router it returns"
		func(route *routing.Router) *routing.Router { return route.Name("admin.") },
	},
	{
		func(route *routing.Router) { route.Precognitive() }, // want "Precognitive returns a new router and leaves the old one as it was, so this call has no effect: use the router it returns"
		func(route *routing.Router) *routing.Router { return route.Precognitive() },
	},
	{
		func(route *routing.Router) { route.Prefix("/admin") }, // want "Prefix returns a new router and leaves the old one as it was, so this call has no effect: use the router it returns"
		func(route *routing.Router) *routing.Router { return route.Prefix("/admin") },
	},
	{
		func(route *routing.Router) { route.Timeout(time.Nanosecond) }, // want "Timeout returns a new router and leaves the old one as it was, so this call has no effect: use the router it returns"
		func(route *routing.Router) *routing.Router { return route.Timeout(time.Nanosecond) },
	},
	{
		func(route *routing.Router) { route.Where("post", routing.Number) }, // want "Where returns a new router and leaves the old one as it was, so this call has no effect: use the router it returns"
		func(route *routing.Router) *routing.Router { return route.Where("post", routing.Number) },
	},
	{
		func(route *routing.Router) { route.WithHead(head.Head{Robots: "noindex"}) }, // want "WithHead returns a new router and leaves the old one as it was, so this call has no effect: use the router it returns"
		func(route *routing.Router) *routing.Router { return route.WithHead(head.Head{Robots: "noindex"}) },
	},
	{
		func(route *routing.Router) { route.Without(Stamp{}) }, // want "Without returns a new router and leaves the old one as it was, so this call has no effect: use the router it returns"
		func(route *routing.Router) *routing.Router { return route.Without(Stamp{}) },
	},
}

// App is a type of the program that has the router's methods.
type App struct{ *routing.Router }

// Forms are the statements that drop a result, and the ways to name the
// method.
var Forms = []Case[*routing.Router]{
	{
		func(route *routing.Router) { _ = route.Prefix("/admin") }, // want "Prefix returns a new router and leaves the old one as it was, so this call has no effect: use the router it returns"
		func(route *routing.Router) *routing.Router { return route.Prefix("/admin") },
	},
	{
		func(route *routing.Router) { go route.Prefix("/admin") }, // want "Prefix returns a new router and leaves the old one as it was, so this call has no effect: use the router it returns"
		func(route *routing.Router) *routing.Router { return route.Prefix("/admin") },
	},
	{
		func(route *routing.Router) { defer route.Prefix("/admin") }, // want "Prefix returns a new router and leaves the old one as it was, so this call has no effect: use the router it returns"
		func(route *routing.Router) *routing.Router { return route.Prefix("/admin") },
	},
	{
		func(route *routing.Router) { (route.Prefix("/admin")) }, // want "Prefix returns a new router and leaves the old one as it was, so this call has no effect: use the router it returns"
		func(route *routing.Router) *routing.Router { return route.Prefix("/admin") },
	},
	{
		func(route *routing.Router) {
			kept, _ := route, route.Prefix("/admin") // want "Prefix returns a new router and leaves the old one as it was, so this call has no effect: use the router it returns"
			kept.Group(func(*routing.Router) {})
		},
		func(route *routing.Router) *routing.Router {
			_, kept := route, route.Prefix("/admin")
			return kept
		},
	},
	// The call before the last one isn't dropped, but the last one is.
	{
		func(route *routing.Router) {
			route. // want "Middleware returns a new router and leaves the old one as it was, so this call has no effect: use the router it returns"
				Prefix("/admin").
				Middleware(Ran{})
		},
		func(route *routing.Router) *routing.Router { return route.Prefix("/admin").Middleware(Ran{}) },
	},
	{
		func(route *routing.Router) { (*routing.Router).Prefix(route, "/admin") }, // want "Prefix returns a new router and leaves the old one as it was, so this call has no effect: use the router it returns"
		func(route *routing.Router) *routing.Router { return (*routing.Router).Prefix(route, "/admin") },
	},
	{
		func(route *routing.Router) { route = route.Prefix("/admin") }, // want "this call of Prefix has no effect, since nothing uses the new router that it gives route"
		func(route *routing.Router) *routing.Router {
			route = route.Prefix("/admin")
			return route
		},
	},
	// These make a value, and nothing uses it.
	{
		func(*routing.Router) { routing.New() }, // want "New only returns a new router, so this call has no effect: use the router it returns"
		func(*routing.Router) *routing.Router { return routing.New() },
	},
	{
		func(route *routing.Router) { App{route}.Prefix("/admin") }, // want "Prefix returns a new router and leaves the old one as it was, so this call has no effect: use the router it returns"
		func(route *routing.Router) *routing.Router { return App{route}.Prefix("/admin") },
	},
}

// Routes are the methods of a route, which change it in place, so nothing
// has to use the route they return.
var Routes = []Case[*routing.Route]{
	{
		func(route *routing.Route) { route.Limits(web.Limits{Fields: 7}) },
		func(route *routing.Route) *routing.Route { return route.Limits(web.Limits{Fields: 7}) },
	},
	{
		func(route *routing.Route) { route.Middleware(Ran{}) },
		func(route *routing.Route) *routing.Route { return route.Middleware(Ran{}) },
	},
	{
		func(route *routing.Route) { route.Name("other") },
		func(route *routing.Route) *routing.Route { return route.Name("other") },
	},
	{
		func(route *routing.Route) { route.Precognitive() },
		func(route *routing.Route) *routing.Route { return route.Precognitive() },
	},
	{
		func(route *routing.Route) { route.Timeout(time.Nanosecond) },
		func(route *routing.Route) *routing.Route { return route.Timeout(time.Nanosecond) },
	},
	{
		func(route *routing.Route) { route.Where("post", routing.Number) },
		func(route *routing.Route) *routing.Route { return route.Where("post", routing.Number) },
	},
	{
		func(route *routing.Route) { route.WithHead(head.Head{Robots: "noindex"}) },
		func(route *routing.Route) *routing.Route { return route.WithHead(head.Head{Robots: "noindex"}) },
	},
	{
		func(route *routing.Route) { route.Without(Stamp{}) },
		func(route *routing.Route) *routing.Route { return route.Without(Stamp{}) },
	},
}

// Throttles are the methods of a throttle.
var Throttles = []Case[middleware.Throttle]{
	{
		func(m middleware.Throttle) { m.WithBucket("exports") }, // want "WithBucket returns a new throttle and leaves the old one as it was, so this call has no effect: use the throttle it returns"
		func(m middleware.Throttle) middleware.Throttle { return m.WithBucket("exports") },
	},
	{
		func(m middleware.Throttle) { m.WithKey("team:9") }, // want "WithKey returns a new throttle and leaves the old one as it was, so this call has no effect: use the throttle it returns"
		func(m middleware.Throttle) middleware.Throttle { return m.WithKey("team:9") },
	},
	{
		func(m middleware.Throttle) { m.WithLimits(rate.PerHour(1)) }, // want "WithLimits returns a new throttle and leaves the old one as it was, so this call has no effect: use the throttle it returns"
		func(m middleware.Throttle) middleware.Throttle { return m.WithLimits(rate.PerHour(1)) },
	},
	{
		func(m middleware.Throttle) { m.Globally() }, // want "Globally returns a new throttle and leaves the old one as it was, so this call has no effect: use the throttle it returns"
		func(m middleware.Throttle) middleware.Throttle { return m.Globally() },
	},
}

// Team is what the feature Beta is for.
type Team struct{ ID int }

// FeatureScope names the team.
func (team Team) FeatureScope() string { return feature.KeyOf("Team", team.ID) }

// Beta is on for every team, and Closed is off.
var (
	Beta   = feature.Define("beta", func(context.Context, Team) (bool, error) { return true, nil })
	Closed = feature.Define("closed", func(context.Context, feature.Global) (bool, error) { return false, nil })
)

func team(*web.Request) (Team, error) { return Team{1}, nil }

func upgrade(*web.Request) *web.Response { return web.Text("upgrade") }

// Scoped is the method that says which team a feature is checked for.
var Scoped = []Case[middleware.FeatureRequirement[Team, bool]]{
	{
		func(m middleware.FeatureRequirement[Team, bool]) { m.For(team) }, // want "For returns a new requirement and leaves the old one as it was, so this call has no effect: use the requirement it returns"
		func(m middleware.FeatureRequirement[Team, bool]) middleware.FeatureRequirement[Team, bool] {
			return m.For(team)
		},
	},
}

// Fallbacks is the method that says what answers when a feature is off.
var Fallbacks = []Case[middleware.FeatureRequirement[feature.Global, bool]]{
	{
		func(m middleware.FeatureRequirement[feature.Global, bool]) { m.Otherwise(upgrade) }, // want "Otherwise returns a new requirement and leaves the old one as it was, so this call has no effect: use the requirement it returns"
		func(m middleware.FeatureRequirement[feature.Global, bool]) middleware.FeatureRequirement[feature.Global, bool] {
			return m.Otherwise(upgrade)
		},
	},
}

var errLate = errors.New("late")

// Handlers are the methods that wrap a handler.
var Handlers = []Case[web.Handler]{
	{
		func(h web.Handler) { h.Through(Ran{}) }, // want "Through returns a new handler and leaves the old one as it was, so this call has no effect: use the handler it returns"
		func(h web.Handler) web.Handler { return h.Through(Ran{}) },
	},
	{
		func(h web.Handler) { h.Within(time.Nanosecond, errLate) }, // want "Within returns a new handler and leaves the old one as it was, so this call has no effect: use the handler it returns"
		func(h web.Handler) web.Handler { return h.Within(time.Nanosecond, errLate) },
	},
}

// LogHandlers is the function that wraps a log's handler.
var LogHandlers = []Case[slog.Handler]{
	{
		func(h slog.Handler) { web.LogHandler(h) }, // want "LogHandler returns a new handler and leaves the old one as it was, so this call has no effect: use the handler it returns"
		func(h slog.Handler) slog.Handler { return web.LogHandler(h) },
	},
}

var other = &http.Request{Method: http.MethodPost, URL: &url.URL{Path: "/other"}}

// Requests are what gives a request with a value or another *http.Request.
var Requests = []Case[*web.Request]{
	{
		func(r *web.Request) { view.Share(r, "team", "Acme") }, // want "Share returns a new request and leaves the old one as it was, so this call has no effect: use the request it returns"
		func(r *web.Request) *web.Request { return view.Share(r, "team", "Acme") },
	},
	{
		func(r *web.Request) { r.WithHTTP(other) }, // want "WithHTTP returns a new request and leaves the old one as it was, so this call has no effect: use the request it returns"
		func(r *web.Request) *web.Request { return r.WithHTTP(other) },
	},
	{
		func(r *web.Request) { r.WithContext(log.With(r, "tenant", "acme")) }, // want "WithContext returns a new request and leaves the old one as it was, so this call has no effect: use the request it returns"
		func(r *web.Request) *web.Request { return r.WithContext(log.With(r, "tenant", "acme")) },
	},
}

// Into is what a captured request is recorded in.
var Into *web.Captured

// Captures is the function that asks for a record of a request.
var Captures = []Case[*http.Request]{
	{
		func(r *http.Request) { web.Capture(r, Into) }, // want "Capture returns a new request and leaves the old one as it was, so this call has no effect: use the request it returns"
		func(r *http.Request) *http.Request { return web.Capture(r, Into) },
	},
}

// Responses are methods of a response, which change it in place.
var Responses = []Case[*web.Response]{
	{
		func(res *web.Response) { res.WithHeader("X-Ran", "yes") },
		func(res *web.Response) *web.Response { return res.WithHeader("X-Ran", "yes") },
	},
	{
		func(res *web.Response) { res.WithStatus(http.StatusAccepted) },
		func(res *web.Response) *web.Response { return res.WithStatus(http.StatusAccepted) },
	},
}
