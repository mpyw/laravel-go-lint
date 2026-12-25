package oracle_test

import (
	"errors"
	"fmt"
	"log/slog"
	"strconv"
	"testing"

	"go.laravel.com"
	"go.laravel.com/auth"
	"go.laravel.com/config"
	"go.laravel.com/db"
	"go.laravel.com/db/sqlite"
	"go.laravel.com/hash"
	"go.laravel.com/laraveltest"
	"go.laravel.com/routing"
	"go.laravel.com/web"

	"example.com/app/auth/lookup"
	"example.com/app/auth/username"
)

// The cases of authlookup aren't an area of the oracle: the report is in words of ours,
// since the framework answers with the query's 404, and names no lookup.

// TestALookupThatGivesTheNotFoundErrorAnswers404 runs each lookup of package lookup with a
// user that no row holds. One with a want must give an error whose status is 404.
func TestALookupThatGivesTheNotFoundErrorAnswers404(t *testing.T) {
	client := laraveltest.New(t, laravel.Options{Config: appConfig(), Drivers: []db.Driver{sqlite.Driver}, Logger: slog.New(slog.DiscardHandler)})
	ctx := client.Context()
	createTables(t, client, "members", "tokens")
	check := func(name string, place any, run func() (*lookup.Member, error)) {
		file, line := placeOf(place)
		t.Run(fmt.Sprintf("%s:%d", name, line), func(t *testing.T) {
			wants := wantsAt(t, file, line)
			user, err := run()
			if len(wants) == 0 {
				if user != nil || err != nil {
					t.Errorf("no analyzer reports the lookup, but it gives %v, %v", user, err)
				}
				return
			}
			var missing *db.NotFoundError
			if !errors.As(err, &missing) || web.StatusOf(err) != 404 {
				t.Errorf("an analyzer says that the lookup gives the query's 404, but it gives %v", err)
			}
		})
	}
	check("Users.Find", lookup.Users.Find, func() (*lookup.Member, error) { return lookup.Users{}.Find(ctx, "9") })
	check("Users.FindForLogin", lookup.Users.FindForLogin, func() (*lookup.Member, error) { return lookup.Users{}.FindForLogin(ctx, "nobody@example.com") })
	check("Users.FindByEmail", lookup.Users.FindByEmail, func() (*lookup.Member, error) { return lookup.Users{}.FindByEmail(ctx, "nobody@example.com") })
	check("Keyed.Find", lookup.Keyed.Find, func() (*lookup.Member, error) { return lookup.Keyed{}.Find(ctx, "9") })
	check("Adapted.Find", lookup.Adapted.Find, func() (*lookup.Member, error) { return lookup.Adapted{}.Find(ctx, "9") })
	check("Adapted.FindForLogin", lookup.Adapted.FindForLogin, func() (*lookup.Member, error) { return lookup.Adapted{}.FindForLogin(ctx, "nobody@example.com") })
	check("Adapted.FindByEmail", lookup.Adapted.FindByEmail, func() (*lookup.Member, error) { return lookup.Adapted{}.FindByEmail(ctx, "nobody@example.com") })
	check("Wrapped.FindForLogin", lookup.Wrapped.FindForLogin, func() (*lookup.Member, error) { return lookup.Wrapped{}.FindForLogin(ctx, "nobody@example.com") })
	check("Deferred.Find", lookup.Deferred.Find, func() (*lookup.Member, error) { return lookup.Deferred{}.Find(ctx, "9") })
	check("Deferred.FindForLogin", lookup.Deferred.FindForLogin, func() (*lookup.Member, error) { return lookup.Deferred{}.FindForLogin(ctx, "nobody@example.com") })
	check("Deferred.FindByEmail", lookup.Deferred.FindByEmail, func() (*lookup.Member, error) { return lookup.Deferred{}.FindByEmail(ctx, "nobody@example.com") })

	check("Recorded.Find", lookup.Recorded.Find, func() (*lookup.Member, error) { return lookup.Recorded{}.Find(ctx, "9") })
	check("Compared.FindForLogin", lookup.Compared.FindForLogin, func() (*lookup.Member, error) { return lookup.Compared{}.FindForLogin(ctx, "nobody@example.com") })

	check("Cached.Find", lookup.Cached.Find, func() (*lookup.Member, error) { return lookup.Cached{}.Find(ctx, "9") })

	// A guard reads a request, so each runs in one, without a token.
	request := func(guard func(r *web.Request) (*lookup.Member, error)) func() (*lookup.Member, error) {
		return func() (user *lookup.Member, err error) {
			visit(t, func(r *web.Request) { user, err = guard(r) })

			return user, err
		}
	}
	check("Guard", lookup.Guard, request(lookup.Guard))
	check("Keys.Member", lookup.Keys.Member, request(lookup.Keys{}.Member))
}

