package oracle_test

import (
	"fmt"
	"log/slog"
	"strconv"
	"strings"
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

	"example.com/app/auth/unenforced"
	"example.com/app/auth/user"
	"example.com/app/web/unasked"
	"example.com/app/web/unasked/validated"
)

// TestADroppedCheckRefusesNobody runs each case of package unenforced as a member that its
// check refuses. The code after the check must run when the case drops the outcome, which a
// want says, and must not run when it follows the report. Then it runs what follows the
// report as the owner, whom the check must let in. A stranger must get a refusal, and no 500,
// which would log an error for each request.
//
// unenforced.Silent isn't here: the analyzer is silent on it.
func TestADroppedCheckRefusesNobody(t *testing.T) {
	visit := userVisitor(t)
	status := 0
	reaches := func(t *testing.T, run func(r *web.Request), id int64) bool {
		unenforced.Done, status = false, 0
		path := "/member"
		if id == 0 {
			path = "/session"
		}
		got := visit(path, "", func(r *web.Request) {
			if id != 0 {
				r = r.WithContext(auth.WithUser(r.Context(), &user.Member{ID: id}))
			}
			run(r)
		})
		if got != nil {
			t.Errorf("the case panics with %v", got)
		}

		return unenforced.Done
	}
	check := func(name string, dropped any, broken, fixed func(r *web.Request), stranger int64) {
		file, line := placeOf(dropped)
		t.Run(fmt.Sprintf("%s:%d", name, line), func(t *testing.T) {
			if len(wantsAt(t, file, line)) == 0 {
				t.Error("no analyzer reports the case")
			}
			if !reaches(t, broken, stranger) {
				t.Error("an analyzer says that the check refuses nobody, but the code after it doesn't run")
			}
			if reaches(t, fixed, stranger) {
				t.Error("the code after the check runs for a stranger, though the case follows the report")
			}
			if status != 0 && (status < 300 || status >= 500) {
				t.Errorf("a stranger gets a %d, though the case follows the report", status)
			}
			if stranger != 0 && !reaches(t, fixed, 2) {
				t.Error("the check refuses the owner")
			}
		})
	}
	handle := func(h unenforced.Handler) func(r *web.Request) {
		return func(r *web.Request) { status = h(r).Status }
	}
	for _, c := range unenforced.Handlers {
		check("Handlers", c.Dropped, handle(c.Dropped), handle(c.Kept), 1)
	}
	for _, c := range unenforced.Strangers {
		check("Strangers", c.Dropped, handle(c.Dropped), handle(c.Kept), 0)
	}
	fail := func(f unenforced.Failing) func(r *web.Request) {
		return func(r *web.Request) {
			if err := f(r); err != nil {
				status = web.StatusOf(err)
			}
		}
	}
	for _, c := range unenforced.Links {
		check("Links", c.Dropped, fail(c.Dropped), fail(c.Kept), 0)
	}
	for _, c := range unenforced.Failings {
		check("Failings", c.Dropped, fail(c.Dropped), fail(c.Kept), 1)
	}
	for _, c := range unenforced.Plains {
		plain := func(f unenforced.Plain) func(r *web.Request) {
			return func(r *web.Request) { f(r) }
		}
		check("Plains", c.Dropped, plain(c.Dropped), plain(c.Kept), 1)
	}
}

