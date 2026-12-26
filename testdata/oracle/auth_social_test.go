package oracle_test

import (
	"fmt"
	"log/slog"
	"net/http"
	"slices"
	"strings"
	"testing"

	"go.laravel.com"
	"go.laravel.com/config"
	"go.laravel.com/crypt"
	"go.laravel.com/db"
	"go.laravel.com/db/sqlite"
	"go.laravel.com/laraveltest"
	"go.laravel.com/routing"
	"go.laravel.com/web"

	"example.com/app/auth/social/enlisted"
	"example.com/app/auth/social/handlers"
	sociallogins "example.com/app/auth/social/logins"
	"example.com/app/auth/social/packaged"
	"example.com/app/auth/social/replacing"
)

// The social cases of authconfig aren't an area of the oracle: a name that Laravel refuses is a
// problem of the whole application, and a login with a provider that nothing registers
// answers 404 without a word.

// TestTheApplicationRefusesAPackagesProvider boots an application with each package of
// package packaged. It must refuse the providers that the wants say, in their words.
func TestTheApplicationRefusesAPackagesProvider(t *testing.T) {
	cases := []struct {
		place   any
		options laravel.Options
	}{
		{packaged.Taken.Register, packaged.Refused()},
		{(*packaged.Nameless).Register, laravel.Options{Packages: []laravel.Package{&packaged.Nameless{}}}},
		{packaged.Userless.Register, laravel.Options{Packages: []laravel.Package{packaged.Userless{}}}},
		{packaged.Named.Register, laravel.Options{Packages: []laravel.Package{packaged.Named{}}}},
		{packaged.Own, packaged.Own()},
		{packaged.OwnMethod, packaged.OwnMethod()},
		{packaged.Helped, packaged.Helped()},
		{packaged.Handed.Register, packaged.OwnMethod()},
		{packaged.Helper, packaged.Helped()},
		{packaged.Replacing.Register, packaged.Through(packaged.Replacing{})},
		{packaged.Either.Register, packaged.Both()},
		{packaged.Unset.Register, laravel.Options{Packages: []laravel.Package{packaged.Unset{}}}},
		{replacing.Options, replacing.Options()},
		{enlisted.Bundle.Register, laravel.Options{Packages: []laravel.Package{enlisted.Bundle{}}}},
		{enlisted.Options, laravel.Options{Packages: enlisted.Options().Packages[:1]}},
	}
	for _, c := range cases {
		file, line := placeOf(c.place)
		t.Run(fmt.Sprintf("packaged:%d", line), func(t *testing.T) {
			var wants []string
			for _, want := range wantsWithin(t, file, line) {
				wants = append(wants, want.String())
			}
			options := c.options
			options.Config, options.Drivers, options.Logger = appConfig(), []db.Driver{sqlite.Driver}, slog.New(slog.DiscardHandler)
			var lines []string
			if _, err := laravel.New(options); err != nil {
				for _, line := range strings.Split(err.Error(), "\n") {
					_, words, _ := strings.Cut(strings.TrimPrefix(line, "laravel: "), ": ")
					lines = append(lines, words)
				}
			}
			if len(wants) != len(lines) {
				t.Errorf("the wants are %q, but the application fails with %q", wants, lines)
			}
			for _, line := range lines {
				if !slices.ContainsFunc(wants, func(want string) bool { return matchesWhole(want, line) }) {
					t.Errorf("no want says %q", line)
				}
			}
		})
	}
}

// TestALoginWithAProviderThatNothingRegistersAnswers404 runs each login of package logins
// on the application of package handlers. One with a want on the main function of command
// added must answer 404.
func TestALoginWithAProviderThatNothingRegistersAnswers404(t *testing.T) {
	var starts []int
	for _, c := range sociallogins.Cases {
		_, line := placeOf(c)
		starts = append(starts, line)
	}
	wants := commandWants(t, "auth/social/added", starts)
	for _, c := range sociallogins.Cases {
		_, line := placeOf(c)
		t.Run(fmt.Sprintf("logins:%d", line), func(t *testing.T) {
			options := handlers.Options()
			// A provider without credentials answers 404 too, so Laravel's have them.
			credentials := map[string]string{"APP_ENV": string(config.Testing), "APP_KEY": crypt.GenerateKey(crypt.AES256CBC), "CACHE_STORE": "memory", "DATABASE_URL": "sqlite::memory:", "FEATURE_STORE": "memory", "SESSION_DRIVER": "memory"}
			for _, name := range []string{"GOOGLE", "GITHUB"} {
				credentials[name+"_CLIENT_ID"], credentials[name+"_CLIENT_SECRET"] = "id", "secret"
			}
			options.Config, options.Drivers, options.Logger = config.FromEnv(config.NewEnv(credentials)), []db.Driver{sqlite.Driver}, slog.New(slog.DiscardHandler)
			var status int
			options.Routes = laravel.Routes{Web: func(route *routing.Router, _ *config.Config) {
				route.Get("/{provider}", func(r *web.Request) *web.Response {
					response := c(r)
					status = response.Status
					if err := response.Cause(); err != nil {
						status = web.StatusOf(err)
					}

					return web.Text("")
				})
			}}
			laraveltest.New(t, options).Get("/gitlab").AssertStatus(http.StatusOK)
			if missing := status == http.StatusNotFound; missing != (len(wants[line]) > 0) {
				t.Errorf("the login has %d wants, but answers %d", len(wants[line]), status)
			}
		})
	}
}
