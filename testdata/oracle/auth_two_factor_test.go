package oracle_test

import (
	"context"
	"errors"
	"log/slog"
	"net/url"
	"strings"
	"testing"

	"go.laravel.com"
	"go.laravel.com/auth"
	"go.laravel.com/config"
	"go.laravel.com/crypt"
	"go.laravel.com/db"
	"go.laravel.com/db/sqlite"
	"go.laravel.com/hash"
	"go.laravel.com/laraveltest"
	"go.laravel.com/routing"
	"go.laravel.com/web"

	"example.com/app/auth/enrolling"
	"example.com/app/auth/enrolling/secrets"
	"example.com/app/auth/revoked"
	"example.com/app/auth/session/columned"
	"example.com/app/auth/session/promoted"
	"example.com/app/auth/session/uncolumned"
	"example.com/app/auth/session/unfielded"
	"example.com/app/web/unshown"
)

// TestARevokeOfAWrittenToken runs each case of package revoked, for the ID of a token that is
// there. Each must fail with the words of its report, and leave the token.
func TestARevokeOfAWrittenToken(t *testing.T) {
	user := &unshown.Member{ID: 1}
	client := tokenClient(t, user, func(*routing.Router) {})
	if _, err := auth.CreateToken(client.Context(), user, "test"); err != nil {
		t.Fatal(err)
	}
	for _, c := range revoked.Cases {
		file, line := placeOf(c)
		got := "no error"
		if err := c(client.Context()); err != nil {
			got = strings.TrimPrefix(err.Error(), "auth: ")
		}
		if wants := wantsWithin(t, file, line); len(wants) != 1 || !matchesWhole(wants[0].String(), got) {
			t.Errorf("the case of line %d gives %q, not %v", line, got, wants)
		}
	}
	if token, err := auth.FindToken(client.Context(), user, 1); err != nil || token == nil {
		t.Errorf("the token is %v: %v", token, err)
	}
	if err := revoked.Loaded(client.Context(), user, 1); err != nil {
		t.Error(err)
	}
	if token, err := auth.FindToken(client.Context(), user, 1); err != nil || token != nil {
		t.Errorf("the token is %v after its Revoke: %v", token, err)
	}
}

