// Command kiosk is an application in one package, where each report is at the call.
package main

import (
	"errors"
	"os"
	"strings"

	"go.laravel.com"
	"go.laravel.com/auth"
	"go.laravel.com/config"
	"go.laravel.com/routing"
	"go.laravel.com/web"

	"example.com/app/auth/guards/people"
	"example.com/app/auth/lacking/calls"
)

// session has another name, and is the same guard.
type session = auth.Session[people.User]

func main() {
	laravel.Run(laravel.Options{
		Routes: laravel.Routes{Web: pages, API: api},
		Middleware: func(m *laravel.Middleware, _ *config.Config) {
			m.Web.Append(session{})
			m.TokenPrefix = "kiosk_"
		},
	})
}

func pages(route *routing.Router, _ *config.Config) {
	route.Post("/token", issue)
	route.Post("/both", both)
	route.Get("/secret", calls.Page).Middleware(auth.RequirePassword{})
	shared(route)
}

func api(route *routing.Router, cfg *config.Config) {
	route.Post("/token", calls.Issue)
	route.Post("/in", signIn)
	route.Post("/found", found)
	route.Post("/chosen", chosen)
	route.Post("/literal", func(r *web.Request) *web.Response {
		return answer(auth.Logout(r)) // want `ctx has no authentication: on a route, append auth\.Session to the web middleware group, after StartSession, enable personal access tokens with m\.Tokens = true, or protect the route with auth\.Via; a queued job, a command, and a scheduled task have no logged-in user, so pass one with auth\.WithUser\(ctx, &user\)(?<hint> \(only the routes of Routes\.Web have auth\.Session: register it there\))$`
	})
	inside(route.Prefix("/inside"))
	shared(route)

	// These have no report. Most fail all the same, but the analyzer can't be certain.
	route.Post("/both", both)
	route.Post("/asked", asked)
	route.Post("/enabled", enabled)
	route.Post("/built", built)
	route.Post("/settled", settled)
	route.Post("/kept", kept)
	route.Post("/switched", switched)
	route.Post("/typed", typed)
	route.Post("/looped", looped)
	route.Post("/left", left)
	route.Post("/listed", listed)
	route.Post("/type", chosenByType)
	route.Post("/later", later)
	route.Post("/helped", helped)
	route.Post("/other", another)
	route.Post("/method", server{}.signIn)
	route.Post("/wrapped", called)
	route.Post("/generic", generic[people.User])
	if cfg.App.Debug {
		route.Post("/debug", debug)
		route.Get("/secret", calls.Page).Middleware(auth.RequirePassword{})
		route.Group(func(route *routing.Router) {
			route.Get("/grouped", calls.Page).Middleware(auth.RequirePassword{})
		})
	}
	_ = called(nil)
}

func answer(err error) *web.Response {
	if err != nil {
		return web.Fail(err)
	}

	return web.Text("done")
}

// inside gets its router from the function of the API routes alone.
func inside(route *routing.Router) {
	route.Middleware(&auth.RequirePassword{}).Get("/secret", calls.Page) // want `ctx has no authentication: on a route, append auth\.Session to the web middleware group, after StartSession, enable personal access tokens with m\.Tokens = true, or protect the route with auth\.Via; a queued job, a command, and a scheduled task have no logged-in user, so pass one with auth\.WithUser\(ctx, &user\)(?<hint> \(only the routes of Routes\.Web have auth\.Session: register it there\))$`
}

// shared gets one from the web routes too.
func shared(route *routing.Router) {
	route.Get("/shared", calls.Page).Middleware(auth.RequirePassword{})
	route.Post("/shared", func(r *web.Request) *web.Response { return answer(auth.Logout(r)) })
}

// issue has the only report of the tokens, since one setting makes all the calls right.
func issue(r *web.Request) *web.Response {
	user := r.User[people.User]()
	if user == nil {
		return web.Fail(auth.ErrUnauthenticated)
	}
	token, err := auth.CreateToken(r, user, "phone") // want `enable personal access tokens by setting m\.Tokens = true in bootstrap/app\.go$`
	if err != nil {
		return web.Fail(err)
	}

	return web.Text(token.PlainText())
}

type form struct {
	Email    string
	Password string
	Remember bool
}

func signIn(r *web.Request) *web.Response {
	form, err := r.Bind[form]()
	if err != nil {
		return web.Fail(err)
	}
	if !strings.Contains(form.Email, "@") || len(form.Password) < 8 {
		return web.Fail(errors.New("no address"))
	}
	if err := auth.Attempt(r, form.Email, form.Password, form.Remember); err != nil { // want `ctx has no authentication: on a route, append auth\.Session to the web middleware group, after StartSession, enable personal access tokens with m\.Tokens = true, or protect the route with auth\.Via; a queued job, a command, and a scheduled task have no logged-in user, so pass one with auth\.WithUser\(ctx, &user\)(?<hint> \(only the routes of Routes\.Web have auth\.Session: register it there\))$`
		return web.Fail(err)
	}

	return web.Text("in")
}

func lookUp(string) (*people.User, error) { return &people.User{ID: 1}, nil }

