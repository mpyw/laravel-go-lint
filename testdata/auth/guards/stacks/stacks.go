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

// Middleware are the options of the cases, each of which logs in a people.Admin where it has a report.
var Middleware = []laravel.Options{
	{Middleware: func(m *laravel.Middleware, _ *config.Config) {
		m.Web.Append(users{}, admins{}) // want `auth\.Session\[people\.User\] logs no one in on m\.Web, since the auth\.Session\[people\.Admin\] after it replaces it: keep one of them`
	}},
	{Middleware: func(m *laravel.Middleware, _ *config.Config) {
		m.Web.Append(&users{}) // want `auth\.Session\[people\.User\] logs no one in on m\.Web, since the auth\.Session\[people\.Admin\] after it replaces it: keep one of them`
		m.Web.Append(admins{})
	}},
	{Middleware: func(m *laravel.Middleware, _ *config.Config) {
		m.Replace(middleware.ValidateCSRFToken{Except: []string{"hooks/*"}})
		m.Global.Prepend(middleware.TrimStrings{})
		m.TrustedProxies = []string{"*"}
		m.Web.Append(users{}, users{Username: "email"}, admins{}) // want `auth\.Session\[people\.User\] logs no one in on m\.Web, since the auth\.Session\[people\.Admin\] after it replaces it: keep one of them` `auth\.Session\[people\.User\] logs no one in on m\.Web, since the auth\.Session\[people\.Admin\] after it replaces it: keep one of them`
		m.Web.Append(middleware.TrimStrings{})
	}},
	{Middleware: named},
	{Middleware: named},
	// The boot stops only for an application that sets one of the two to true.
	{Middleware: func(m *laravel.Middleware, cfg *config.Config) {
		m.StatefulAPI = cfg.App.Cloud
		m.Web.Append(users{}, admins{}) // want `auth\.Session\[people\.User\] logs no one in on m\.Web, since the auth\.Session\[people\.Admin\] after it replaces it: keep one of them`
	}},
	{Middleware: func(m *laravel.Middleware, _ *config.Config) {
		m.Tokens = true
		m.Tokens = false
		m.Web.Append(users{}, admins{}) // want `auth\.Session\[people\.User\] logs no one in on m\.Web, since the auth\.Session\[people\.Admin\] after it replaces it: keep one of them`
	}},
}

func named(m *laravel.Middleware, _ *config.Config) {
	m.Web.Append(users{}, admins{}) // want `auth\.Session\[people\.User\] logs no one in on m\.Web, since the auth\.Session\[people\.Admin\] after it replaces it: keep one of them`
}

// Refused are the options that laravel.New refuses for their two guards.
var Refused = []laravel.Options{
	{Middleware: func(m *laravel.Middleware, _ *config.Config) {
		m.Tokens = true
		m.TokenPrefix = "app_"
		m.Web.Append(users{}, admins{}) // want `^API authentication needs a single auth\.Session in the web middleware group(?<hint> \(keep one of them\))$`
	}},
	{Middleware: func(m *laravel.Middleware, _ *config.Config) {
		m.Web.Append(users{}, admins{}) // want `^API authentication needs a single auth\.Session in the web middleware group(?<hint> \(keep one of them\))$`
		(m.StatefulAPI) = true
	}},
}

