package oracle_test

import (
	"fmt"
	"log/slog"
	"slices"
	"testing"

	"go.laravel.com"
	"go.laravel.com/auth"
	"go.laravel.com/config"
	"go.laravel.com/db"
	"go.laravel.com/db/sqlite"
	"go.laravel.com/laraveltest"
	"go.laravel.com/routing"
	"go.laravel.com/web"

	"example.com/app/app/keyed"
)

// TestTheCacheGivesTheSecondUserTheFirstOnesValue asks for the value of each case of
// package cached as one user, and then as another. One with a want gives the second what
// it gave the first. One of Same has a value for everyone, and no want.
func TestTheCacheGivesTheSecondUserTheFirstOnesValue(t *testing.T) {
	cases := slices.Concat(keyed.Cases, keyed.Ranged, keyed.Made, keyed.Right[:1], keyed.Same)
	client := laraveltest.New(t, laravel.Options{
		Config:  appConfig(),
		Drivers: []db.Driver{sqlite.Driver},
		Logger:  slog.New(slog.DiscardHandler),
		Users:   []laravel.UserProvider{laravel.Users(auth.ModelUsers[keyed.User]{})},
		Routes: laravel.Routes{Web: func(route *routing.Router, _ *config.Config) {
			route.Get("/put", func(r *web.Request) *web.Response {
				r.Session().Put("cart", auth.ID(r))
				r.Session().Put("locale", auth.ID(r))
				return web.HTML("put")
			})
			for i, c := range cases {
				route.Get(fmt.Sprintf("/case/%d", i), func(r *web.Request) *web.Response {
					value, err := c(r)
					if err != nil {
						return web.Fail(err)
					}
					return web.HTML(value)
				})
			}
		}},
	})
	users := []keyed.User{{ID: 1, Name: "one", Owner: true}, {ID: 2, Name: "another"}}
	for i, c := range cases {
		file, line := placeOf(c)
		t.Run(fmt.Sprintf("cached:%d", line), func(t *testing.T) {
			var got []string
			for _, user := range users {
				browser := client.ActingAs(&user)
				browser.Get("/put")
				response := browser.Get(fmt.Sprintf("/case/%d", i))
				if response.Status != 200 {
					t.Fatalf("status %d: %s", response.Status, response.Body)
				}
				got = append(got, string(response.Body))
			}
			reported := len(wantsWithin(t, file, line)) > 0
			// Each value of Same is one for everyone.
			same := i >= len(cases)-len(keyed.Same)
			if same && (reported || got[0] != got[1]) || !same && reported != (got[0] == got[1]) {
				t.Errorf("an analyzer reports the key: %t, and the two users get %q", reported, got)
			}
		})
	}
}