// enrollment logs in a user that has credentials, and then sets two-factor authentication up
// for one without: it reports whether the login asks for a code, and the error of the setup.
func enrollment[U auth.Authenticatable](t *testing.T, with func(*auth.TwoFactorCredentials) U) (asks bool, setup error) {
	t.Helper()
	made, err := hash.Hasher{}.Make("secret")
	if err != nil {
		t.Fatal(err)
	}
	enrolling.Password = made
	user := with(nil)
	client := laraveltest.New(t, laravel.Options{
		Config: appConfig(), Drivers: []db.Driver{sqlite.Driver}, Logger: slog.New(slog.DiscardHandler),
		Users:      []laravel.UserProvider{laravel.Users[U](one[U]{&user})},
		Middleware: func(m *laravel.Middleware, _ *config.Config) { m.Web.Append(auth.Session[U]{}) },
		Routes: laravel.Routes{Web: func(route *routing.Router, _ *config.Config) {
			route.Get("/challenge", func(*web.Request) *web.Response { return web.Text("") }).Name("two-factor.challenge")
			route.Post("/login", func(r *web.Request) *web.Response {
				err := auth.Attempt(r, "ada", "secret", false)
				if asks = errors.Is(err, auth.ErrTwoFactorRequired); err != nil && !asks {
					t.Error(err)
				}

				return web.Text("")
			})
			route.Post("/enable", func(r *web.Request) *web.Response {
				setup = auth.EnableTwoFactor(r)

				return web.Text("")
			})
		}},
	})
	credentials, err := auth.GenerateTwoFactorCredentials(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	client.ActingAs(&user).Post("/enable", nil)
	user = with(&credentials)
	client.Post("/login", nil)

	return asks, setup
}

// TestTwoFactorMethodsOfAPointer logs in each user type of package enrolling. One with a
// report must get in without a code, though it has credentials, and can't set two-factor
// authentication up.
func TestTwoFactorMethodsOfAPointer(t *testing.T) {
	check := func(asks bool, setup error, reported bool, methods ...any) {
		t.Helper()
		wants := 0
		for _, method := range methods {
			file, line := placeOf(method)
			wants += len(wantsAt(t, file, line))
		}
		if wants != len(methods) {
			t.Errorf("%d of the %d methods have a report", wants, len(methods))
		}
		if asks == reported || (setup != nil) != reported {
			t.Errorf("reported: %t, but the login asks for a code: %t, and the setup gives %v", reported, asks, setup)
		}
		if setup != nil && !strings.Contains(setup.Error(), "add TwoFactorCredentials and TwoFactorAccount methods with value receivers") {
			t.Error(setup)
		}
	}
	id := enrolling.Identity{ID: 1}
	asks, setup := enrollment(t, func(c *auth.TwoFactorCredentials) enrolling.User { return enrolling.User{Identity: id, Credentials: c} })
	check(asks, setup, true, (*enrolling.User).TwoFactorCredentials, (*enrolling.User).TwoFactorAccount)
	asks, setup = enrollment(t, func(c *auth.TwoFactorCredentials) enrolling.Half { return enrolling.Half{Identity: id, Credentials: c} })
	check(asks, setup, true, (*enrolling.Half).TwoFactorAccount)
	asks, setup = enrollment(t, func(c *auth.TwoFactorCredentials) enrolling.Client {
		return enrolling.Client{Identity: id, Account: enrolling.Account{Credentials: c}}
	})
	check(asks, setup, true, (*enrolling.Account).TwoFactorCredentials)
	asks, setup = enrollment(t, func(c *auth.TwoFactorCredentials) enrolling.Member {
		return enrolling.Member{Identity: id, Secrets: secrets.Secrets{Credentials: c}}
	})
	check(asks, setup, true)
	asks, setup = enrollment(t, func(c *auth.TwoFactorCredentials) enrolling.Right {
		return enrolling.Right{Identity: id, Credentials: c}
	})
	check(asks, setup, false)
	asks, setup = enrollment(t, func(c *auth.TwoFactorCredentials) enrolling.Shared {
		return enrolling.Shared{Identity: id, Secrets: &secrets.Secrets{Credentials: c}}
	})
	check(asks, setup, false)
}

// confirmation sets two-factor authentication up for the member of a program, whose rows
// have the column, and gives the error of auth.ConfirmTwoFactor for a right code, or "".
func confirmation[U auth.Authenticatable](t *testing.T, options laravel.Options, user *U) (got string) {
	t.Helper()
	options.Config, options.Drivers, options.Logger = appConfig(), []db.Driver{sqlite.Driver}, slog.New(slog.DiscardHandler)
	options.Errors.Report = func(_ context.Context, err error) { got = err.Error() }
	routes := options.Routes.Web
	options.Routes.Web = func(route *routing.Router, cfg *config.Config) {
		routes(route, cfg)
		route.Post("/enable", func(r *web.Request) *web.Response {
			if err := auth.EnableTwoFactor(r); err != nil {
				return web.Fail(err)
			}

			return web.Text("")
		})
	}
	client := laraveltest.New(t, options)
	for _, statement := range []string{"create table members (id integer primary key, password text, two_factor text)", "insert into members values (1, '', null)"} {
		if _, err := db.Exec(client.Context(), statement); err != nil {
			t.Fatal(err)
		}
	}
	client = client.ActingAs(user)
	enabled := client.Post("/enable", nil)
	if got != "" {
		t.Fatal(got)
	}
	if response := client.Post("/confirm", url.Values{"code": {enabled.TwoFactorCode()}}); got == "" && response.Body != "confirmed" {
		t.Errorf("the code is refused: %d %s", response.Status, response.Body)
	}

	return got
}

// TestTheColumnOfTwoFactorCredentials confirms a setup in the programs whose user model has
// no field for the column, or has it in an embedded struct, and in those without a report.
func TestTheColumnOfTwoFactorCredentials(t *testing.T) {
	uncolumnedOptions := laravel.Options{Middleware: uncolumned.Middleware, Routes: laravel.Routes{Web: uncolumned.Routes}}
	wrapped, own := uncolumnedOptions, uncolumnedOptions
	wrapped.Users = []laravel.UserProvider{laravel.Users[uncolumned.Member](uncolumned.Wrapped{})}
	own.Users = []laravel.UserProvider{laravel.Users[uncolumned.Member](uncolumned.Own{})}
	for command, got := range map[string]string{
		"uncolumnedapp":    confirmation(t, uncolumnedOptions, &uncolumned.Member{ID: 1}),
		"wrappedupdateapp": confirmation(t, wrapped, &uncolumned.Member{ID: 1}),
		"unfieldedapp":     confirmation(t, laravel.Options{Middleware: unfielded.Middleware, Routes: laravel.Routes{Web: unfielded.Routes}}, &unfielded.Member{ID: 1}),
		"promotedapp":      confirmation(t, laravel.Options{Middleware: promoted.Middleware, Routes: laravel.Routes{Web: promoted.Routes}}, &promoted.Member{ID: 1}),
	} {
		if wants := wantsOfMain(t, "auth/session/"+command); len(wants) != 1 || matching(wants, strings.TrimPrefix(got, "auth: ")) == nil {
			t.Errorf("%s gives %q, not %v", command, got, wants)
		}
	}
	if got := confirmation(t, own, &uncolumned.Member{ID: 1}); got != "" {
		t.Errorf("a provider with its own UpdateTwoFactor gives %q", got)
	}
	if got := confirmation(t, laravel.Options{Middleware: columned.Middleware, Routes: laravel.Routes{Web: columned.Routes}}, &columned.Member{ID: 1}); got != "" {
		t.Errorf("a model with the column gives %q", got)
	}
	if got := confirmation(t, laravel.Options{Middleware: func(m *laravel.Middleware, _ *config.Config) { m.Web.Append(auth.Session[enrolledUser]{}) }, Routes: laravel.Routes{Web: columned.Routes}}, &enrolledUser{ID: 1}); got != "" {
		t.Errorf("a model with the field that the report asks for gives %q", got)
	}
}

// enrolledUser has the field that the report asks for.
type enrolledUser struct {
	ID        int64
	Password  string
	TwoFactor *crypt.Encrypted[auth.TwoFactorCredentials] `json:"-"`
}

func (enrolledUser) TableName() string         { return "members" }
func (enrolledUser) AuthIdentifier() string    { return "1" }
func (enrolledUser) AuthPassword() string      { return "" }
func (enrolledUser) AuthRememberToken() string { return "" }
func (enrolledUser) TwoFactorAccount() string  { return "ada" }
func (u enrolledUser) TwoFactorCredentials() *auth.TwoFactorCredentials {
	if u.TwoFactor == nil {
		return nil
	}

	return &u.TwoFactor.Value
}
