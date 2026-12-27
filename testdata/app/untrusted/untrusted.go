// Package untrusted holds applications whose settings beside the stacks stop the boot.
// untrustedapp is the command that has the reports.
package untrusted

import (
	"go.laravel.com"
	"go.laravel.com/auth"
	"go.laravel.com/config"
	"go.laravel.com/web"
)

// User has tokens.
type User struct{ ID int64 }

func (User) AuthIdentifier() string    { return "1" }
func (User) AuthPassword() string      { return "" }
func (User) AuthRememberToken() string { return "" }

const (
	proxy = "10.0.0"
	mark  = "app|"
)

// Cases are applications that don't start.
var Cases = []laravel.Options{
	{Middleware: func(m *laravel.Middleware, _ *config.Config) {
		m.TrustedProxies = []string{"10.0.0.0/8", " 10.0.0.0/33 "}
	}},
	{Middleware: func(m *laravel.Middleware, _ *config.Config) {
		m.TrustedProxies = []string{"*.example.com"}
	}},
	{Middleware: func(m *laravel.Middleware, _ *config.Config) {
		m.TrustedProxies = ([]string{""})
	}},
	{Middleware: func(app *laravel.Middleware, _ *config.Config) {
		app.TrustedProxies, app.TrustedHeaders = []string{proxy, "*"}, []string{"X-Forwarded-For"}
	}},
	{Middleware: func(m *laravel.Middleware, cfg *config.Config) {
		m.TrustedProxies = []string{"*"}
		if cfg.App.Env != config.Production {
			m.TrustedProxies = []string{"load-balancer"}
		}
	}},
	{Middleware: func(m *laravel.Middleware, _ *config.Config) {
		m.TrustedHeaders = []string{"x-forwarded-for", "X-Real-IP"}
	}},
	{Middleware: func(m *laravel.Middleware, _ *config.Config) {
		m.TrustedHeaders = []string{" X-Forwarded-Protocol"}
	}},
	{Middleware: Tokens},
	{Middleware: func(m *laravel.Middleware, cfg *config.Config) {
		m.Web.Append(auth.Session[User]{}, web.MiddlewareFunc(func(r *web.Request, next web.Next) *web.Response {
			return next(r)
		}))
		m.Tokens = false || true
		switch {
		case cfg.App.Name != "":
			m.TokenPrefix = "app:"
		}
	}},
	{Middleware: func(m *laravel.Middleware, _ *config.Config) {
		m.Tokens, m.TokenPrefix = true, "ünit_"
		m.Web.Append(auth.Session[User]{})
	}},
}

// Tokens is given to the options by its name.
func Tokens(m *laravel.Middleware, _ *config.Config) {
	m.TokenPrefix = mark
	m.Web.Append(auth.Session[User]{})
	m.Tokens = true
}

