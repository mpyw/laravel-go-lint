// Command assigned gives the options their function after it makes them.
package main

import (
	"go.laravel.com"
	"go.laravel.com/config"
	"go.laravel.com/middleware"
)

func main() {
	var options laravel.Options
	options.Middleware = func(m *laravel.Middleware, _ *config.Config) {
		m.Web.Append(middleware.EncryptCookies{Except: []string{"theme"}}) // want `this Except has no effect, since the default middleware\.EncryptCookies still runs: pass your middleware\.EncryptCookies to m\.Replace`
	}
	_ = options.Env
}
