package oracle_test

import (
	"encoding/json/v2"
	"log/slog"
	"net/url"
	"strings"
	"testing"

	"go.laravel.com"
	"go.laravel.com/config"
	"go.laravel.com/db"
	"go.laravel.com/db/sqlite"
	"go.laravel.com/laraveltest"
	"go.laravel.com/routing"
	"go.laravel.com/slack"
	"go.laravel.com/web"

	"example.com/app/event/markup"
)

// The reports of slackmarkup aren't an area of the oracle: the framework sends the text as it
// is and says nothing, so they are in words of ours, and this test reads what a message
// holds when the text of another is a mention of the channel.

const mention = "<!channel>"

// mentions reports whether the JSON of a message with text mentions the channel.
func mentions(t *testing.T, text slack.Markdown) bool {
	t.Helper()
	body, err := json.Marshal(slack.Message{Text: text})
	if err != nil {
		t.Fatal(err)
	}
	var message struct {
		Text string `json:"text"`
	}
	if err := json.Unmarshal(body, &message); err != nil {
		t.Fatal(err)
	}

	return strings.Contains(message.Text, mention)
}

// TestSlackReadsTheTextOfOthersAsMarkup runs each case of package markup. A message of
// Reported mentions the channel for a name that says so.
func TestSlackReadsTheTextOfOthersAsMarkup(t *testing.T) {
	order := func() *markup.Order {
		return &markup.Order{CustomerName: mention, Email: mention, Reason: mention}
	}
	for _, c := range markup.Reported {
		file, line := startOf(c)
		if len(wantsAt(t, file, line)) == 0 {
			t.Errorf("the case at line %d has no want", line)
		}
		if !mentions(t, c(order())) {
			t.Errorf("the case at line %d mentions nobody: %q", line, c(order()))
		}
	}
	// The second to the fourth of Silent escape the name.
	for _, c := range markup.Silent[1:4] {
		if mentions(t, c(order(), markup.Row{})) {
			t.Errorf("an escaped name mentions the channel: %q", c(order(), markup.Row{}))
		}
	}
	for path, handler := range map[string]func(*web.Request) *web.Response{"/handle": markup.Handle, "/store": markup.Store} {
		client := laraveltest.New(t, laravel.Options{
			Config: appConfig(), Drivers: []db.Driver{sqlite.Driver}, Logger: slog.New(slog.DiscardHandler),
			Routes: laravel.Routes{API: func(route *routing.Router, _ *config.Config) { route.Post(path, handler) }},
		})
		input := url.Values{"customer": {mention}, "Customer": {mention}}
		markup.Sent = ""
		client.PostBody("/api"+path, "application/x-www-form-urlencoded", []byte(input.Encode()))
		if !mentions(t, markup.Sent) {
			t.Errorf("%s sends %q", path, markup.Sent)
		}
	}
}