// TestAUserWhoIsGoneGetsA404 takes the Users of package lookup through an application: a
// session whose user's row is gone, a login that no user has, and a password reset for an
// unknown address each answer 404, where those of auth.ModelUsers answer as auth does.
func TestAUserWhoIsGoneGetsA404(t *testing.T) {
	for name, c := range map[string]struct {
		provider laravel.UserProvider
		gone     int
		unknown  int
	}{
		"Users":      {laravel.Users[lookup.Member](lookup.Users{}), 404, 404},
		"ModelUsers": {laravel.Users[lookup.Member](auth.ModelUsers[lookup.Member]{}), 200, 422},
	} {
		t.Run(name, func(t *testing.T) {
			client := laraveltest.New(t, laravel.Options{
				Config:  appConfig(),
				Drivers: []db.Driver{sqlite.Driver},
				Logger:  slog.New(slog.DiscardHandler),
				Users:   []laravel.UserProvider{c.provider},
				Middleware: func(m *laravel.Middleware, _ *config.Config) {
					m.Web.Append(auth.Session[lookup.Member]{})
				},
				Routes: laravel.Routes{Web: func(route *routing.Router, _ *config.Config) {
					route.Get("/login", func(r *web.Request) *web.Response {
						if err := auth.Attempt(r, "ann@example.com", "secret", false); err != nil {
							return web.Fail(err)
						}

						return web.Text("in")
					})
					route.Get("/unknown", func(r *web.Request) *web.Response {
						return web.Fail(auth.Attempt(r, "nobody@example.com", "secret", false))
					})
					route.Get("/reset", func(r *web.Request) *web.Response {
						if err := auth.SendResetLinkWith[lookup.Member](r, "nobody@example.com", nil); err != nil {
							return web.Fail(err)
						}

						return web.Text("sent")
					})
					route.Get("/home", func(*web.Request) *web.Response { return web.Text("home") })
				}},
			})
			createTables(t, client, "members")
			hashed, err := hash.From(client.Context()).Make("secret")
			if err != nil {
				t.Fatal(err)
			}
			if _, err := db.Exec(client.Context(), "insert into members (id, email, password, banned) values (1, 'ann@example.com', ?, 0)", hashed); err != nil {
				t.Fatal(err)
			}
			client.GetJSON("/unknown").AssertStatus(c.unknown)
			reset := 404
			if c.gone == 200 {
				reset = 200
			}
			client.GetJSON("/reset").AssertStatus(reset)
			client.GetJSON("/login").AssertStatus(200)
			if _, err := db.Exec(client.Context(), "delete from members"); err != nil {
				t.Fatal(err)
			}
			client.GetJSON("/home").AssertStatus(c.gone)
		})
	}
}

