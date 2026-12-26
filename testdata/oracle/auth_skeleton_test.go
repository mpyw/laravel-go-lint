package oracle_test

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"net/url"
	"strings"
	"testing"

	"go.laravel.com"
	"go.laravel.com/auth"
	"go.laravel.com/config"
	"go.laravel.com/crypt"
	"go.laravel.com/laraveltest"
	"go.laravel.com/routing"
	"go.laravel.com/web"
	"go.laravel.com/webtest"

	doubled "example.com/app/auth/skeleton/doubled/bootstrap"
	mistaken "example.com/app/auth/skeleton/mistaken/bootstrap"
	mistakenmodels "example.com/app/auth/skeleton/mistaken/models"
	right "example.com/app/auth/skeleton/right/bootstrap"
	rightmodels "example.com/app/auth/skeleton/right/models"
)

// An authVisit is a request to an application of the skeleton, and what the application does: it
// panics or fails with words, or answers status.
type authVisit struct {
	name, words string
	status      int
}

// visits sends a request to each route that auth has in the applications of the skeleton,
// as main.go and tests.go start them. user logs in, and client follows a link.
func visits[U auth.Authenticatable, C auth.MustVerifyEmail](t *testing.T, options laravel.Options, user *U, client *C) (all []authVisit) {
	t.Helper()
	words := ""
	options.Errors.Report = func(_ context.Context, err error) {
		words = err.Error()
		if panicked, ok := errors.AsType[*web.PanicError](err); ok {
			words = fmt.Sprint(panicked.Value)
		}
	}
	link := ""
	options.Routes.Bare = func(route *routing.Router, _ *config.Config) {
		route.Get("/link", func(r *web.Request) *web.Response {
			var err error
			if link, err = auth.VerificationLink(r, client); err != nil {
				return web.Fail(err)
			}

			return web.Text("")
		})
	}
	visited := func(name string, request func(c *laraveltest.Client) *webtest.Response) {
		c := laraveltest.New(t, options, laraveltest.RefreshDatabase, laraveltest.Env(map[string]string{
			"APP_ENV": string(config.Testing), "APP_KEY": crypt.GenerateKey(crypt.AES256CBC), "CACHE_STORE": "memory",
			"DATABASE_URL": "sqlite::memory:", "FEATURE_STORE": "memory", "SESSION_DRIVER": "memory",
		})).WithoutRedirects()
		words = ""
		response := request(c)
		all = append(all, authVisit{name, words, response.Status})
	}
	visited("login", func(c *laraveltest.Client) *webtest.Response {
		return c.Post("/login", url.Values{"handle": {"ada"}, "password": {"secret"}})
	})
	visited("reset", func(c *laraveltest.Client) *webtest.Response {
		return c.Post("/reset-password", url.Values{"email": {"ada@example.com"}, "token": {"t"}, "password": {"long secret"}})
	})
	visited("logout", func(c *laraveltest.Client) *webtest.Response { return c.ActingAs(user).Post("/logout", nil) })
	visited("verify", func(c *laraveltest.Client) *webtest.Response {
		c.Get("/link")
		signed, err := url.Parse(link)
		if err != nil || link == "" {
			t.Fatalf("the link is %q: %v", link, err)
		}

		return c.WithToken("token").Get(signed.RequestURI())
	})
	visited("social", func(c *laraveltest.Client) *webtest.Response { return c.Get("/auth/redirect") })

	return all
}

// TestTheMistakesOfASkeletonFail visits the application whose main function has a report of
// each check. Each visit must fail as its report says.
func TestTheMistakesOfASkeletonFail(t *testing.T) {
	wants := wantsOfMain(t, "auth/skeleton/mistaken/main.go")
	all := visits(t, mistaken.Options(), &mistakenmodels.User{ID: 1, Handle: "ada"}, &mistakenmodels.Client{ID: 1, Email: "a@example.com"})
	if len(all) != len(wants) {
		t.Fatalf("%d visits, but %d wants", len(all), len(wants))
	}
	for i, v := range all {
		if v.name == "social" {
			// The framework says nothing.
			if v.status != http.StatusNotFound || !strings.Contains(wants[i].String(), "answers 404") {
				t.Errorf("the social login answers %d, not as %v", v.status, wants[i])
			}
			continue
		}
		words := strings.TrimPrefix(strings.TrimPrefix(v.words, "model: "), "auth: ")
		if matching(wants[i:i+1], words) == nil {
			t.Errorf("%s fails with %q, not %v", v.name, words, wants[i])
		}
	}
}

// TestARightSkeletonServes visits the application without a report. No visit may panic or
// report an error, or answer that the server failed or has no such page.
func TestARightSkeletonServes(t *testing.T) {
	for _, v := range visits(t, right.Options(), &rightmodels.User{ID: 1, Handle: "ada"}, &rightmodels.Client{ID: 1, Email: "a@example.com"}) {
		if v.words != "" || v.status >= 500 || v.status == http.StatusNotFound {
			t.Errorf("%s answers %d and reports %q", v.name, v.status, v.words)
		}
	}
}

// TestADoubledSkeletonFails boots the application with two providers of one type, and then,
// without them, reads the user of the guard that another replaces.
func TestADoubledSkeletonFails(t *testing.T) {
	file, line := placeOf(doubled.Options)
	wants := wantsWithin(t, file, line)
	if len(wants) != 2 {
		t.Fatalf("the wants are %v", wants)
	}
	_, err := setUp(t, doubled.Options())
	if err == nil || matching(wants, strings.TrimPrefix(err.Error(), "laravel: ")) == nil {
		t.Errorf("the application starts with %v, not with one of %v", err, wants)
	}
	options := doubled.Options()
	options.Users = nil
	got := inRoute(t, options, "/case", func(r *web.Request) { auth.User[rightmodels.Client](r.Context()) })
	if !strings.HasPrefix(got, "auth: this route's authentication logs in ") || !strings.HasSuffix(got, "not models.Client") {
		t.Errorf("reading a client panics with %q", got)
	}
}
