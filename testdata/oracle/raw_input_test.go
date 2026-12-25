package oracle_test

import (
	"fmt"
	"log/slog"
	"net/url"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"testing/fstest"

	"go.laravel.com"
	"go.laravel.com/config"
	"go.laravel.com/db"
	"go.laravel.com/db/sqlite"
	"go.laravel.com/laraveltest"
	"go.laravel.com/mailtest"
	"go.laravel.com/routing"
	"go.laravel.com/web"

	"example.com/app/web/raw/holes"
	"example.com/app/web/raw/safe"
)

// The reports of rawinput aren't an area of the oracle: the framework takes each text as it
// is and says nothing, so they are in words of ours, and this test sends each case a text
// that gets out of its place when the framework lets it.

// intruders are the texts that a visitor sends to each kind of case, and escaped tells that
// one of them got out of its place.
var intruders = map[string][]string{
	// No function of SQLite has the name, so only SQL that calls it fails for it.
	"Queries":  {"intruder()", "' || intruder() || '", "' or intruder() or '"},
	"Commands": {"a; echo intruder; echo", "a'; echo intruder; echo '"},
	"Pages":    {"<script>intruder</script>"},
	"Mails":    {"<script>intruder</script>"},
	"Files":    {"/../../secret.txt", "../secret.txt", "../../secret.txt"},
}

// intrudes sends each text to a handler, by every way that a request has, and reports
// whether one gets out of its place.
func intrudes(t *testing.T, kind string, handler func(*web.Request) *web.Response) bool {
	t.Helper()
	base := t.TempDir()
	for _, folder := range []string{"exports", "storage/app"} {
		if err := os.MkdirAll(filepath.Join(base, folder), 0o755); err != nil {
			t.Fatal(err)
		}
	}
	if err := os.WriteFile(filepath.Join(base, "secret.txt"), []byte("intruder"), 0o600); err != nil {
		t.Fatal(err)
	}
	found := false
	for _, text := range intruders[kind] {
		settings := appConfig()
		settings.App.BasePath = base
		client := laraveltest.New(t, laravel.Options{
			Config: settings, Drivers: []db.Driver{sqlite.Driver}, Logger: slog.New(slog.DiscardHandler),
			Views: fstest.MapFS{"page.html": {Data: []byte("<h1>{{.Name}}</h1>")}, "users.html": {Data: []byte("{{.name}}")}},
			Routes: laravel.Routes{API: func(route *routing.Router, _ *config.Config) {
				route.Post("/case", handler)
			}},
		})
		emails := mailtest.New(client)
		ctx := client.Context()
		for _, statement := range []string{
			"create table users (id integer primary key, name text)",
			"insert into users (name) values ('a'), ('b')",
		} {
			if _, err := db.Exec(ctx, statement); err != nil {
				t.Fatal(err)
			}
		}
		// A form with a rule for sort takes only a name of a column there.
		for _, sort := range []string{text, "id"} {
			input := url.Values{"name": {text}, "sort": {sort}}
			answer := client.WithHeader("User-Agent", text).WithHeader("Referer", text).
				PostBody("/api/case?"+input.Encode(), "application/x-www-form-urlencoded", []byte(input.Encode()))
			body := answer.Body
			switch kind {
			case "Queries":
				found = found || answer.Cause != nil && strings.Contains(answer.Cause.Error(), "no such function: intruder")
			case "Commands":
				found = found || slices.Contains(strings.Split(body, "\n"), "intruder")
			case "Pages":
				found = found || strings.Contains(body, text) && strings.HasPrefix(answer.Header.Get("Content-Type"), "text/html")
			case "Mails":
				sent := emails.Emails()
				if len(sent) == 0 {
					t.Fatalf("no email is sent, and the response is %q", body)
				}
				found = found || strings.Contains(sent[len(sent)-1].HTML, text)
			case "Files":
				found = found || body == "intruder"
			}
		}
	}

	return found
}

// TestATextOfARequestIsReadAsCode runs each case of packages holes and safe. The text of a
// request must get out of its place in one with a want, and in none that has the fix of a
// report, or that checks the text.
func TestATextOfARequestIsReadAsCode(t *testing.T) {
	type handlers = []func(*web.Request) *web.Response
	for kind, groups := range map[string][2]handlers{
		"Queries": {holes.Queries, safe.Queries}, "Commands": {holes.Commands, safe.Commands}, "Pages": {holes.Pages, safe.Pages},
		"Mails": {holes.Mails, safe.Mails}, "Files": {holes.Files, safe.Files},
	} {
		for i, group := range groups {
			for _, handler := range group {
				file, line := declOf(t, handler)
				t.Run(fmt.Sprintf("%s:%s:%d", kind, filepath.Base(file), line), func(t *testing.T) {
					wants := wantsWithin(t, file, line)
					if reported := len(wants) > 0; reported != (i == 0) {
						t.Errorf("the case has the wants %v", wants)
					}
					if got := intrudes(t, kind, handler); got != (i == 0) {
						t.Errorf("a text of the request gets out of its place: %t", got)
					}
				})
			}
		}
	}
	t.Run("Handler", func(t *testing.T) {
		file, line := declOf(t, holes.Handler)
		if len(wantsWithin(t, file, line)) != 1 || !intrudes(t, "Queries", holes.Handler()) {
			t.Error("the handler that a function makes has no report, or no hole")
		}
	})
}