func found(r *web.Request) *web.Response {
	user, err := lookUp(r.FormValue("email"))
	if err != nil {
		return web.Fail(err)
	}
	if user == nil {
		return web.Abort(404)
	}

	return answer(auth.Login(r, user, false)) // want `ctx has no authentication for people\.User: on a route, append auth\.Session\[people\.User\]\{\} to the web middleware group, after StartSession, enable personal access tokens with m\.Tokens = true, or protect the route with auth\.Via; a queued job, a command, and a scheduled task have no logged-in user, so pass one with auth\.WithUser\(ctx, &user\)(?<hint> \(only the routes of Routes\.Web have auth\.Session: register it there\))$`
}

func chosen(r *web.Request) *web.Response {
	remember := false
	var kind string
	kind = r.FormValue("kind")
	for _, value := range r.Form["remember"] {
		remember = value == "yes"
	}
	switch kind {
	case "guest":
		return web.Text("guest")
	case "user":
		if remember && auth.Attempt(r, "ada", "secret", remember) == nil { // want `ctx has no authentication: on a route, append auth\.Session to the web middleware group, after StartSession, enable personal access tokens with m\.Tokens = true, or protect the route with auth\.Via; a queued job, a command, and a scheduled task have no logged-in user, so pass one with auth\.WithUser\(ctx, &user\)(?<hint> \(only the routes of Routes\.Web have auth\.Session: register it there\))$`
			return web.Text("in")
		}
	}

	return web.Abort(403)
}

// both has a web route too, where the call works.
func both(r *web.Request) *web.Response { return answer(auth.Attempt(r, "ada", "secret", false)) }

func asked(r *web.Request) *web.Response {
	if !r.HasSession() {
		return web.Abort(404)
	}

	return answer(auth.Logout(r))
}

const tokens = false

func enabled(r *web.Request) *web.Response {
	if auth.ID(r) != "" && auth.Logout(r) == nil {
		return web.Text("out")
	}

	return web.Text("none")
}

func built(r *web.Request) *web.Response {
	if !tokens {
		return web.Text("none")
	}

	return answer(auth.Logout(r))
}

func settled(r *web.Request) *web.Response {
	debug := config.From(r).App.Debug
	if debug {
		return answer(auth.Logout(r))
	}

	return web.Text("none")
}

var open = map[string]bool{}

func kept(r *web.Request) *web.Response {
	if _, ok := os.LookupEnv("OPEN"); ok {
		return answer(auth.Logout(r))
	}
	for name := range open {
		_ = name
		_ = auth.Logout(r)
	}
	for open["again"] {
		_ = auth.Logout(r)
	}

	return web.Text("none")
}

func switched(r *web.Request) *web.Response {
	var on = open["switched"]
	switch {
	case on:
		return answer(auth.Logout(r))
	}
	switch open["again"] {
	case true:
		_ = auth.Logout(r)
	}
	switch kind := r.FormValue("kind"); kind {
	case os.Getenv("KIND"):
		if kind == "" {
			return web.Text("none")
		}
		_ = auth.Logout(r)
	}

	return web.Text("none")
}

func typed(r *web.Request) *web.Response {
	var user any = r.FormValue("user")
	switch user.(type) {
	case string:
		_ = auth.Logout(r)
	}
	if fn := (func() bool { return false }); fn() {
		_ = auth.Logout(r)
	}
	if allowed() {
		_ = auth.Logout(r)
	}

	return web.Text("none")
}

func allowed() bool { return false }

func looped(r *web.Request) *web.Response {
	for {
		if allowed() {
			break
		}
		_ = auth.Logout(r)
	}

	return web.Text("none")
}

func left(r *web.Request) *web.Response {
	switch {
	case allowed():
		return web.Text("none")
	}

	return answer(auth.Logout(r))
}

func listed(r *web.Request) *web.Response {
	switch r.FormValue("kind") {
	case "out":
		if allowed() {
			return web.Text("none")
		}
		_ = auth.Logout(r)
	}

	return web.Text("none")
}

func chosenByType(r *web.Request) *web.Response {
	switch any(r).(type) {
	case nil:
		return web.Text("none")
	}

	return answer(auth.Logout(r))
}

// later doesn't call it itself.
func later(r *web.Request) *web.Response {
	logout := func() error { return auth.Logout(r) }

	return answer(logout())
}

func helped(r *web.Request) *web.Response { return answer(out(r)) }

func out(r *web.Request) error { return auth.Logout(r) }

// another logs in on another request.
func another(r *web.Request) *web.Response { return answer(auth.Logout(r.WithContext(r.Context()))) }

type server struct{ open bool }

func (s server) signIn(r *web.Request) *web.Response {
	if s.open {
		return answer(auth.Attempt(r, "ada", "secret", false))
	}

	return web.Text("none")
}

// called is called by other code too.
func called(r *web.Request) *web.Response { return answer(auth.Logout(r)) }

func generic[U auth.Authenticatable](r *web.Request) *web.Response {
	return answer(auth.Login[U](r, nil, false))
}

func debug(r *web.Request) *web.Response { return answer(auth.Logout(r)) }

var _ = auth.Logout(nil)
