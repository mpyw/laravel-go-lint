// Package stacks holds the cases of two auth.Session middleware in one stack. The oracle
// runs an application with each.
package stacks

import (
	"go.laravel.com"
	"go.laravel.com/auth"
	"go.laravel.com/config"
	"go.laravel.com/middleware"
	"go.laravel.com/routing"
	"go.laravel.com/web"

	"example.com/app/auth/guards/people"
)

type (
	users  = auth.Session[people.User]
	admins = auth.Session[people.Admin]
)

// Middleware are the cases, each of which logs in a people.Admin where it has a report.
var Middleware = []func(m *laravel.Middleware, cfg *config.Config){
	func(m *laravel.Middleware, _ *config.Config) {
		m.Web.Append(users{}, admins{}) // want `auth\.Session\[people\.User\] logs no one in on m\.Web, since auth\.Session\[people\.Admin\] runs after it and takes its place: keep one of them`
	},
	func(m *laravel.Middleware, _ *config.Config) {
		m.Web.Append(&users{}) // want `auth\.Session\[people\.User\] logs no one in on m\.Web, since auth\.Session\[people\.Admin\] runs after it and takes its place: keep one of them`
		m.Web.Append(admins{})
	},
}

// Clean are the cases that keep one guard in each stack, or aren't certain.
var Clean = []func(m *laravel.Middleware, cfg *config.Config){
	func(m *laravel.Middleware, _ *config.Config) {
		m.Web.Append(users{}, users{Username: "email"})
	},
	func(m *laravel.Middleware, _ *config.Config) {
		m.Web.Append(users{})
		m.API.Append(admins{})
	},
	func(m *laravel.Middleware, cfg *config.Config) {
		if cfg.App.Debug {
			m.Web.Append(admins{})
		} else {
			m.Web.Append(users{})
		}
	},
	func(m *laravel.Middleware, _ *config.Config) {
		m.Web.Append(admins{})
		m.Web.Remove(admins{})
		m.Web.Append(users{})
	},
	func(m *laravel.Middleware, _ *config.Config) {
		guards := []web.Middleware{admins{}, users{}}
		m.Web.Append(guards...)
	},
}

// Unsure has guards that may not both be in a stack, or whose order the analyzer doesn't
// follow: one that is prepended runs before the session starts.
var Unsure = []func(m *laravel.Middleware, cfg *config.Config){
	func(m *laravel.Middleware, cfg *config.Config) {
		m.Web.Append(users{})
		if !cfg.App.Debug {
			return
		}
		m.Web.Append(admins{})
	},
	func(m *laravel.Middleware, _ *config.Config) {
		m.Web.Append(users{})
		m.Web = web.Stack{middleware.StartSession{}}
		m.Web.Append(admins{})
	},
	func(m *laravel.Middleware, _ *config.Config) {
		m.Web.Append(users{})
		m.Web.Prepend(admins{})
	},
}

// Routes gives each route its own guards.
func Routes(route *routing.Router, handler func(*web.Request) *web.Response) {
	route.Middleware(users{}, admins{}).Get("/both", handler) // want `auth\.Session\[people\.User\] logs no one in on this route, since auth\.Session\[people\.Admin\] runs after it and takes its place: keep one of them`
	route.Middleware(admins{}).Get("/admin", handler)
}