// TestAGuardThatGivesTheNotFoundErrorAnswers404 sends a request without a token to the
// routes of the guards of package lookup.
func TestAGuardThatGivesTheNotFoundErrorAnswers404(t *testing.T) {
	guards := lookup.Via()
	client := laraveltest.New(t, laravel.Options{
		Config:  appConfig(),
		Drivers: []db.Driver{sqlite.Driver},
		Logger:  slog.New(slog.DiscardHandler),
		Routes: laravel.Routes{Bare: func(route *routing.Router, _ *config.Config) {
			for i, guard := range guards {
				route.Middleware(guard).Get("/"+strconv.Itoa(i), func(*web.Request) *web.Response { return web.Text("") })
			}
		}},
	})
	createTables(t, client, "members", "tokens")
	for i := range guards {
		client.GetJSON("/" + strconv.Itoa(i)).AssertStatus(404)
	}
}

// createTables creates each table of package lookup and package username that names is.
func createTables(t *testing.T, client *laraveltest.Client, names ...string) {
	t.Helper()
	for _, name := range names {
		columns := "id integer primary key, email text not null, password text not null, banned integer not null"
		switch name {
		case "tokens":
			columns = "id integer primary key, secret text not null"
		}
		if _, err := db.Exec(client.Context(), "create table "+name+" ("+columns+")"); err != nil {
			t.Fatal(err)
		}
	}
}

// visit runs run in a request to an application.
func visit(t *testing.T, run func(r *web.Request)) {
	t.Helper()
	client := laraveltest.New(t, laravel.Options{
		Config:  appConfig(),
		Drivers: []db.Driver{sqlite.Driver},
		Logger:  slog.New(slog.DiscardHandler),
		Routes: laravel.Routes{Bare: func(route *routing.Router, _ *config.Config) {
			route.Get("/", func(r *web.Request) *web.Response {
				run(r)

				return web.Text("")
			})
		}},
	})
	createTables(t, client, "members", "tokens")
	client.GetJSON("/").AssertStatus(200)
}

// TestAUsernameOfSessionIsNotLookedUp logs a user in by handle through each application of
// package username. One with a want must refuse it, and one without must let it in.
func TestAUsernameOfSessionIsNotLookedUp(t *testing.T) {
	check := func(name string, c username.Case, table string) {
		file, line := placeOf(c)
		t.Run(fmt.Sprintf("%s:%d", name, line), func(t *testing.T) {
			provider, session := c()
			client := laraveltest.New(t, laravel.Options{
				Config:  appConfig(),
				Drivers: []db.Driver{sqlite.Driver},
				Logger:  slog.New(slog.DiscardHandler),
				Users:   []laravel.UserProvider{provider},
				Middleware: func(m *laravel.Middleware, _ *config.Config) {
					m.Web.Append(session)
				},
				Routes: laravel.Routes{Web: func(route *routing.Router, _ *config.Config) {
					route.Get("/login", func(r *web.Request) *web.Response {
						if err := auth.Attempt(r, "ann", "secret", false); err != nil {
							return web.Fail(err)
						}

						return web.Text("in")
					})
				}},
			})
			if _, err := db.Exec(client.Context(), "create table "+table+" (id integer primary key, email text not null, handle text not null, password text not null)"); err != nil {
				t.Fatal(err)
			}
			hashed, err := hash.From(client.Context()).Make("secret")
			if err != nil {
				t.Fatal(err)
			}
			if _, err := db.Exec(client.Context(), "insert into "+table+" values (1, 'ann@example.com', 'ann', ?)", hashed); err != nil {
				t.Fatal(err)
			}
			status := 200
			if len(wantsAt(t, file, line)) > 0 {
				status = 422
			}
			client.GetJSON("/login").AssertStatus(status)
		})
	}
	check("Members", username.Members, "members")
	check("Clerks", username.Clerks, "clerks")
	check("Officers", username.Officers, "officers")
	check("Cooks", username.Cooks, "cooks")
	check("Auditors", username.Auditors, "auditors")
	check("Bakers", username.Bakers, "bakers")
	check("Miners", username.Miners, "miners")
}
