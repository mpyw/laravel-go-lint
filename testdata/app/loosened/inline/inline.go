// Command inline gives the options of an application itself.
package main

import (
	"go.laravel.com"
	"go.laravel.com/config"
	"go.laravel.com/middleware"
	"go.laravel.com/web"
)

func main() {
	_ = laravel.Options{Middleware: func(m *laravel.Middleware, _ *config.Config) {
		m.Web.Append(web.MiddlewareFunc(func(r *web.Request, next web.Next) *web.Response { return next(r) }))
		m.Web.Append(middleware.EncryptCookies{Except: []string{"theme"}}) // want `^the Except of this middleware\.EncryptCookies has no effect, since the default one still runs without it: give it to m\.Replace instead$`
		m.Web.Append(middleware.ValidateCSRFToken{Except: []string{"a"}})  // want `^the Except of this middleware\.ValidateCSRFToken has no effect, since the default one still runs without it: join its settings with those of the others after it in a single middleware\.ValidateCSRFToken, and give that to m\.Replace instead$`
		m.Web.Append(middleware.ValidateCSRFToken{Except: []string{"b"}})
		m.Web.Append(middleware.ValidateCSRFToken{AllowSameSite: true})
	}}
}
