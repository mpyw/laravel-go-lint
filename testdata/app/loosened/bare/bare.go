// Package bare gives the options of an application, which another may wrap.
package bare

import (
	"go.laravel.com"
	"go.laravel.com/config"
	"go.laravel.com/middleware"
)

// Options add a second middleware.
func Options() laravel.Options {
	return laravel.Options{Middleware: func(m *laravel.Middleware, _ *config.Config) {
		m.Web.Append(middleware.ValidateCSRFToken{Except: []string{"webhooks/*"}})
	}}
}

// Wrap takes the default one out before the function of the options runs.
func Wrap(options laravel.Options) laravel.Options {
	base := options.Middleware
	options.Middleware = func(m *laravel.Middleware, c *config.Config) {
		m.Remove(middleware.ValidateCSRFToken{})
		base(m, c)
	}

	return options
}