// TestACheckedLoginConfirmsThePassword runs the handlers of unenforced.Attempted, which drop
// the error of auth.ConfirmPassword and have no report. With the wrong password, the login
// stops each. With the right one, a second ConfirmPassword gives no error.
func TestACheckedLoginConfirmsThePassword(t *testing.T) {
	for i, handler := range unenforced.Attempted {
		file, line := placeOf(handler)
		if len(wantsAt(t, file, line)) != 0 {
			t.Errorf("an analyzer reports case %d", i)
		}
		var confirmed error
		client := laraveltest.New(t, laravel.Options{
			Config: appConfig(), Drivers: []db.Driver{sqlite.Driver}, Logger: slog.New(slog.DiscardHandler),
			Users: []laravel.UserProvider{laravel.Users[member](auth.ModelUsers[member]{})},
			Middleware: func(m *laravel.Middleware, _ *config.Config) {
				m.Web.Append(auth.Session[member]{})
			},
			Routes: laravel.Routes{Web: func(route *routing.Router, _ *config.Config) {
				route.Get("/login", func(r *web.Request) *web.Response {
					response := handler(r)
					confirmed = auth.ConfirmPassword(r, r.FormValue("password"))

					return response
				})
			}},
		})
		if _, err := db.Exec(client.Context(), "create table members (id integer primary key, email text not null, password text not null, banned integer not null)"); err != nil {
			t.Fatal(err)
		}
		hashed, err := hash.From(client.Context()).Make("secret")
		if err != nil {
			t.Fatal(err)
		}
		if _, err := db.Exec(client.Context(), "insert into members (id, email, password, banned) values (1, 'ann@example.com', ?, 0)", hashed); err != nil {
			t.Fatal(err)
		}
		// The wrong password is tried after the right one too, whose session the client keeps.
		for _, password := range []string{"wrong", "secret", "wrong"} {
			right := password == "secret"
			unenforced.Done = false
			client.GetJSON("/login?email=ann@example.com&password=" + password)
			if unenforced.Done != right || (confirmed == nil) != right {
				t.Errorf("case %d goes on with the password %s: %t, and its confirmation gives %v", i, password, unenforced.Done, confirmed)
			}
		}
	}
}

// TestAReadFormIsNotAuthorized runs each case of package unasked, whose forms refuse
// everyone. A call with a want must run no Authorize method, and give no error. The call that
// the report names, which package validated has at the same place, must run it once, and give
// its denial.
//
// unasked.Silent isn't here: the analyzer is silent on it.
func TestAReadFormIsNotAuthorized(t *testing.T) {
	visit := userVisitor(t)
	run := func(t *testing.T, read func(r *web.Request) error) (asked int, err error) {
		unasked.Asked = 0
		if got := visit("/guest", "", func(r *web.Request) { err = read(r) }); got != nil {
			t.Errorf("the case panics with %v", got)
		}

		return unasked.Asked, err
	}
	if len(unasked.Cases) != len(validated.Cases) {
		t.Fatal("a case has no call that follows its report")
	}
	for i, c := range unasked.Cases {
		file, line := placeOf(c)
		t.Run(fmt.Sprintf("Cases:%d", line), func(t *testing.T) {
			if len(wantsAt(t, file, line)) == 0 {
				t.Error("no analyzer reports the case")
			}
			if asked, err := run(t, c); asked != 0 || err != nil {
				t.Errorf("an analyzer says that the call runs no Authorize method, but %d ran, and it gives %v", asked, err)
			}
			if asked, err := run(t, validated.Cases[i]); asked != 1 || web.StatusOf(err) != 403 {
				t.Errorf("the call that the report names runs the method %d times, and gives %v", asked, err)
			}
		})
	}
	t.Run("a form that Validate panics on", func(t *testing.T) {
		got := fmt.Sprint(visit("/guest", "", func(r *web.Request) { _, _ = r.Validate[unasked.Ruled]() }))
		if !strings.Contains(got, "embedded interface unasked.Ruler on unasked.Ruled defines Rules") {
			t.Errorf("Validate panics with %s, so the silence is wrong", got)
		}
		if _, err := run(t, func(r *web.Request) error { _, err := r.Bind[unasked.Ruled](); return err }); err != nil {
			t.Errorf("Bind gives %v", err)
		}
	})
}

// member is a user who logs in with a password.
type member struct {
	ID       int64
	Email    string
	Password string
}

func (m member) AuthIdentifier() string  { return strconv.FormatInt(m.ID, 10) }
func (m member) AuthPassword() string    { return m.Password }
func (member) AuthRememberToken() string { return "" }
