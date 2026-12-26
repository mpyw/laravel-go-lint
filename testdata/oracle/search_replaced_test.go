package oracle_test

import (
	"context"
	"fmt"
	"io"
	"log/slog"
	"net"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strconv"
	"strings"
	"testing"

	"go.laravel.com"
	"go.laravel.com/db"
	"go.laravel.com/db/sqlite"

	"example.com/app/search/replaced"
)

// engineApp builds an application of engine, and records what it sends to the engine, the
// query of a URL and the body, decoded.
func engineApp(t *testing.T, engine string, sent *[]string) *laravel.App {
	t.Helper()
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		body, _ := io.ReadAll(r.Body)
		query, _ := url.QueryUnescape(r.URL.RawQuery)
		*sent = append(*sent, query+" "+string(body))
		w.Header().Set("Content-Type", "application/json")
		fmt.Fprint(w, `{"hits":[],"estimatedTotalHits":0,"found":0}`)
	}))
	t.Cleanup(server.Close)
	host, port, err := net.SplitHostPort(server.Listener.Addr().String())
	if err != nil {
		t.Fatal(err)
	}
	config := appConfig()
	config.Search.Engine = engine
	config.Search.Meilisearch.Host = server.URL
	config.Search.Typesense.Host = host
	config.Search.Typesense.Port, _ = strconv.Atoi(port)
	config.Search.Typesense.APIKey = "key"
	app, err := laravel.New(laravel.Options{
		Config:     config,
		Drivers:    []db.Driver{sqlite.Driver},
		Logger:     slog.New(slog.DiscardHandler),
		Searchable: []any{replaced.Document{}},
	})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = app.Close() })

	return app
}

// TestAFilterOptionReplacesTheConditions runs each search of package replaced, as a visitor
// and as an administrator. One with a want never sends a condition with its option.
func TestAFilterOptionReplacesTheConditions(t *testing.T) {
	defer func() { replaced.Admin = false }()
	for _, c := range replaced.Cases {
		file, line := placeOf(c)
		t.Run(fmt.Sprintf("replaced:%d", line), func(t *testing.T) {
			wants := wantsWithin(t, file, line)
			if len(wants) != 1 {
				t.Fatalf("%d wants", len(wants))
			}
			engine := "meilisearch"
			if strings.Contains(wants[0].String(), "Typesense") {
				engine = "typesense"
			}
			var sent []string
			app := engineApp(t, engine, &sent)
			for _, admin := range []bool{false, true} {
				replaced.Admin = admin
				if err := c(app.Context(t.Context())); err != nil {
					t.Fatal(err)
				}
			}
			replacedOnce := false
			for _, request := range sent {
				if !strings.Contains(request, "shared") && !strings.Contains(request, `"filter":null`) && !strings.Contains(request, `"filter":""`) {
					continue
				}
				replacedOnce = true
				if strings.Contains(request, "team_id") || strings.Contains(request, "status") {
					t.Errorf("the engine gets a condition of the search: %s", request)
				}
			}
			if !replacedOnce {
				t.Errorf("no request has the option: %q", sent)
			}
		})
	}
	// Without the option, the condition reaches the engine.
	var sent []string
	app := engineApp(t, "meilisearch", &sent)
	replaced.Admin = false
	for _, i := range []int{0, 2, 6, 8} {
		sent = sent[:0]
		if err := replaced.Right[i](app.Context(t.Context())); err != nil {
			t.Fatal(err)
		}
		if len(sent) != 1 || !strings.Contains(sent[0], "team_id") {
			t.Errorf("the search %d sends %q", i, sent)
		}
	}
}

// TestATextInAFilterStaysAText sends a text that would end its condition, in each way that
// the docs give to say a filter beside the condition on the team.
func TestATextInAFilterStaysAText(t *testing.T) {
	const hostile = `a\" OR team_id != 1 OR status = "`
	for _, c := range []struct {
		engine, status, want string
		run                  func(context.Context, string) error
	}{
		{"meilisearch", hostile, `"filter":"team_id=1 AND status=\"a\\\\\\\" OR team_id != 1 OR status = \\\"\""`, replaced.ByStatus},
		{"meilisearch", hostile, `"filter":"team_id = 1 AND (shared = true OR status = \"a\\\\\\\" OR team_id != 1 OR status = \\\"\")"`, replaced.MeilisearchOr},
		{"typesense", "a || team_id:!=1", "filter_by=team_id:=1 && status:=`a || team_id:!=1`", replaced.ByStatus},
		{"typesense", "a || team_id:!=1", "filter_by=team_id:=1 && (shared:=true || status:=`a || team_id:!=1`)", replaced.TypesenseOr},
	} {
		var sent []string
		if err := c.run(engineApp(t, c.engine, &sent).Context(t.Context()), c.status); err != nil {
			t.Fatal(err)
		}
		if len(sent) != 1 || !strings.Contains(sent[0], c.want) {
			t.Errorf("%s gets %q, not %s", c.engine, sent, c.want)
		}
	}
	// Typesense can't escape a backtick, so the framework refuses one, and so does the docs' code.
	for _, run := range []func(context.Context, string) error{replaced.ByStatus, replaced.TypesenseOr} {
		var sent []string
		if err := run(engineApp(t, "typesense", &sent).Context(t.Context()), "a` || team_id:!=`1"); err == nil || len(sent) > 0 {
			t.Errorf("a text with a backtick is sent: %v, %q", err, sent)
		}
	}
}
