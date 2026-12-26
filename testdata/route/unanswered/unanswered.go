// Package unanswered holds the routes that boot and answer nothing: a
// constraint that accepts no value, and a second fallback for the same paths.
// The oracle sends each case of Cases a request.
package unanswered

import (
	"net/http"

	"go.laravel.com/routing"
	"go.laravel.com/web"
)

func ok(*web.Request) *web.Response { return web.NoContent() }

// created and accepted tell which fallback answered.
func created(*web.Request) *web.Response { return web.NoContent().WithStatus(http.StatusCreated) }

func accepted(*web.Request) *web.Response { return web.NoContent().WithStatus(http.StatusAccepted) }

// A Case registers routes, and is sent a GET of URL, which gets Status.
type Case struct {
	Routes func(route *routing.Router)
	URL    string
	Status int
}

// Cases are the cases that the oracle runs.
var Cases = []Case{
	{func(route *routing.Router) {
		route.Get("/posts/{post}", ok).Where("post", routing.In()) // want `a route with this constraint answers no request that has the parameter, since routing\.In is given no values: give it the values that it accepts`
	}, "/posts/news", 404},
	{func(route *routing.Router) {
		scoped := route.Where("post", routing.In()) // want `a route with this constraint answers no request that has the parameter, since routing\.In is given no values: give it the values that it accepts`
		scoped.Get("/posts/{post}", ok)
	}, "/posts/news", 404},
	// The router goes on to the fallback.
	{func(route *routing.Router) {
		route.Get("/posts/{post}", ok).Where("post", routing.In()) // want `a route with this constraint answers no request that has the parameter, since routing\.In is given no values: give it the values that it accepts`
		route.Fallback(accepted)
	}, "/posts/news", 202},
	{func(route *routing.Router) {
		route.Get("/posts/{post}", ok).Where("post", routing.In("news"))
	}, "/posts/news", 204},
	{func(route *routing.Router) {
		route.Fallback(created)
		route.Fallback(accepted) // want `this fallback never answers, since the router has one for the same paths before it: keep one of the two`
	}, "/nowhere", 201},
	// The first fallback of a prefix is the only one, also for what it refuses.
	{func(route *routing.Router) {
		route.Fallback(created).Where("fallback", routing.In("about"))
		route.Fallback(accepted) // want `this fallback never answers, since the router has one for the same paths before it: keep one of the two`
	}, "/nowhere", 404},
	{func(route *routing.Router) {
		route.Prefix("/admin").Fallback(created)
		route.Group(func(route *routing.Router) {
			route.Prefix("admin/").Fallback(accepted).Name("admin.missing") // want `this fallback never answers, since the router has one for the same paths before it: keep one of the two`
		})
	}, "/admin/nowhere", 201},
	{func(route *routing.Router) {
		route.Fallback(created)
		route.Prefix("/admin").Fallback(accepted)
	}, "/admin/nowhere", 202},
	{func(route *routing.Router) {
		route.Domain("admin.test").Fallback(created)
		route.Fallback(accepted)
	}, "/nowhere", 202},
}
