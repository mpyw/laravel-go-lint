package oracle_test

import (
	"context"
	"fmt"
	"log/slog"
	"regexp"
	"testing"

	"go.laravel.com"
	"go.laravel.com/auth"
	"go.laravel.com/config"
	"go.laravel.com/db"
	"go.laravel.com/db/sqlite"
	"go.laravel.com/laraveltest"
	"go.laravel.com/routing"
	"go.laravel.com/web"

	"example.com/app/auth/scopeless"
	"example.com/app/route/excluded/scoped"
	"example.com/app/web/unshown"
)

// one is a provider of users that has one, whom it finds for anything.
type one[U auth.Authenticatable] struct{ user *U }

func (o one[U]) Find(context.Context, string) (*U, error)         { return o.user, nil }
func (o one[U]) FindForLogin(context.Context, string) (*U, error) { return o.user, nil }
func (o one[U]) FindByEmail(context.Context, string) (*U, error)  { return o.user, nil }
func (one[U]) UpdatePassword(context.Context, *U, string) error   { return nil }
func (one[U]) UpdateRememberToken(context.Context, *U, string) error {
	return nil
}

// tokenClient is a client of an application whose tokens belong to the one user, with id 1.
func tokenClient[U auth.Authenticatable](t *testing.T, user *U, routes func(route *routing.Router)) *laraveltest.Client {
	t.Helper()
	client := laraveltest.New(t, laravel.Options{
		Config: appConfig(), Drivers: []db.Driver{sqlite.Driver}, Logger: slog.New(slog.DiscardHandler),
		Users: []laravel.UserProvider{laravel.Users[U](one[U]{user})},
		Middleware: func(m *laravel.Middleware, _ *config.Config) {
			m.Tokens = true
			m.Web.Append(auth.Session[U]{})
		},
		Routes: laravel.Routes{
			Web: func(route *routing.Router, _ *config.Config) {
				route.Get("/in", func(*web.Request) *web.Response { return web.Text("in") }).Middleware(auth.Authenticate{})
				routes(route)
			},
			API: func(route *routing.Router, _ *config.Config) { routes(route) },
		},
	})
	if _, err := db.Exec(client.Context(), "create table users (id integer primary key)"); err != nil {
		t.Fatal(err)
	}
	if _, err := db.Exec(client.Context(), "insert into users (id) values (1)"); err != nil {
		t.Fatal(err)
	}
	if err := auth.CreateTokensTable(client.Context()); err != nil {
		t.Fatal(err)
	}

	return client
}

// TestACheckWithoutAScope runs each route of package scopeless with a token of every scope,
// one of the scope read, and one of none.
func TestACheckWithoutAScope(t *testing.T) {
	check := func(group string, routes []func(route *routing.Router), all, read, none int) {
		for _, c := range routes {
			file, line := placeOf(c)
			t.Run(fmt.Sprintf("%s:%d", group, line), func(t *testing.T) {
				if reported := len(wantsWithin(t, file, line)) > 0; reported != (group != "Named") {
					t.Errorf("reported: %t", reported)
				}
				if got := answersToTokens(t, c); got != [3]int{all, read, none} {
					t.Errorf("a token of every scope, of read, and of none get %v", got)
				}
			})
		}
	}
	check("Open", scopeless.Open, 200, 200, 200)
	check("Beside", scopeless.Beside, 200, 200, 403)
	check("Closed", scopeless.Closed, 403, 403, 403)
	check("Named", scopeless.Named, 200, 200, 403)
}

// TestWithoutTakesOffEachCheckOfScopes runs each route of package scoped. One with a want
// must let a token without a scope in.
func TestWithoutTakesOffEachCheckOfScopes(t *testing.T) {
	check := func(group string, routes []func(route *routing.Router), all, read, none int) {
		for _, c := range routes {
			file, line := placeOf(c)
			t.Run(fmt.Sprintf("%s:%d", group, line), func(t *testing.T) {
				if reported := len(wantsWithin(t, file, line)) > 0; reported != (group == "Lost") {
					t.Errorf("reported: %t", reported)
				}
				if got := answersToTokens(t, c); got != [3]int{all, read, none} {
					t.Errorf("a token of every scope, of read, and of none get %v", got)
				}
			})
		}
	}
	check("Lost", scoped.Lost, 200, 200, 200)
	check("Kept", scoped.Kept, 200, 403, 403)
	check("Meant", scoped.Meant, 200, 200, 200)
}

// answersToTokens are the statuses of /page for a token of every scope, one of the scope
// read, and one of none.
func answersToTokens(t *testing.T, routes func(route *routing.Router)) (statuses [3]int) {
	t.Helper()
	client := tokenClient(t, &unshown.Member{ID: 1}, func(route *routing.Router) {
		routes(route.Middleware(auth.Authenticate{}))
	})
	for i, scopes := range [][]string{{"*"}, {"read"}, {}} {
		token, err := auth.CreateToken(client.Context(), &unshown.Member{ID: 1}, "test", auth.WithScopes(scopes...))
		if err != nil {
			t.Fatal(err)
		}
		statuses[i] = client.WithToken(token.PlainText()).GetJSON("/api/page").Status
	}

	return statuses
}

// tokenText is the text of a token.
var tokenText = regexp.MustCompile(`[0-9A-Za-z]{50}`)

// TestANewTokenIsNeverShown runs each case of package unshown. One with a want must send no
// text of the token, and each other must, in the body or a header.
func TestANewTokenIsNeverShown(t *testing.T) {
	for _, c := range unshown.Cases {
		file, line := placeOf(c)
		t.Run(fmt.Sprintf("%d", line), func(t *testing.T) {
			client := tokenClient(t, &unshown.Member{ID: 1}, func(route *routing.Router) {
				route.Post("/tokens", c)
				route.Get("/mine", func(*web.Request) *web.Response { return web.Text("mine") }).Middleware(auth.Authenticate{})
			})
			response := client.PostJSON("/api/tokens", nil)
			if response.Status >= 300 {
				t.Fatalf("the case answers with a %d: %s", response.Status, response.Body)
			}
			sent := response.Body + response.Header.Get("X-Token")
			shown := tokenText.MatchString(sent)
			if reported := len(wantsWithin(t, file, line)) > 0; reported == shown {
				t.Errorf("reported: %t, but the response is %s", reported, sent)
			}
		})
	}
}
