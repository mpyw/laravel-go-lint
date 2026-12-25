// Package beside is the cases of a middleware that an application adds to loosen a default
// one.
package beside

import (
	"go.laravel.com"
	"go.laravel.com/config"
	"go.laravel.com/middleware"
	"go.laravel.com/web"
)

// A Case changes an application's middleware.
type Case = func(m *laravel.Middleware, cfg *config.Config)

var webhooks = []string{"webhooks/*"}

// Cases are the options whose middleware loosens nothing. Each has a want.
var Cases = []laravel.Options{
	{Middleware: func(m *laravel.Middleware, _ *config.Config) {
		m.Web.Append(middleware.ValidateCSRFToken{Except: webhooks}) // want `^the Except of this middleware\.ValidateCSRFToken has no effect, since the default one still runs without it: give it to m\.Replace instead$`
	}},
	{Middleware: func(m *laravel.Middleware, _ *config.Config) {
		m.Web.Append(&middleware.ValidateCSRFToken{AllowSameSite: true}) // want `^the AllowSameSite of this middleware\.ValidateCSRFToken has no effect, `
	}},
	{Middleware: func(m *laravel.Middleware, _ *config.Config) {
		m.Web.Append(middleware.ValidateCSRFToken{AllowSameSite: true, Except: webhooks}) // want `^the Except and AllowSameSite of this middleware\.ValidateCSRFToken have no effect, `
	}},
	{Middleware: func(app *laravel.Middleware, cfg *config.Config) {
		if cfg.App.Debug {
			app.Global.Append(middleware.TrimStrings{Except: []string{"bio"}}) // want `the Except of this middleware\.TrimStrings has no effect, .*give it to app\.Replace instead`
		}
		app.Proxies = []string{"10.0.0.0/8"}
	}},
	{Middleware: named},
}

func named(m *laravel.Middleware, _ *config.Config) {
	m.Remove(middleware.TrustHosts{})
	m.API.Prepend(
		middleware.ConvertEmptyStrings{Except: []string{"note"}}, // want `the Except of this middleware\.ConvertEmptyStrings has no effect`
		web.MiddlewareFunc(func(r *web.Request, next web.Next) *web.Response { return next(r) }),
	)
}

// Assigned is given its function after it is made.
func Assigned() laravel.Options {
	var options laravel.Options
	options.Middleware = func(m *laravel.Middleware, _ *config.Config) {
		m.Web.Append(middleware.EncryptCookies{Except: []string{"theme"}}) // want `the Except of this middleware\.EncryptCookies has no effect`
	}

	return options
}

// Fixed are Cases, and then Assigned, as their reports say.
var Fixed = []laravel.Options{
	{Middleware: func(m *laravel.Middleware, _ *config.Config) {
		m.Replace(middleware.ValidateCSRFToken{Except: webhooks})
	}},
	{Middleware: func(m *laravel.Middleware, _ *config.Config) {
		m.Replace(&middleware.ValidateCSRFToken{AllowSameSite: true})
	}},
	{Middleware: func(m *laravel.Middleware, _ *config.Config) {
		m.Replace(middleware.ValidateCSRFToken{AllowSameSite: true, Except: webhooks})
	}},
	{Middleware: func(app *laravel.Middleware, cfg *config.Config) {
		if cfg.App.Debug {
			app.Replace(middleware.TrimStrings{Except: []string{"bio"}})
		}
	}},
	{Middleware: func(m *laravel.Middleware, _ *config.Config) {
		m.Replace(middleware.ConvertEmptyStrings{Except: []string{"note"}})
	}},
	{Middleware: func(m *laravel.Middleware, _ *config.Config) {
		m.Replace(middleware.EncryptCookies{Except: []string{"theme"}})
	}},
}

var trim = middleware.TrimStrings{Except: []string{"bio"}}

var unread = map[string]int{"Middleware": 1}

var held Case

// Silent are the options that add what may work, or that the analyzer can't decide.
var Silent = []laravel.Options{
	// The default one is replaced.
	{Middleware: func(m *laravel.Middleware, _ *config.Config) {
		m.Replace(middleware.ValidateCSRFToken{Except: webhooks})
	}},
	// Stricter, or no default on the stack.
	{Middleware: func(m *laravel.Middleware, _ *config.Config) {
		m.Web.Append(middleware.ValidateCSRFToken{Except: webhooks, OriginOnly: true})
		m.Web.Append(middleware.ValidateCSRFToken{})
		m.Web.Append(middleware.ValidateCSRFToken{Except: nil, AllowSameSite: false})
		m.Web.Append(middleware.TrimStrings{Except: []string{}})
		m.API.Append(middleware.ValidateCSRFToken{Except: webhooks})
		m.API.Append(middleware.EncryptCookies{Except: webhooks})
		m.Global.Append(middleware.EncryptCookies{Except: webhooks})
		m.Reverb.Append(middleware.TrimStrings{Except: webhooks})
		m.Global.Append(middleware.TrustHosts{})
		m.Web.Append(trim)
	}},
	{Middleware: func(m *laravel.Middleware, cfg *config.Config) {
		m.Web.Append(middleware.ValidateCSRFToken{AllowSameSite: cfg.App.Debug})
	}},
	{Middleware: func(_ *laravel.Middleware, _ *config.Config) {}},
	{Middleware: func(m *laravel.Middleware, _ *config.Config) {
		m.Web.Append(middleware.ValidateCSRFToken{Except: webhooks})
		configure(m)
	}},
	{Middleware: func(m *laravel.Middleware, _ *config.Config) {
		m.Web.Append(middleware.ValidateCSRFToken{Except: webhooks})
		stack := &m.Web
		_ = stack
	}},
	{Middleware: held},
	{Middleware: func(*laravel.Middleware, *config.Config) {}},
	{Middleware: func(m *laravel.Middleware, _ *config.Config) {
		m.Global.Append(middleware.TrimStrings{[]string{"bio"}})
	}},
}

func configure(*laravel.Middleware) {}

// A helper isn't given as the option, so what calls it may remove the default one.
func helper(m *laravel.Middleware, _ *config.Config) {
	m.Web.Append(middleware.ValidateCSRFToken{Except: webhooks})
}

var _ = helper
