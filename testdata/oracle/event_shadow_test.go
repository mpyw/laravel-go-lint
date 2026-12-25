package oracle_test

import (
	"fmt"
	"log/slog"
	"net/http"
	"regexp"
	"strings"
	"testing"

	"go.laravel.com"
	"go.laravel.com/auth"
	"go.laravel.com/config"
	"go.laravel.com/db"
	"go.laravel.com/db/sqlite"
	"go.laravel.com/laraveltest"
	"go.laravel.com/routing"
	"go.laravel.com/web"

	"example.com/app/event/billing"
	"example.com/app/event/shadowed"
	"example.com/app/event/signedin"
)

// TestAnEarlierChannelDecides subscribes to the channel of each case of package shadowed.
// Without a want, the callback that is meant must decide, and with one, another callback,
// which is the one that the want names, if it names one.
func TestAnEarlierChannelDecides(t *testing.T) {
	for i, c := range shadowed.Cases {
		t.Run(fmt.Sprintf("%d:%s", i, c.Subscribe), func(t *testing.T) {
			path := "/broadcasting/auth"
			if c.Path != "" {
				path = c.Path
			}
			billing.Asked = ""
			if res := subscribe(t, c.Options(), path, c.Subscribe); res.Status != http.StatusOK {
				t.Fatalf("a subscription gets the status %d: %s", res.Status, res.Body)
			}
			wants := subscriptionWants(t, c.Options, c.Callback)
			if len(wants) == 0 {
				if billing.Asked != c.Meant {
					t.Errorf("no analyzer reports the channel, but the callback of %s decides, and not that of %s", billing.Asked, c.Meant)
				}

				return
			}
			meant := false
			for _, want := range wants {
				words := want.String()
				meant = meant || strings.Contains(words, " channel "+regexp.QuoteMeta(c.Meant)+" ")
				if decides := "so the callback of " + regexp.QuoteMeta(billing.Asked) + " decides"; strings.Contains(words, "so the callback of ") && !strings.Contains(words, decides) {
					t.Errorf("the callback of %s decides, but an analyzer says %q", billing.Asked, words)
				}
			}
			if !meant || billing.Asked == c.Meant {
				t.Errorf("the callback of %s decides, and the wants %v aren't on %s", billing.Asked, wants, c.Meant)
			}
		})
	}
}

// TestAChannelThatIsRegisteredTwiceStopsTheBoot builds each application of shadowed.Twice.
func TestAChannelThatIsRegisteredTwiceStopsTheBoot(t *testing.T) {
	for i, options := range shadowed.Twice {
		t.Run(fmt.Sprint(i), func(t *testing.T) {
			o := options()
			o.Config, o.Drivers, o.Logger = appConfig(), []db.Driver{sqlite.Driver}, slog.New(slog.DiscardHandler)
			got := panicOf(func() { _, _ = laravel.New(o) })
			if want := subscriptionWants(t, options, ""); matching(want, strings.TrimPrefix(got, "routing: ")) == nil {
				t.Errorf("the boot panics with %q, which isn't what the analyzer says, %v", got, want)
			}
		})
	}
}

// TestAListenerForAPointersUserNeverRuns logs a user in and out on an application with
// each listener of package signedin. One with a want must never run, and one without must.
func TestAListenerForAPointersUserNeverRuns(t *testing.T) {
	for _, l := range signedin.Listeners {
		file, line := placeOf(l)
		t.Run(fmt.Sprintf("%s:%d", file, line), func(t *testing.T) {
			signedin.Runs = 0
			client := laraveltest.New(t, laravel.Options{
				Config: appConfig(), Drivers: []db.Driver{sqlite.Driver}, Logger: slog.New(slog.DiscardHandler),
				Listeners:  []laravel.Listener{l()},
				Middleware: func(m *laravel.Middleware, _ *config.Config) { m.Web.Append(auth.Session[signedin.User]{}) },
				Routes: laravel.Routes{Web: func(route *routing.Router, _ *config.Config) {
					route.Get("/", func(r *web.Request) *web.Response {
						if err := auth.Login(r, &signedin.User{ID: 1}, false); err != nil {
							return web.Fail(err)
						}
						if err := auth.LogoutCurrentDevice(r); err != nil {
							return web.Fail(err)
						}

						return web.Text("")
					})
				}},
			})
			if res := client.Get("/"); res.Status != http.StatusOK {
				t.Fatalf("the visit gets the status %d: %s", res.Status, res.Body)
			}
			if ran, reported := signedin.Runs > 0, len(wantsAt(t, file, line)) > 0; ran == reported {
				t.Errorf("the listener runs: %t, and an analyzer says that it never does: %t", ran, reported)
			}
		})
	}
}
