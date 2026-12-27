// Command untrustedcommand gives the options of an application itself.
package main

import (
	"go.laravel.com"
	"go.laravel.com/auth"
	"go.laravel.com/config"
)

type user struct{ ID int64 }

func (user) AuthIdentifier() string    { return "1" }
func (user) AuthPassword() string      { return "" }
func (user) AuthRememberToken() string { return "" }

func main() {
	laravel.Run(laravel.Options{Middleware: func(m *laravel.Middleware, _ *config.Config) {
		m.Web.Append(auth.Session[user]{})
		m.Tokens = true
		m.TokenPrefix = "app:"                          // want `a token prefix may contain only ASCII letters, digits, and -\._~\+/$`
		m.TrustedProxies = []string{"load-balancer"}    // want `"load-balancer" isn't an IP address or network, such as 10\.0\.0\.0/8$`
		m.TrustedHeaders = []string{"X-Forwarded-Hots"} // want `"X-Forwarded-Hots" isn't a forwarded header: use Forwarded, X-Forwarded-For, X-Forwarded-Host, X-Forwarded-Port, X-Forwarded-Prefix, X-Forwarded-Proto$`
	}})
}
