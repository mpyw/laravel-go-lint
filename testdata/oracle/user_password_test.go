package oracle_test

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"net/http/httptest"
	"regexp"
	"slices"
	"strings"
	"testing"

	"go.laravel.com"
	"go.laravel.com/auth"
	"go.laravel.com/config"
	"go.laravel.com/db"
	"go.laravel.com/db/sqlite"
	"go.laravel.com/hash"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/routing"
	"go.laravel.com/web"

	"example.com/app/auth/password/claims"
	"example.com/app/auth/password/claims/claimed"
	"example.com/app/auth/password/claims/whole"
	"example.com/app/auth/password/exposed"
	"example.com/app/auth/password/models"
	"example.com/app/auth/password/stored"
)

// The reports of userpassword aren't an area of the oracle: the framework says nothing of
// them, so they are in words of ours, and these tests read what is in the database and in
// the response after each case.

// passwordSent is the password that each request sends.
const passwordSent = "secret-password"

// passwordTables are the tables of the users that the cases store, each with the row 1.
var passwordTables = []string{"users", "pointeds", "members", "hookeds"}

// TestAPasswordIsStoredAsItIsGiven runs each case of package stored. One with a want must
// store the password that the request sent, which then matches no login. The cases that
// hash must store a hash of it.
func TestAPasswordIsStoredAsItIsGiven(t *testing.T) {
	run := func(t *testing.T, c stored.Case) []string {
		app, err := laravel.New(laravel.Options{Config: appConfig(), Drivers: []db.Driver{sqlite.Driver}, Logger: slog.New(slog.DiscardHandler)})
		if err != nil {
			t.Fatal(err)
		}
		t.Cleanup(func() { _ = app.Close() })
		ctx := app.Context(t.Context())
		statements := []string{
			"create table users (id integer primary key, name text not null default '', email text not null default '', password text not null default '', remember_token text)",
			"create table pointeds (id integer primary key, password text)",
			"create table members (id integer primary key, password text not null default '', name text not null default '')",
			"create table hookeds (id integer primary key, password text not null default '')",
		}
		for _, table := range passwordTables {
			statements = append(statements, "insert into "+table+" (id) values (1)")
		}
		for _, statement := range statements {
			if _, err := db.Exec(ctx, statement); err != nil {
				t.Fatal(err)
			}
		}
		body := fmt.Sprintf(`{"email": "a@example.com", "password": %[1]q, "password_confirmation": %[1]q}`, passwordSent)
		if err := c(sent(ctx, body)); err != nil {
			t.Fatal(err)
		}
		var passwords []string
		for _, table := range passwordTables {
			held, err := db.Table(table).WhereNotNull("password").Where("password", "<>", "").Pluck[string](ctx, "password")
			if err != nil {
				t.Fatal(err)
			}
			passwords = append(passwords, held...)
		}

		return passwords
	}
	for _, c := range slices.Concat(stored.Plain, stored.Enclosed) {
		file, line := startOf(c)
		enclosed := slices.ContainsFunc(stored.Enclosed, func(other stored.Case) bool {
			_, at := startOf(other)

			return at == line
		})
		t.Run(fmt.Sprintf("Plain:%d", line), func(t *testing.T) {
			if len(wantsAt(t, file, line)) == 0 && !enclosed {
				t.Error("no analyzer reports the case")
			}
			passwords := run(t, c)
			if !slices.Contains(passwords, passwordSent) {
				t.Fatalf("the passwords are %q", passwords)
			}
			if hash.Check(passwordSent, passwordSent) {
				t.Error("the password that is stored as it was sent matches a login")
			}
		})
	}
	for i, c := range stored.Rehashed {
		t.Run(fmt.Sprintf("Rehashed:%d", i), func(t *testing.T) {
			file, line := startOf(c)
			if len(wantsAt(t, file, line)) != 0 {
				t.Error("an analyzer reports the case")
			}
			passwords := run(t, c)
			if len(passwords) != 1 || !hash.Check(passwordSent, passwords[0]) {
				t.Errorf("the passwords are %q", passwords)
			}
		})
	}
}

// TestAPasswordThatMayBeMissing shows why the report on an optional password doesn't say to
// store what hash.Make returns: a user with the hash of "" is found by an empty password, and
// one whose password was left alone isn't.
func TestAPasswordThatMayBeMissing(t *testing.T) {
	app, err := laravel.New(laravel.Options{Config: appConfig(), Drivers: []db.Driver{sqlite.Driver}, Logger: slog.New(slog.DiscardHandler)})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = app.Close() })
	ctx := app.Context(t.Context())
	if _, err := db.Exec(ctx, "create table users (id integer primary key, name text not null default '', email text not null default '', password text not null default '', remember_token text)"); err != nil {
		t.Fatal(err)
	}
	hashed, err := hash.Make(ctx, "")
	if err != nil {
		t.Fatal(err)
	}
	for _, user := range []models.User{{Email: "hashed@example.com", Password: hashed}, {Email: "alone@example.com"}} {
		if err := model.Create(ctx, &user); err != nil {
			t.Fatal(err)
		}
		found, err := auth.Validate[models.User](sent(ctx, "{}"), user.Email, "")
		if err != nil && !errors.Is(err, auth.ErrInvalidCredentials) {
			t.Fatal(err)
		}
		if (found != nil) != (user.Password != "") {
			t.Errorf("an empty password finds %s: %t", user.Email, found != nil)
		}
	}
}

