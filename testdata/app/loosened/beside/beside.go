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

// Cases are the options whose middleware loosens nothing. The command loosens has a report
// on each.
var Cases = []laravel.Options{
	{Middleware: func(m *laravel.Middleware, _ *config.Config) {
		m.Web.Append(middleware.ValidateCSRFToken{Except: webhooks})
	}},
	{Middleware: func(m *laravel.Middleware, _ *config.Config) {
		m.Web.Append(&middleware.ValidateCSRFToken{AllowSameSite: true})
	}},
	{Middleware: func(m *laravel.Middleware, _ *config.Config) {
		m.Web.Append(middleware.ValidateCSRFToken{AllowSameSite: true, Except: webhooks})
	}},
	{Middleware: func(app *laravel.Middleware, cfg *config.Config) {
		if cfg.App.Debug {
			app.Global.Append(middleware.TrimStrings{Except: []string{"bio"}})
		}
		app.TrustedProxies = []string{"10.0.0.0/8"}
	}},
	{Middleware: named},
	// With a Replace for each, only the last one stays.
	{Middleware: func(m *laravel.Middleware, _ *config.Config) {
		m.Web.Append(middleware.ValidateCSRFToken{Except: webhooks}, middleware.ValidateCSRFToken{Except: []string{"hooks/*"}})
	}},
}

func named(m *laravel.Middleware, _ *config.Config) {
	m.Remove(middleware.TrustHosts{})
	m.API.Prepend(
		middleware.ConvertEmptyStrings{Except: []string{"note"}},
		web.MiddlewareFunc(func(r *web.Request, next web.Next) *web.Response { return next(r) }),
	)
}

// Fixed are Cases as their reports say.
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
		m.Replace(middleware.ValidateCSRFToken{Except: []string{"webhooks/*", "hooks/*"}})
	}},
}

var trim = middleware.TrimStrings{Except: []string{"bio"}}

var unread = map[string]int{"Middleware": 1}

var held Case

var list []web.Middleware

// Silent are the options that add what may work, or that the analyzer can't decide.
var Silent = []laravel.Options{
	// The default one is replaced.
	{Middleware: func(m *laravel.Middleware, _ *config.Config) {
		m.Replace(middleware.ValidateCSRFToken{Except: webhooks})
	}},
	// Stricter, or no default on the stack.
	{Middleware: func(m *laravel.Middleware, _ *config.Config) {
		m.Web.Append(middleware.ValidateCSRFToken{Except: webhooks, OriginOnly: true})
	}},
	{Middleware: func(m *laravel.Middleware, _ *config.Config) { m.Web.Append(middleware.ValidateCSRFToken{}) }},
	{Middleware: func(m *laravel.Middleware, _ *config.Config) { m.Web.Append(middleware.ValidateCSRFToken{Except: nil}) }},
	{Middleware: func(m *laravel.Middleware, _ *config.Config) {
		m.Web.Append(middleware.ValidateCSRFToken{AllowSameSite: false})
	}},
	{Middleware: func(m *laravel.Middleware, _ *config.Config) {
		m.Web.Append(middleware.TrimStrings{Except: []string{}})
	}},
	{Middleware: func(m *laravel.Middleware, _ *config.Config) {
		m.API.Append(middleware.ValidateCSRFToken{Except: webhooks})
	}},
	{Middleware: func(m *laravel.Middleware, _ *config.Config) {
		m.API.Append(middleware.EncryptCookies{Except: webhooks})
	}},
	{Middleware: func(m *laravel.Middleware, _ *config.Config) {
		m.Global.Append(middleware.EncryptCookies{Except: webhooks})
	}},
	{Middleware: func(m *laravel.Middleware, _ *config.Config) {
		m.Reverb.Append(middleware.TrimStrings{Except: webhooks})
	}},
	{Middleware: func(m *laravel.Middleware, _ *config.Config) { m.Global.Append(middleware.TrustHosts{}) }},
	{Middleware: func(m *laravel.Middleware, _ *config.Config) { m.Web.Append(trim) }},
	// The default one is taken out.
	{Middleware: func(m *laravel.Middleware, _ *config.Config) {
		m.Web.Remove(middleware.ValidateCSRFToken{})
		m.Web.Append(middleware.ValidateCSRFToken{Except: webhooks})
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
	// One Replace for both would be too loose where only one of them runs, or would take the
	// stricter one out.
	{Middleware: func(m *laravel.Middleware, cfg *config.Config) {
		if cfg.App.Debug {
			m.Web.Append(middleware.ValidateCSRFToken{Except: []string{"*"}})
		} else {
			m.Web.Append(middleware.ValidateCSRFToken{Except: webhooks})
		}
	}},
	{Middleware: func(m *laravel.Middleware, _ *config.Config) {
		m.Web.Append(middleware.TrimStrings{Except: []string{"bio"}})
		m.API.Append(middleware.TrimStrings{Except: []string{"note"}})
	}},
	{Middleware: func(m *laravel.Middleware, _ *config.Config) {
		m.Web.Append(middleware.ValidateCSRFToken{Except: webhooks}, middleware.ValidateCSRFToken{OriginOnly: true})
	}},
	{Middleware: func(m *laravel.Middleware, cfg *config.Config) {
		switch {
		case cfg.App.Debug:
			m.Web.Append(middleware.ValidateCSRFToken{Except: webhooks})
		default:
			m.Web.Append(middleware.ValidateCSRFToken{AllowSameSite: true})
		}
	}},
	{Middleware: func(m *laravel.Middleware, _ *config.Config) {
		m.Web.Append(middleware.ValidateCSRFToken{Except: webhooks})
		m.Web.Append(list...)
	}},
	{Middleware: func(m *laravel.Middleware, _ *config.Config) {
		m.Web.Append(middleware.ValidateCSRFToken{Except: webhooks})
		m.Remove(list...)
	}},
	{Middleware: func(*laravel.Middleware, *config.Config) {}},
	{Middleware: func(m *laravel.Middleware, _ *config.Config) {
		m.Global.Append(middleware.TrimStrings{[]string{"bio"}})
	}},
	// Of a Replace for each run of the code, only the last stays.
	{Middleware: func(m *laravel.Middleware, _ *config.Config) {
		for _, path := range webhooks {
			m.Web.Append(middleware.ValidateCSRFToken{Except: []string{path}})
		}
	}},
	{Middleware: func(m *laravel.Middleware, _ *config.Config) {
		for i := 0; i < len(webhooks); i++ {
			m.Web.Append(middleware.ValidateCSRFToken{Except: webhooks[i:]})
		}
	}},
	{Middleware: func(m *laravel.Middleware, _ *config.Config) {
		leave := func(path string) { m.Web.Append(middleware.ValidateCSRFToken{Except: []string{path}}) }
		leave("webhooks/*")
		leave("hooks/*")
	}},
}

func configure(*laravel.Middleware) {}
