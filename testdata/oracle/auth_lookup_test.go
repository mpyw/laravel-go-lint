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
	"go.laravel.com/model"
	"go.laravel.com/routing"
	"go.laravel.com/web"

	"example.com/app/auth/lookup"
	"example.com/app/auth/lookup/adapted"
	"example.com/app/auth/lookup/enrolled"
	"example.com/app/auth/lookup/wrapper"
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
	check("Based.Find", lookup.Based.Find, func() (*lookup.Member, error) { return lookup.Based{}.Find(ctx, "9") })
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

	check("Refusing.Find", lookup.Refusing.Find, func() (*lookup.Member, error) { return lookup.Refusing{}.Find(ctx, "9") })
	check("Refusing.FindForLogin", lookup.Refusing.FindForLogin, func() (*lookup.Member, error) { return lookup.Refusing{}.FindForLogin(ctx, "nobody@example.com") })
	check("Refusing.FindByEmail", lookup.Refusing.FindByEmail, func() (*lookup.Member, error) { return lookup.Refusing{}.FindByEmail(ctx, "nobody@example.com") })
	check("Advised.Find", lookup.Advised.Find, func() (*lookup.Member, error) { return lookup.Advised{}.Find(ctx, "9") })
	check("Advised.FindForLogin", lookup.Advised.FindForLogin, func() (*lookup.Member, error) { return lookup.Advised{}.FindForLogin(ctx, "nobody@example.com") })
	check("Advised.FindByEmail", lookup.Advised.FindByEmail, func() (*lookup.Member, error) { return lookup.Advised{}.FindByEmail(ctx, "nobody@example.com") })
	check("Masked.Find", lookup.Masked.Find, func() (*lookup.Member, error) { return lookup.Masked{}.Find(ctx, "9") })
	check("Masked.FindForLogin", lookup.Masked.FindForLogin, func() (*lookup.Member, error) { return lookup.Masked{}.FindForLogin(ctx, "nobody@example.com") })
	check("Masked.FindByEmail", lookup.Masked.FindByEmail, func() (*lookup.Member, error) { return lookup.Masked{}.FindByEmail(ctx, "nobody@example.com") })
	check("Empty.Find", lookup.Empty.Find, func() (*lookup.Member, error) { return lookup.Empty{}.Find(ctx, "9") })
	check("Asked.Find", lookup.Asked.Find, func() (*lookup.Member, error) { return lookup.Asked{}.Find(ctx, "9") })
	check("Marked.Find", lookup.Marked.Find, func() (*lookup.Member, error) { return lookup.Marked{}.Find(ctx, "9") })
	check("Left.FindForLogin", lookup.Left.FindForLogin, func() (*lookup.Member, error) { return lookup.Left{}.FindForLogin(ctx, "nobody@example.com") })
	check("Tested.Find", lookup.Tested.Find, func() (*lookup.Member, error) { return lookup.Tested{}.Find(ctx, "9") })
	check("Tested.FindForLogin", lookup.Tested.FindForLogin, func() (*lookup.Member, error) { return lookup.Tested{}.FindForLogin(ctx, "nobody@example.com") })
	check("Tested.FindByEmail", lookup.Tested.FindByEmail, func() (*lookup.Member, error) { return lookup.Tested{}.FindByEmail(ctx, "nobody@example.com") })
	check("Hidden.Find", lookup.Hidden.Find, func() (*lookup.Member, error) { return lookup.Hidden{}.Find(ctx, "9") })
	check("Hidden.FindForLogin", lookup.Hidden.FindForLogin, func() (*lookup.Member, error) { return lookup.Hidden{}.FindForLogin(ctx, "nobody@example.com") })
	check("Hidden.FindByEmail", lookup.Hidden.FindByEmail, func() (*lookup.Member, error) { return lookup.Hidden{}.FindByEmail(ctx, "nobody@example.com") })
	check("Result.Find", lookup.Result.Find, func() (*lookup.Member, error) { return lookup.Result{}.Find(ctx, "9") })
	check("Wrapping.Find", lookup.Wrapping.Find, func() (*lookup.Member, error) { return lookup.Wrapping{}.Find(ctx, "9") })
	check("Fetched.Find", lookup.Fetched.Find, func() (*lookup.Member, error) { return lookup.Fetched{}.Find(ctx, "9") })
	check("Fetched.FindForLogin", lookup.Fetched.FindForLogin, func() (*lookup.Member, error) { return lookup.Fetched{}.FindForLogin(ctx, "nobody@example.com") })
	check("Fetched.FindByEmail", lookup.Fetched.FindByEmail, func() (*lookup.Member, error) { return lookup.Fetched{}.FindByEmail(ctx, "nobody@example.com") })
	check("wrapper.Rows.Find", wrapper.Rows.Find, func() (*lookup.Member, error) { return wrapper.Users().Find(ctx, "9") })

	// A guard reads a request, so each runs in one, without a token. The empty one is in the
	// table, and its member is gone.
	request := func(guard func(r *web.Request) (*lookup.Member, error)) func() (*lookup.Member, error) {
		return func() (user *lookup.Member, err error) {
			visit(t, func(r *web.Request) { user, err = guard(r) })

			return user, err
		}
	}
	check("Guard", lookup.Guard, request(lookup.Guard))
	check("Listed", lookup.Listed, request(lookup.Listed))
	check("Refetched", lookup.Refetched, request(lookup.Refetched))
	check("Queried", lookup.Queried, request(lookup.Queried))
	check("Shortened", lookup.Shortened, request(lookup.Shortened))
	check("Aliased", lookup.Aliased, request(lookup.Aliased))
	check("Keys.Member", lookup.Keys.Member, request(lookup.Keys{}.Member))
}

