package oracle_test

import (
	"context"
	"fmt"
	"log/slog"
	"net/http/httptest"
	"slices"
	"strings"
	"testing"

	"go.laravel.com"
	"go.laravel.com/config"
	"go.laravel.com/db"
	"go.laravel.com/db/sqlite"
	"go.laravel.com/hash"
	"go.laravel.com/inertia"
	"go.laravel.com/routing"
	"go.laravel.com/web"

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
		body := fmt.Sprintf(`{"email": "a@example.com", "password": %q}`, passwordSent)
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

// TestAResponseSendsTheSecretsOfAUser runs each case of package exposed. The response of
// one with a want must hold what the want says, and that of one that the analyzer can tell
// is clean must hold neither secret.
func TestAResponseSendsTheSecretsOfAUser(t *testing.T) {
	const hashed, token = "THE-PASSWORD-HASH", "THE-REMEMBER-TOKEN"
	var running exposed.Case
	app, err := laravel.New(laravel.Options{
		Config:  appConfig(),
		Drivers: []db.Driver{sqlite.Driver},
		Logger:  slog.New(slog.DiscardHandler),
		Routes: laravel.Routes{Bare: func(route *routing.Router, _ *config.Config) {
			route.Middleware(inertia.Middleware{}).Get("/case", func(r *web.Request) *web.Response {
				remembered := token

				return running(r, &models.User{ID: 1, Password: hashed, RememberToken: &remembered})
			})
		}},
	})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = app.Close() })
	ctx := app.Context(context.Background())
	for _, statement := range []string{
		"create table users (id integer primary key, name text not null default '', email text not null default '', password text not null, remember_token text)",
		"insert into users (id, password, remember_token) values (1, '" + hashed + "', '" + token + "')",
		"create table posts (id integer primary key, author_id integer not null)",
		"insert into posts (id, author_id) values (1, 1)",
	} {
		if _, err := db.Exec(ctx, statement); err != nil {
			t.Fatal(err)
		}
	}
	body := func(t *testing.T, c exposed.Case) string {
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
				secret := hashed
				if strings.Contains(want.String(), "RememberToken") || strings.Contains(want.String(), "remember token") {
					secret = token
				}
				if !strings.Contains(got, secret) {
					t.Errorf("an analyzer says that the response holds %s, but it is %s", secret, got)
				}
			}
		})
	}
	// The cases that the analyzer can tell are clean. unexported, token, and plain
	// have nothing to send, and unknown, interfaced, and addressed can't be told.
	for _, c := range slices.Concat(exposed.Silent[:2], exposed.Silent[7:13], exposed.Silent[14:16]) {
		file, line := startOf(c)
		t.Run(fmt.Sprintf("Silent:%d", line), func(t *testing.T) {
			if len(wantsAt(t, file, line)) != 0 {
				t.Error("an analyzer reports the case")
			}
			if got := body(t, c); strings.Contains(got, hashed) || strings.Contains(got, token) {
				t.Errorf("no analyzer reports the response, but it is %s", got)
			}
		})
	}
}
