package oracle_test

import (
	"fmt"
	"log/slog"
	"net/http/httptest"

	"go.laravel.com"
	"go.laravel.com/auth"
	"go.laravel.com/config"
	"go.laravel.com/crypt"
	"go.laravel.com/db"
	"go.laravel.com/db/sqlite"
	"go.laravel.com/routing"
	"go.laravel.com/web"

	"example.com/app/auth/column"
)

// authArea is the cases of go.laravel.com/auth's ModelUsers, whose
// FindForLogin panics in the model package's words. column.Unsure isn't
// here: the analyzer is silent on it, and the framework panics on most.
var authArea = area{
	groups: map[string][]func(){
		"auth/column.Logins":    column.Logins,
		"auth/column.Providers": logins(column.Providers),
	},
	origins: map[string][]any{"auth/column.Providers": origins(column.Providers)},
	use:     column.Use,
	outcome: panicOutcome,
}

func origins(providers []func() laravel.UserProvider) []any {
	out := make([]any, len(providers))
	for i, provider := range providers {
		out[i] = provider
	}

	return out
}

// logins gives, for each provider, a case that builds an application with
// it and checks a login in a request, which panics as the framework does.
func logins(providers []func() laravel.UserProvider) []func() {
	out := make([]func(), len(providers))
	for i, provider := range providers {
		out[i] = func() { login(provider()) }
	}

	return out
}

// appConfig configures an application that keeps everything in memory.
func appConfig() *config.Config {
	return config.FromEnv(config.NewEnv(map[string]string{
		"APP_ENV":        string(config.Testing),
		"APP_KEY":        crypt.GenerateKey(crypt.AES256CBC),
		"CACHE_STORE":    "memory",
		"DATABASE_URL":   "sqlite::memory:",
		"FEATURE_STORE":  "memory",
		"SESSION_DRIVER": "memory",
	}))
}

// login checks a login through an application with provider, and panics
// with what the framework panics with. The application recovers a panic of
// a route, so the route keeps it. When the login isn't reached, login
// panics in the model package's prefix, which fails any case.
func login(provider laravel.UserProvider) {
	reached := false
	var panicked any
	app, err := laravel.New(laravel.Options{
		Config:  appConfig(),
		Drivers: []db.Driver{sqlite.Driver},
		Logger:  slog.New(slog.DiscardHandler),
		Users:   []laravel.UserProvider{provider},
		Routes: laravel.Routes{Web: func(route *routing.Router, _ *config.Config) {
			route.Get("/login", func(r *web.Request) *web.Response {
				defer func() { panicked = recover() }()
				reached = true
				_, err := auth.Validate[column.Member](r, "a", "secret")

				return web.Text(fmt.Sprint(err))
			})
		}},
	})
	if err != nil {
		panic(fmt.Sprintf("model: the oracle can't build an application: %v", err))
	}
	defer func() { _ = app.Close() }()
	response := httptest.NewRecorder()
	app.ServeHTTP(response, httptest.NewRequest("GET", "/login", nil))
	switch {
	case !reached:
		panic(fmt.Sprintf("model: the oracle's login isn't reached: %d %s", response.Code, response.Body))
	case panicked != nil:
		panic(panicked)
	}
}