// TestAResponseSendsTheSecretsOfAUser runs each case of package exposed. The response of
// one with a want must hold what the want says, and that of one that the analyzer can tell
// is clean must hold neither secret.
func TestAResponseSendsTheSecretsOfAUser(t *testing.T) {
	const token = "THE-REMEMBER-TOKEN"
	hashed, err := hash.Hasher{Rounds: hash.MinRounds}.Make("secret")
	if err != nil {
		t.Fatal(err)
	}
	var running exposed.Case
	app, err := laravel.New(laravel.Options{
		Config:  appConfig(),
		Drivers: []db.Driver{sqlite.Driver},
		Logger:  slog.New(slog.DiscardHandler),
		Routes: laravel.Routes{Bare: func(route *routing.Router, _ *config.Config) {
			login := web.MiddlewareFunc(func(r *web.Request, next web.Next) *web.Response {
				remembered := token
				user := &models.User{ID: 1, Password: hashed, RememberToken: &remembered}

				return next(r.WithContext(auth.WithUser(r.Context(), user)))
			})
			route.Middleware(login, inertia.Middleware{}).Get("/case", func(r *web.Request) *web.Response { return running(r) })
		}},
	})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = app.Close() })
	ctx := app.Context(context.Background())
	// body gives what a case answers, with the rows as they were.
	body := func(t *testing.T, c exposed.Case) string {
		for _, statement := range []string{
			"drop table if exists users",
			"drop table if exists posts",
			"drop table if exists members",
			"create table users (id integer primary key, name text not null default '', email text not null default '', password text not null, remember_token text)",
			"insert into users (id, password, remember_token) values (1, '" + hashed + "', '" + token + "')",
			"create table posts (id integer primary key, author_id integer not null)",
			"insert into posts (id, author_id) values (1, 1)",
			"create table members (id integer primary key, password text not null, name text not null)",
			"insert into members (id, password, name) values (1, '" + hashed + "', 'Taylor')",
		} {
			if _, err := db.Exec(ctx, statement); err != nil {
				t.Fatal(err)
			}
		}
		running = c
		request := httptest.NewRequest("GET", "/case", nil)
		request.Header.Set("X-Inertia", "true")
		recorder := httptest.NewRecorder()
		app.ServeHTTP(recorder, request)
		if recorder.Code >= 400 {
			t.Fatalf("the response is %d: %s", recorder.Code, recorder.Body)
		}

		return recorder.Body.String()
	}
	for _, c := range exposed.Sent {
		file, line := startOf(c)
		t.Run(fmt.Sprintf("Sent:%d", line), func(t *testing.T) {
			wants := wantsAt(t, file, line)
			if len(wants) == 0 {
				t.Fatal("no analyzer reports the case")
			}
			got := body(t, c)
			for _, want := range wants {
				secret := "$2y$"
				if strings.Contains(want.String(), "RememberToken") || strings.Contains(want.String(), "remember token") {
					secret = token
				}
				if !strings.Contains(got, secret) {
					t.Errorf("an analyzer says that the response holds %s, but it is %s", secret, got)
				}
			}
		})
	}
	for _, c := range exposed.Clean {
		file, line := startOf(c)
		t.Run(fmt.Sprintf("Clean:%d", line), func(t *testing.T) {
			if len(wantsAt(t, file, line)) != 0 {
				t.Error("an analyzer reports the case")
			}
			if got := body(t, c); strings.Contains(got, "$2y$") || strings.Contains(got, token) {
				t.Errorf("the response is %s", got)
			}
		})
	}
}

// TestAGuardLogsInAUserWithoutSecrets serves what the packages of claims answer with the user
// that their guards log in. One that package claims makes has no secret, and one that package
// whole reads has both, as the wants say.
func TestAGuardLogsInAUserWithoutSecrets(t *testing.T) {
	const token = "THE-REMEMBER-TOKEN"
	pointed := auth.Via(func(r *web.Request) (*models.Pointed, error) {
		user, err := model.Find[models.Pointed](r, 1)

		return auth.Found(&user, err)
	})
	guards := map[string]web.Middleware{"claims": claims.Guard, "claimed": claimed.Guard, "whole": whole.Guard, "pointed": pointed}
	answers := map[string]func(*web.Request) *web.Response{"claims": claims.Me, "claimed": claimed.Me, "whole": whole.Me, "pointed": claimed.Pointed}
	app, err := laravel.New(laravel.Options{
		Config:  appConfig(),
		Drivers: []db.Driver{sqlite.Driver},
		Logger:  slog.New(slog.DiscardHandler),
		Routes: laravel.Routes{Bare: func(route *routing.Router, _ *config.Config) {
			for name, guard := range guards {
				route.Middleware(guard).Get("/"+name, answers[name])
			}
		}},
	})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = app.Close() })
	for _, statement := range []string{
		"create table users (id integer primary key, name text not null default '', email text not null default '', password text not null, remember_token text)",
		"insert into users (id, password, remember_token) values (1, '$2y$hash', '" + token + "')",
		"create table pointeds (id integer primary key, password text)",
		"insert into pointeds (id, password) values (1, '$2y$hash')",
	} {
		if _, err := db.Exec(app.Context(t.Context()), statement); err != nil {
			t.Fatal(err)
		}
	}
	for name, answer := range answers {
		recorder := httptest.NewRecorder()
		app.ServeHTTP(recorder, httptest.NewRequest("GET", "/"+name, nil))
		body := recorder.Body.String()
		if recorder.Code != 200 {
			t.Fatalf("%s answers with %d: %s", name, recorder.Code, body)
		}
		file, line := startOf(answer)
		wants := wantsAt(t, file, line)
		for secret, field := range map[string]string{"$2y$": "Password", token: "RememberToken"} {
			sends := slices.ContainsFunc(wants, func(want *regexp.Regexp) bool { return strings.Contains(want.String(), field) })
			if strings.Contains(body, secret) != sends {
				t.Errorf("an analyzer reports the %s of %s: %t, but the response is %s", field, name, sends, body)
			}
		}
	}
}
