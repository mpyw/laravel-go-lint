package oracle_test

import (
	"context"
	"fmt"
	"log/slog"
	"net/http/httptest"
	"regexp"
	"strings"
	"testing"
	"time"

	"go.laravel.com"
	"go.laravel.com/auth"
	"go.laravel.com/config"
	"go.laravel.com/db"
	"go.laravel.com/db/sqlite"
	"go.laravel.com/middleware"
	"go.laravel.com/routing"
	"go.laravel.com/session"
	"go.laravel.com/web"

	"example.com/app/auth/unenforced"
	"example.com/app/auth/user"
)

// The cases of package user aren't an area of the oracle: authuser reports in words
// of ours, since the framework says one thing on a route without a guard, and
// another on one with a guard.
//
// user.Unsure isn't here: the analyzer is silent on it, and the framework panics on
// most of it for a guard that logs in a user.Member.

// members has one account for each login, whose password is another than any.
type members struct{}

func (members) Find(context.Context, string) (*user.Member, error) { return &user.Member{ID: 2}, nil }
func (members) FindForLogin(context.Context, string) (*user.Member, error) {
	return &user.Member{ID: 2}, nil
}
func (members) FindByEmail(context.Context, string) (*user.Member, error) {
	return &user.Member{ID: 2}, nil
}
func (members) UpdatePassword(context.Context, *user.Member, string) error      { return nil }
func (members) UpdateRememberToken(context.Context, *user.Member, string) error { return nil }

// userVisitor gives a function that runs a case in a request to a route of an
// application: /none has no guard, and the guards of /guest and /member log in a
// user.Member. That of /session, which has a session, logs in an unenforced.Enrolled.
// The body asks for a subscription to channel. The function returns what the case
// panics with, or nil. The application would recover the panic, so the route keeps it.
func userVisitor(t *testing.T) func(path, channel string, run func(r *web.Request)) any {
	var (
		running  func(r *web.Request)
		reached  bool
		panicked any
	)
	handler := func(r *web.Request) *web.Response {
		defer func() { panicked = recover() }()
		reached = true
		running(r)

		return web.Text("")
	}
	via := func(member *user.Member) web.Middleware {
		return auth.Via(func(*web.Request) (*user.Member, error) { return member, nil }).Optional()
	}
	app, err := laravel.New(laravel.Options{
		Config:  appConfig(),
		Drivers: []db.Driver{sqlite.Driver},
		Logger:  slog.New(slog.DiscardHandler),
		Users:   []laravel.UserProvider{laravel.Users[user.Member](members{})},
		Routes: laravel.Routes{Bare: func(route *routing.Router, _ *config.Config) {
			route.Post("/none", handler)
			route.Middleware(via(nil)).Post("/guest", handler)
			route.Middleware(via(&user.Member{ID: 1})).Post("/member", handler)
			route.Middleware(middleware.StartSession{Store: session.NewMemoryStore(time.Hour)}, auth.Session[unenforced.Enrolled]{}).Post("/session", handler)
		}},
	})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = app.Close() })

	return func(path, channel string, run func(r *web.Request)) any {
		running, reached, panicked = run, false, nil
		body := fmt.Sprintf(`{"socket_id": "1.1", "channel_name": %q}`, channel)
		request := httptest.NewRequest("POST", path, strings.NewReader(body))
		request.Header.Set("Content-Type", "application/json")
		response := httptest.NewRecorder()
		app.ServeHTTP(response, request)
		if !reached {
			t.Fatalf("the route %s isn't reached: %d %s", path, response.Code, response.Body)
		}

		return panicked
	}
}

// readType matches the type in a want of package user.
var readType = regexp.MustCompile(`\\\[(.+)\\\] panics on every`)

// TestAReadOfATypeThatNoGuardLogsInPanics runs each case of package user. One with a
// want must panic on the type that the want names: without a guard, for a guest, and
// for a logged-in user. One without a want must not panic when there is a guard.
func TestAReadOfATypeThatNoGuardLogsInPanics(t *testing.T) {
	visit := userVisitor(t)
	check := func(name string, place any, run func(path string) any) {
		file, line := placeOf(place)
		t.Run(fmt.Sprintf("%s:%d", name, line), func(t *testing.T) {
			wants := wantsAt(t, file, line)
			if len(wants) == 0 {
				for _, path := range []string{"/guest", "/member"} {
					if got := run(path); got != nil {
						t.Errorf("no analyzer reports the read, but on %s it panics with %q", path, got)
					}
				}
				return
			}
			typ := regexp.MustCompile(`\\(.)`).ReplaceAllString(readType.FindStringSubmatch(wants[0].String())[1], "$1")
			for path, words := range map[string]string{
				"/none":   " has no authentication for " + typ + ": ",
				"/guest":  " logs in user.Member, not " + typ,
				"/member": " logs in user.Member, not " + typ,
			} {
				if got := fmt.Sprint(run(path)); !strings.Contains(got+"\n", words) {
					t.Errorf("on %s the read panics with %q, not with %q", path, got, words)
				}
			}
		})
	}
	for _, read := range user.Reads {
		check("Reads", read, func(path string) any { return visit(path, "", read) })
	}
	for _, register := range user.Channels {
		// A subscription to the channel is of its one kind. That to the other
		// matches no channel.
		check("Channels", register, func(path string) any {
			user.Joined = false
			var got any
			for _, kind := range []string{"private-", "presence-"} {
				panicked := visit(path, kind+"here", func(r *web.Request) {
					channels := &routing.Channels{}
					register(channels)
					channels.Authorize(r)
				})
				if panicked != nil {
					got = panicked
				}
			}
			if path == "/member" && got == nil && !user.Joined {
				t.Error("the subscription of a logged-in user doesn't reach the channel's callback")
			}

			return got
		})
	}
}
