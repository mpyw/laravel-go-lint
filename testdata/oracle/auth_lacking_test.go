package oracle_test

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"strings"
	"testing"

	"go.laravel.com"
	"go.laravel.com/config"
	"go.laravel.com/db"
	"go.laravel.com/db/sqlite"
	"go.laravel.com/laraveltest"
	"go.laravel.com/routing"
	"go.laravel.com/web"

	"example.com/app/auth/guards/people"
	"example.com/app/auth/lacking/bearer"
	"example.com/app/auth/lacking/calls"
	"example.com/app/auth/lacking/unguarded"
)

// asked gives what the application of options reports for a request such as "GET /in", and the
// status of its answer. A panic is an error too. acting sends the request as a user.
func asked(t *testing.T, options laravel.Options, request string, acting bool) (words string, status int) {
	t.Helper()
	options.Config, options.Drivers, options.Logger = appConfig(), []db.Driver{sqlite.Driver}, slog.New(slog.DiscardHandler)
	options.Users = []laravel.UserProvider{laravel.Users[people.User](one[people.User]{&people.User{ID: 1}})}
	options.Errors.Report = func(_ context.Context, err error) {
		words = err.Error()
		if panicked, ok := errors.AsType[*web.PanicError](err); ok {
			words = fmt.Sprint(panicked.Value)
		}
	}
	client := laraveltest.New(t, options)
	if acting {
		client = client.ActingAs(&people.User{ID: 1})
	}
	method, path, _ := strings.Cut(request, " ")
	if method == "GET" {
		status = client.Get(path).Status
	} else {
		status = client.PostJSON(path, map[string]string{"email": "ada@example.com"}).Status
	}

	return words, status
}

// TestACallWithoutWhatItNeedsFails sends a request to each route with a report in the
// applications of packages unguarded and bearer. Each fails with the words of its report.
func TestACallWithoutWhatItNeedsFails(t *testing.T) {
	for _, c := range []struct {
		command string
		options func() laravel.Options
		cases   []string
		acting  bool
	}{
		{"auth/lacking/unguardedapp", unguarded.Options, unguarded.Cases, false},
		// Only a user gets past the check of auth.RequirePassword for a guest.
		{"auth/lacking/bearerapp", bearer.Options, bearer.Cases, true},
	} {
		wants := wantsOfMain(t, c.command)
		if len(wants) != len(c.cases) {
			t.Fatalf("%s has %d wants for %d cases", c.command, len(wants), len(c.cases))
		}
		for i, request := range c.cases {
			got, status := asked(t, c.options(), request, c.acting)
			if words, ok := strings.CutPrefix(got, "auth: "); !ok || matching(wants[i:i+1], words) == nil || status != 500 {
				t.Errorf("%s of %s answers %d and reports %q, not %v", request, c.command, status, got, wants[i])
			}
		}
	}
}

// TestACallWithWhatItNeedsWorks sends the same requests to the applications that the reports
// ask for: the API routes that need a session are web routes there, and the tokens are on, for
// the user type that has them. None fails.
func TestACallWithWhatItNeedsWorks(t *testing.T) {
	moved := func(options laravel.Options) laravel.Options {
		api := options.Routes.API
		options.Routes = laravel.Routes{Web: func(route *routing.Router, cfg *config.Config) {
			api(route, cfg)
			route.Post("/confirm", calls.Confirm)
		}}

		return options
	}
	for _, c := range []struct {
		options laravel.Options
		request string
		acting  bool
		status  int
	}{
		// The password is another one, so the check of it answers that.
		{unguarded.Options(), "POST /in", false, 422},
		{unguarded.Options(), "POST /users/enter", false, 200},
		{unguarded.Options(), "POST /confirm", true, 422},
		{unguarded.Options(), "GET /users/secret", true, 423},
		{bearer.Options(), "POST /in", false, 422},
		{bearer.Options(), "POST /enter", false, 200},
		{bearer.Options(), "POST /out", true, 200},
		{bearer.Options(), "GET /secret", true, 423},
	} {
		if words, status := asked(t, moved(c.options), c.request, c.acting); words != "" || status != c.status {
			t.Errorf("%s answers %d and reports %q", c.request, status, words)
		}
	}
	users := tokenClient(t, &people.User{ID: 1}, func(route *routing.Router) {
		route.Post("/issue", calls.Issue)
		route.Get("/list", calls.List)
	})
	users.Post("/api/issue", nil).AssertOK()
	users.Get("/api/list").AssertOK()
	admins := tokenClient(t, &people.Admin{ID: 1}, func(route *routing.Router) {
		route.Post("/issue", calls.IssueAdmin)
		route.Get("/list", calls.ListAdmin)
		route.Get("/find", calls.FindAdmin)
		route.Post("/revoke", calls.RevokeAdmin)
	})
	admins.Post("/api/issue", nil).AssertOK()
	admins.Get("/api/list").AssertOK()
	admins.Get("/api/find").AssertOK()
	admins.Post("/api/revoke", nil).AssertOK()
}