// TestTheAdviceKeepsABannedMemberOut runs the lookups of lookup.Refusing for a banned
// member, whom they refuse, and those of lookup.Advised, which are changed as the reports
// ask. auth.Found, in place of the return of Refusing.Find, would let the member in.
func TestTheAdviceKeepsABannedMemberOut(t *testing.T) {
	client := laraveltest.New(t, laravel.Options{Config: appConfig(), Drivers: []db.Driver{sqlite.Driver}, Logger: slog.New(slog.DiscardHandler)})
	ctx := client.Context()
	createTables(t, client, "members")
	if _, err := db.Exec(ctx, "insert into members (id, email, password, banned) values (5, 'eve@example.com', '', 1)"); err != nil {
		t.Fatal(err)
	}
	for name, users := range map[string]auth.Users[lookup.Member]{"Refusing": lookup.Refusing{}, "Advised": lookup.Advised{}} {
		for method, run := range map[string]func() (*lookup.Member, error){
			"Find":         func() (*lookup.Member, error) { return users.Find(ctx, "5") },
			"FindForLogin": func() (*lookup.Member, error) { return users.FindForLogin(ctx, "eve@example.com") },
			"FindByEmail":  func() (*lookup.Member, error) { return users.FindByEmail(ctx, "eve@example.com") },
		} {
			if user, err := run(); user != nil || err != nil {
				t.Errorf("%s.%s gives %v, %v for a banned member", name, method, user, err)
			}
		}
	}
	member, err := model.Find[lookup.Member](ctx, 5)
	if user, err := auth.Found(&member, err); user == nil || err != nil {
		t.Errorf("auth.Found gives %v, %v for a banned member", user, err)
	}
}

// TestAUserWhoIsGoneGetsA404 takes the Users of package lookup through an application: a
// session whose user's row is gone, a login that no user has, and a password reset for an
// unknown address each answer 404, where those of auth.ModelUsers answer as auth does. The
// lookups of package accounts answer 404 through enrolled, which has a want, and not through
// adapted, which has none, though the page that adapted shows is a 404.
func TestAUserWhoIsGoneGetsA404(t *testing.T) {
	for name, c := range map[string]struct {
		provider laravel.UserProvider
		gone     int
		unknown  int
		reset    int
		place    any
	}{
		"Users":      {laravel.Users[lookup.Member](lookup.Users{}), 404, 404, 404, lookup.Users.Find},
		"ModelUsers": {laravel.Users[lookup.Member](auth.ModelUsers[lookup.Member]{}), 200, 422, 200, enrolled.Default},
		"enrolled":   {enrolled.Provider(), 404, 404, 200, enrolled.Provider},
		"adapted":    {adapted.Provider(), 200, 422, 200, adapted.Provider},
	} {
		t.Run(name, func(t *testing.T) {
			file, line := placeOf(c.place)
			if reported := len(wantsAt(t, file, line)) > 0; reported != (c.gone == 404) {
				t.Errorf("an analyzer reports the lookup: %t, and a user who is gone gets a %d", reported, c.gone)
			}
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
			client.GetJSON("/reset").AssertStatus(c.reset)
			client.GetJSON("/login").AssertStatus(200)
			if _, err := db.Exec(client.Context(), "delete from members"); err != nil {
				t.Fatal(err)
			}
			client.GetJSON("/home").AssertStatus(c.gone)
			if _, err := adapted.Show(client.Context(), "1"); web.StatusOf(err) != 404 {
				t.Errorf("the page of a member who is gone gives %v", err)
			}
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
	insertToken(t, client)
	for i := range guards {
		client.GetJSON("/" + strconv.Itoa(i)).AssertStatus(404)
	}
}

// TestAGuardOfADomainMeansIts404 sends requests to a route with a domain. The guards that
// read the host find the member that it names, as the route's parameter does, and answer 404
// for a host without one. So none has a want.
func TestAGuardOfADomainMeansIts404(t *testing.T) {
	for name, guard := range map[string]func(*web.Request) (*lookup.Member, error){
		"Host": lookup.Domain, "Hostname": lookup.DomainName, "Root": lookup.DomainRoot,
	} {
		t.Run(name, func(t *testing.T) {
			if file, line := placeOf(guard); len(wantsAt(t, file, line)) > 0 {
				t.Error("an analyzer reports the guard")
			}
			client := laraveltest.New(t, laravel.Options{
				Config:  appConfig(),
				Drivers: []db.Driver{sqlite.Driver},
				Logger:  slog.New(slog.DiscardHandler),
				Routes: laravel.Routes{Bare: func(route *routing.Router, _ *config.Config) {
					route.Domain("{account}.example.com").Middleware(auth.Via(guard)).Get("/", func(r *web.Request) *web.Response {
						return web.Text(r.PathValue("account"))
					})
				}},
			})
			createTables(t, client, "members")
			if _, err := db.Exec(client.Context(), "insert into members (id, email, password, banned) values (1, 'ann@example.com', '', 0)"); err != nil {
				t.Fatal(err)
			}
			client.Get("http://ann.example.com/").AssertStatus(200).AssertSee("ann")
			client.Get("http://bob.example.com/").AssertStatus(404)
		})
	}
}

// createTables creates each table of package lookup that names is.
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

// insertToken inserts the token of a member who is gone, which a request without a token
// matches.
func insertToken(t *testing.T, client *laraveltest.Client) {
	t.Helper()
	if _, err := db.Exec(client.Context(), "insert into tokens (id, secret) values (7, '')"); err != nil {
		t.Fatal(err)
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
	insertToken(t, client)
	client.GetJSON("/").AssertStatus(200)
}
