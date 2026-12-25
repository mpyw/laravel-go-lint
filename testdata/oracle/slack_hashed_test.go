package oracle_test

import (
	"log/slog"
	"slices"
	"testing"

	"go.laravel.com"
	"go.laravel.com/config"
	"go.laravel.com/db"
	"go.laravel.com/db/sqlite"
	"go.laravel.com/httpclienttest"
	"go.laravel.com/laraveltest"
	"go.laravel.com/notification"
	"go.laravel.com/routing"
	"go.laravel.com/slack"

	"example.com/app/event/hashed"
)

// TestAClickOnANameWithAHashRunsNothing posts a button of each action of
// package hashed to Slack, and clicks each as Slack does. The application lists
// them all. Those with a want must not run.
func TestAClickOnANameWithAHashRunsNothing(t *testing.T) {
	o := laravel.Options{
		Routes: laravel.Routes{API: func(route *routing.Router, _ *config.Config) {
			route.Handle("POST /slack/interactions", slack.Interactions{})
		}},
		Config:       appConfig(),
		Drivers:      []db.Driver{sqlite.Driver},
		Logger:       slog.New(slog.DiscardHandler),
		SlackActions: slices.Clone(hashed.Actions),
	}
	o.Config.Queue.Default = "sync"
	o.Config.Slack.BotToken, o.Config.Slack.SigningSecret = "xoxb-app", signingSecret
	client := laraveltest.New(t, o)
	api := httpclienttest.New(client).Respond("slack.com/api/*", httpclienttest.JSON(map[string]any{"ok": true}))

	var elements []slack.Element
	for _, action := range hashed.Actions {
		elements = append(elements, slack.Button{Label: typeOf(action), Action: action})
	}
	message := slack.Message{Text: "Hello", Blocks: []slack.Block{slack.Actions{Elements: elements}}}
	routes := notification.Routes{"slack": slack.Route{Channel: "C1"}}
	if err := notification.Send(client.Context(), posted{message}, routes); err != nil {
		t.Fatal(err)
	}
	type payload struct {
		Blocks []struct {
			Elements []struct {
				ActionID string `json:"action_id"`
				Value    string `json:"value"`
			} `json:"elements"`
		} `json:"blocks"`
	}
	sent, err := api.Sent()[0].JSON[payload]()
	if err != nil {
		t.Fatal(err)
	}
	// The wants are at the ActionName methods of these.
	reported := map[string]any{"hashed.Refund": hashed.Refund.ActionName, "hashed.Assign": (*hashed.Assign).ActionName}
	for i, element := range sent.Blocks[0].Elements {
		name := typeOf(hashed.Actions[i])
		hashed.Ran = nil
		client.Do(clickOn(t, map[string]any{"type": "button", "action_id": element.ActionID, "value": element.Value})).AssertOK()
		wanted := false
		if method := reported[name]; method != nil {
			file, line := declOf(t, method)
			wanted = len(wantsAt(t, file, line)) > 0
		}
		if ran := len(hashed.Ran) > 0; ran == wanted {
			t.Errorf("a click on %s runs %v, and an analyzer says that it does nothing: %t", name, hashed.Ran, wanted)
		}
	}
}
