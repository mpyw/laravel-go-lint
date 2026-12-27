// Command undecided is an application whose configuration may let API routes use the session.
package main

import (
	"go.laravel.com"
	"go.laravel.com/config"
	"go.laravel.com/middleware"
)

func main() {
	_ = laravel.Options{Middleware: func(m *laravel.Middleware, c *config.Config) {
		m.StatefulAPI = false
		if !c.App.Debug {
			m.StatefulAPI = !c.App.Debug
		}
		m.Web.Append(middleware.ValidateCSRFToken{Except: []string{"api/hooks/*"}})
	}}
}
