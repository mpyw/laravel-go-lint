package oracle_test

import (
	"fmt"
	"go/ast"
	"go/parser"
	"go/token"
	"log/slog"
	"net/http"
	"net/url"
	"regexp"
	"slices"
	"testing"

	"go.laravel.com"
	"go.laravel.com/auth"
	"go.laravel.com/config"
	"go.laravel.com/db"
	"go.laravel.com/db/sqlite"
	"go.laravel.com/laraveltest"
	"go.laravel.com/webtest"

	"example.com/app/event/authorized"
	"example.com/app/event/subscribed"
	"example.com/app/event/tenanted"
)

// subscriptionWants returns the wants of a case: those in its options, in a function
// literal in there, and in its callback.
func subscriptionWants(t *testing.T, options func() laravel.Options, callback string) (wants []*regexp.Regexp) {
	file, line := placeOf(options)
	fset := token.NewFileSet()
	f, err := parser.ParseFile(fset, file, nil, 0)
	if err != nil {
		t.Fatal(err)
	}
	startOf := func(n ast.Node) int { return fset.Position(n.Pos()).Line }
	ast.Inspect(f, func(n ast.Node) bool {
		switch n := n.(type) {
		case *ast.FuncDecl:
			if n.Name.Name != callback {
				return true
			}
		case *ast.FuncLit:
			if startOf(n) != line {
				return true
			}
		default:
			return true
		}
		ast.Inspect(n, func(n ast.Node) bool {
			switch n.(type) {
			case *ast.FuncDecl, *ast.FuncLit:
				wants = append(wants, wantsAt(t, file, startOf(n))...)
			}

			return true
		})

		return false
	})

	return wants
}

// subscribe asks an application to authorize a signed-in user on a channel. The order and
// the article 1, whose slug is first, are there.
func subscribe(t *testing.T, options laravel.Options, path, channel string) *webtest.Response {
	t.Helper()
	options.Config = appConfig()
	options.Config.Broadcasting.Connection = "reverb"
	reverb := options.Config.Broadcasting.Connections["reverb"]
	reverb.AppID, reverb.Key, reverb.Secret = "app", "key", "secret"
	options.Config.Broadcasting.Connections["reverb"] = reverb
	options.Drivers = []db.Driver{sqlite.Driver}
	options.Logger = slog.New(slog.DiscardHandler)
	more := options.Middleware
	options.Middleware = func(m *laravel.Middleware, cfg *config.Config) {
		m.Web.Append(auth.Session[subscribed.User]{})
		if more != nil {
			more(m, cfg)
		}
	}
	client := laraveltest.New(t, options)
	for _, table := range []string{"orders", "articles"} {
		for _, statement := range []string{"create table " + table + " (id integer primary key, slug text not null)", "insert into " + table + " values (1, 'first')"} {
			if _, err := db.Exec(client.Context(), statement); err != nil {
				t.Fatal(err)
			}
		}
	}

	return client.ActingAs(&subscribed.User{ID: 1}).Post(path, url.Values{"socket_id": {"123.456"}, "channel_name": {channel}})
}

// TestAMiddlewareGivesAChannelItsParameter shows why package tenanted has no report.
func TestAMiddlewareGivesAChannelItsParameter(t *testing.T) {
	for i, options := range tenanted.Applications() {
		channel := []string{"private-rooms", "private-orders"}[i]
		if res := subscribe(t, options, "/broadcasting/auth", channel); res.Status != http.StatusOK {
			t.Errorf("a subscription to %s gets the status %d: %s", channel, res.Status, res.Body)
		}
	}
}

// TestNoOneSubscribesToAReportedChannel subscribes a signed-in user to the channel of
// each case. One with a want must be refused, though its order is there, and one without
// must be granted.
func TestNoOneSubscribesToAReportedChannel(t *testing.T) {
	for i, c := range slices.Concat(subscribed.Cases, authorized.Cases) {
		t.Run(fmt.Sprintf("%d:%s", i, c.Subscribe), func(t *testing.T) {
			path := "/broadcasting/auth"
			if c.Path != "" {
				path = c.Path
			}
			want := http.StatusOK
			if len(subscriptionWants(t, c.Options, c.Callback)) > 0 {
				want = http.StatusForbidden
			}
			if res := subscribe(t, c.Options(), path, c.Subscribe); res.Status != want {
				t.Errorf("a subscription to %s gets the status %d, and the reports say %d: %s", c.Subscribe, res.Status, want, res.Body)
			}
		})
	}
}
