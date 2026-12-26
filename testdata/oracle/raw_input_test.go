package oracle_test

import (
	"encoding/json/v2"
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
	"go.laravel.com/webtest"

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
	"Messages": {"<!channel>"},
	"Files":    {"/../../secret.txt", "../secret.txt", "../../secret.txt"},
}

// visited makes an application in the folder base with the handler, and with users of the
// names that values lists.
func visited(t *testing.T, base string, handler func(*web.Request) *web.Response, values string) *laraveltest.Client {
	t.Helper()
	settings := appConfig()
	settings.App.BasePath = base
	client := laraveltest.New(t, laravel.Options{
		Config: settings, Drivers: []db.Driver{sqlite.Driver}, Logger: slog.New(slog.DiscardHandler),
		Views: fstest.MapFS{"page.html": {Data: []byte("<h1>{{.Name}}</h1>")}, "users.html": {Data: []byte("{{.name}}")}},
		Routes: laravel.Routes{API: func(route *routing.Router, _ *config.Config) {
			route.Post("/case", handler)
		}},
	})
	for _, statement := range []string{
		"create table users (id integer primary key, name text)",
		"insert into users (name) values " + values,
	} {
		if _, err := db.Exec(client.Context(), statement); err != nil {
			t.Fatal(err)
		}
	}

	return client
}

// send posts the inputs called name and sort, in the query string and in the body.
func send(client *laraveltest.Client, name, sort string) *webtest.Response {
	input := url.Values{"name": {name}, "sort": {sort}}

	return client.PostBody("/api/case?"+input.Encode(), "application/x-www-form-urlencoded", []byte(input.Encode()))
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
		client := visited(t, base, handler, "('a'), ('b')")
		emails := mailtest.New(client)
		// A form with a rule for sort takes only a name of a column there.
		for _, sort := range []string{text, "id"} {
			answer := send(client.WithHeader("User-Agent", text).WithHeader("Referer", text), text, sort)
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
			case "Messages":
				// The answer is the JSON that Slack gets.
				var message any
				if err := json.Unmarshal([]byte(body), &message); err != nil {
					t.Fatal(err)
				}
				found = found || strings.Contains(fmt.Sprint(message), text)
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
		"Mails": {holes.Mails, safe.Mails}, "Files": {holes.Files, safe.Files}, "Messages": {holes.Messages, safe.Messages},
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

// TestTheFixOfATextAnswersAsBefore sends an ordinary text to a case and to the one with its
// fix. Both must give the same answer and leave the same rows. The other text must give
// another result, so that the text matters.
func TestTheFixOfATextAnswersAsBefore(t *testing.T) {
	type handler = func(*web.Request) *web.Response
	result := func(handler handler, text string) string {
		client := visited(t, t.TempDir(), handler, "('b'), ('a'), ('b')")
		answer := send(client, text, text)
		if answer.Status != 200 {
			t.Fatalf("the answer to %q is %d: %v", text, answer.Status, answer.Cause)
		}
		left, err := db.Select[holes.User](client.Context(), "select * from users")
		if err != nil {
			t.Fatal(err)
		}

		return fmt.Sprint(answer.Body, left)
	}
	for name, c := range map[string]struct {
		hole, fix   handler
		text, other string
	}{
		"Bound":          {holes.Quoted, safe.Bound, "b", "a"},
		"Contained":      {holes.Contained, safe.Contained, "b", "a"},
		"Compared":       {holes.Compared, safe.Compared, "2", "1"},
		"Raw":            {holes.Raw, safe.Raw, "1", "2"},
		"Native":         {holes.Native, safe.Native, "b", "a"},
		"Switched":       {holes.Sorted, safe.Switched, "name", "id"},
		"Counted":        {holes.Counted, safe.Counted, "1", "0"},
		"CountedBetween": {holes.CountedBetween, safe.CountedBetween, "2", "1"},
		"In":             {holes.Unquoted, safe.In, "1,3", "2"},
		"Run":            {holes.Echo, safe.Run, "b", "a"},
	} {
		t.Run(name, func(t *testing.T) {
			before := result(c.hole, c.text)
			if after := result(c.fix, c.text); after != before {
				t.Errorf("the fix answers %s, and the case %s", after, before)
			}
			if result(c.hole, c.other) == before {
				t.Errorf("%q and %q give the same answer %s", c.text, c.other, before)
			}
		})
	}
}