// Clean are applications that start.
var Clean = []laravel.Options{
	{Middleware: func(m *laravel.Middleware, _ *config.Config) {
		m.TrustedProxies = []string{"10.0.0.0/8", " 192.168.0.1", "fe80::1%eth0", "2001:db8::/32", "* ", "nothing reads this"}
		m.TrustedHeaders = []string{"forwarded", " X-Forwarded-For", "X-Forwarded-Host", "X-Forwarded-Port", "X-Forwarded-Prefix", "x-forwarded-PROTO "}
		m.Tokens, m.TokenPrefix = true, "azAZ09-._~+/"
		m.Web.Append(auth.Session[User]{})
	}},
	{Middleware: func(m *laravel.Middleware, _ *config.Config) {
		m.TrustedHeaders = []string{}
		// Nothing reads it without Tokens.
		m.TokenPrefix = "app:"
	}},
	{Middleware: func(m *laravel.Middleware, _ *config.Config) {
		m.Tokens = false
		m.TokenPrefix = "app:"
	}},
	{Middleware: func(m *laravel.Middleware, cfg *config.Config) {
		m.TokenPrefix = "app:"
		if cfg.App.Env == config.Production {
			m.Tokens = true
		}
	}},
	{Middleware: func(m *laravel.Middleware, cfg *config.Config) {
		m.TokenPrefix = "app:"
		if cfg.App.Env != config.Production {
			return
		}
		m.Tokens = true
	}},
	{Middleware: func(m *laravel.Middleware, cfg *config.Config) {
		m.TokenPrefix = "app:"
		m.Tokens = cfg.App.Env == config.Production
	}},
	{Middleware: func(m *laravel.Middleware, _ *config.Config) {
		m.Tokens = true
		m.TokenPrefix = "app:"
		func() { m.Tokens = false }()
	}},
	{Middleware: func(m *laravel.Middleware, _ *config.Config) {
		// A later write wins.
		m.TrustedProxies = []string{"load-balancer"}
		m.TrustedProxies = []string{"10.0.0.1"}
		m.TrustedHeaders = []string{"X-Real-IP"}
		m.TrustedHeaders[0] = "Forwarded"
	}},
	{Middleware: func(m *laravel.Middleware, _ *config.Config) {
		defer func() { m.TrustedProxies = nil }()
		headers := &m.TrustedHeaders
		m.TrustedProxies = []string{"load-balancer"}
		m.TrustedHeaders = []string{"X-Real-IP"}
		*headers = nil
	}},
	{Middleware: func(m *laravel.Middleware, _ *config.Config) {
		m.TrustedProxies = []string{"load-balancer"}
		reset(m)
	}},
	{Middleware: func(m *laravel.Middleware, _ *config.Config) {
		for i := range 2 {
			if i == 1 {
				m.TrustedProxies = nil

				continue
			}
			m.TrustedProxies = []string{"load-balancer"}
		}
	}},
	{Middleware: func(m *laravel.Middleware, _ *config.Config) {
		done := false
	again:
		if done {
			m.TrustedProxies = nil

			return
		}
		m.TrustedProxies = []string{"load-balancer"}
		done = true
		goto again
	}},
	{Middleware: func(m *laravel.Middleware, _ *config.Config) {
		if behind {
			m.TrustedProxies = []string{"load-balancer"}
		}
	}},
	{},
	{Middleware: func(_ *laravel.Middleware, _ *config.Config) {}},
}

// behind is a setting of the build.
const behind = false

func reset(m *laravel.Middleware) { m.TrustedProxies = nil }

const none = ""

// Unsure are silent, though they don't start: the text isn't constant, or isn't in the
// assignment, or a value before it may be refused first or be a "*".
var Unsure = []laravel.Options{
	{Middleware: func(m *laravel.Middleware, cfg *config.Config) {
		m.TrustedProxies = []string{cfg.App.Name, "load-balancer"}
	}},
	{Middleware: func(m *laravel.Middleware, _ *config.Config) {
		m.TrustedProxies = append(m.TrustedProxies, "load-balancer")
		m.TrustedHeaders = []string{0: "X-Real-IP"}
	}},
	{Middleware: func(m *laravel.Middleware, _ *config.Config) {
		m.TrustedProxies = proxies
		m.TrustedHeaders, _ = headers()
	}},
	{Middleware: func(m *laravel.Middleware, _ *config.Config) {
		// Another build may have a value, and compare it.
		m.TrustedProxies = []string{none}
	}},
	{Middleware: Called},
	{Middleware: func(m *laravel.Middleware, cfg *config.Config) {
		m.TrustedProxies = []string{"load-balancer"}
		var list []string
		list = m.TrustedProxies
		list[0] = cfg.App.Name
	}},
}

var proxies = []string{"load-balancer"}

// Start gives an application the options that another function takes from a variable.
func Start() { laravel.Run(chosen()) }

func chosen() laravel.Options { return Balanced }

// Balanced is what untrustedstart starts.
var Balanced = laravel.Options{Middleware: func(m *laravel.Middleware, _ *config.Config) {
	m.TrustedProxies = []string{"balancer"}
}}

type server struct{}

// options is a method, which a command names by its receiver.
func (server) options() laravel.Options {
	return laravel.Options{Middleware: func(m *laravel.Middleware, _ *config.Config) {
		m.TrustedProxies = []string{"load-balancer"}
	}}
}

var _ = server.options

func headers() ([]string, error) { return []string{"X-Real-IP"}, nil }

// Called runs in another function too, which may change what it sets.
func Called(m *laravel.Middleware, _ *config.Config) {
	m.TrustedProxies = []string{"load-balancer"}
}

// Corrected is that function.
func Corrected(m *laravel.Middleware, cfg *config.Config) {
	Called(m, cfg)
	m.TrustedProxies = nil
}