// Clean are the cases that keep one guard in each stack, or aren't certain.
var Clean = []laravel.Options{
	{Middleware: func(m *laravel.Middleware, _ *config.Config) {
		m.Tokens = true
		m.Web.Append(users{})
	}},
	{Middleware: func(m *laravel.Middleware, _ *config.Config) {
		m.Web.Append(users{}, users{Username: "email"})
	}},
	{Middleware: func(m *laravel.Middleware, _ *config.Config) {
		m.Web.Append(users{})
		m.API.Append(admins{})
	}},
	{Middleware: func(m *laravel.Middleware, cfg *config.Config) {
		if cfg.App.Debug {
			m.Web.Append(admins{})
		} else {
			m.Web.Append(users{})
		}
	}},
	{Middleware: func(m *laravel.Middleware, _ *config.Config) {
		m.Web.Append(admins{})
		m.Web.Remove(admins{})
		m.Web.Append(users{})
	}},
	{Middleware: func(m *laravel.Middleware, _ *config.Config) {
		guards := []web.Middleware{admins{}, users{}}
		m.Web.Append(guards...)
	}},
	{Middleware: func(m *laravel.Middleware, _ *config.Config) {
		m.Web.Append(admins{})
		drop(m)
		m.Web.Append(users{})
	}},
	{Middleware: func(m *laravel.Middleware, _ *config.Config) {
		m.Web.Append(admins{})
		func() { m.Web.Remove(admins{}) }()
		m.Web.Append(users{})
	}},
	{Middleware: func(m *laravel.Middleware, _ *config.Config) {
		m.Web.Append(admins{})
		for _, guard := range []web.Middleware{admins{}} {
			m.Web.Remove(guard)
		}
		m.Web.Append(users{})
	}},
	{Middleware: func(m *laravel.Middleware, _ *config.Config) {
		both(m)
		m.Web.Remove(admins{})
	}},
	{Middleware: func(m *laravel.Middleware, _ *config.Config) {
		defer m.Web.Remove(admins{})
		m.Web.Append(users{}, admins{})
	}},
	{Middleware: func(m *laravel.Middleware, _ *config.Config) {
		stack := &m.Web
		m.Web.Append(admins{}, users{})
		stack.Remove(admins{})
	}},
	{Middleware: func(m *laravel.Middleware, _ *config.Config) {
		remove := m.Web.Remove
		m.Web.Append(users{}, admins{})
		remove(admins{})
	}},
}

func drop(m *laravel.Middleware) { m.Web.Remove(admins{}) }

// both is given the middleware by a case that takes one of the two out again.
func both(m *laravel.Middleware) { m.Web.Append(users{}, admins{}) }

// Unsure has guards that may not both be in a stack, or whose order the analyzer doesn't
// follow: one that is prepended runs before the session starts.
var Unsure = []laravel.Options{
	{Middleware: func(m *laravel.Middleware, cfg *config.Config) {
		m.Web.Append(users{})
		if !cfg.App.Debug {
			return
		}
		m.Web.Append(admins{})
	}},
	{Middleware: func(m *laravel.Middleware, _ *config.Config) {
		m.Web.Append(users{})
		m.Web = web.Stack{middleware.StartSession{}}
		m.Web.Append(admins{})
	}},
	{Middleware: func(m *laravel.Middleware, _ *config.Config) {
		m.Web.Append(users{})
		m.Web.Prepend(admins{})
	}},
	{Middleware: func(m *laravel.Middleware, _ *config.Config) {
		// The middleware between the two reads the user of the first.
		m.Web.Append(users{}, web.MiddlewareFunc(greet), admins{})
	}},
	{Middleware: func(m *laravel.Middleware, _ *config.Config) {
		m.Web.Append(users{})
		if m.TrustedProxies == nil {
			goto end
		}
		m.Web.Append(admins{})
	end:
	}},
	{Middleware: guards[people.User, people.Admin]},
	{Middleware: nil},
}

func greet(r *web.Request, next web.Next) *web.Response {
	_ = r.User[people.User]()

	return next(r)
}

func guards[A, B auth.Authenticatable](m *laravel.Middleware, _ *config.Config) {
	m.Web.Append(auth.Session[A]{}, auth.Session[B]{})
}

// Routes gives each route its own guards.
func Routes(route *routing.Router, handler func(*web.Request) *web.Response) {
	route.Middleware(users{}, admins{}).Get("/both", handler) // want `auth\.Session\[people\.User\] logs no one in on this route, since the auth\.Session\[people\.Admin\] after it replaces it: keep one of them`
	route.Middleware(admins{}).Get("/admin", handler)
	route.Get("/one", handler).Middleware(users{}, admins{}) // want `auth\.Session\[people\.User\] logs no one in on this route, since the auth\.Session\[people\.Admin\] after it replaces it: keep one of them`
}
