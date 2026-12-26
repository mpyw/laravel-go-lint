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
		m.Web.Append(middleware.EncryptCookies{Except: []string{"theme"}}) // want `^this Except has no effect, since the default middleware\.EncryptCookies still runs: pass your middleware\.EncryptCookies to m\.Replace$`
		m.Web.Append(middleware.ValidateCSRFToken{Except: []string{"a"}})  // want `^this Except has no effect, since the default middleware\.ValidateCSRFToken still runs: put all settings in one middleware\.ValidateCSRFToken, and pass it to m\.Replace$`
		m.Web.Append(middleware.ValidateCSRFToken{Except: []string{"b"}})
		m.Web.Append(middleware.ValidateCSRFToken{AllowSameSite: true})
	}}
}
