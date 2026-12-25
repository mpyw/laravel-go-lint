package oracle_test

import (
	"context"
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"net/url"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"testing"
	"time"

	"go.laravel.com"
	"go.laravel.com/config"
	"go.laravel.com/db"
	"go.laravel.com/db/sqlite"
	"go.laravel.com/httpclienttest"
	"go.laravel.com/laraveltest"
	"go.laravel.com/notification"
	"go.laravel.com/routing"
	"go.laravel.com/slack"

	"example.com/app/event/clicked"
	"example.com/app/event/clicked/above"
	"example.com/app/event/clicked/actions"
	"example.com/app/event/clicked/billing"
	"example.com/app/event/clicked/empty"
	"example.com/app/event/clicked/routed"
)

const signingSecret = "secret"

// unlistedRE finds the action's type in a want of slackaction.
var unlistedRE = regexp.MustCompile(`application has ([\w.]+)`)

// TestAClickOnAnUnlistedActionDoesNothing posts the buttons and menus of each application
// to Slack, and clicks each as Slack does. The action must run, but for one that a want
// names, which must run once the application lists it.
func TestAClickOnAnUnlistedActionDoesNothing(t *testing.T) {
	for _, app := range []struct {
		name     string
		options  func(laravel.Routes) laravel.Options
		elements []slack.Element
		// wants are the functions that hold the wants.
		wants []any
	}{
		{"clicked", clicked.Options, clicked.Elements(), []any{clicked.Options, clicked.Elements}},
		{"routed", routed.Options, billing.Elements, []any{routed.Options}},
		{"empty", empty.Options, empty.Elements(), []any{empty.Elements}},
		{"above", above.Options, above.Elements(), []any{above.Elements}},
	} {
		unlisted := map[string]bool{}
		for _, fn := range app.wants {
			file, line := placeOf(fn)
			for _, want := range wantsAt(t, file, line) {
				unlisted[unlistedRE.FindStringSubmatch(strings.ReplaceAll(want.String(), `\`, ""))[1]] = true
			}
		}
		if len(unlisted) == 0 {
			t.Fatalf("%s has no want", app.name)
		}
		var missing []slack.Action
		for _, element := range app.elements {
			if action := actionOf(element); unlisted[typeOf(action)] {
				missing = append(missing, action)
			}
		}
		t.Run(app.name, func(t *testing.T) { click(t, app.options, nil, app.elements, unlisted) })
		t.Run(app.name+" with the fix", func(t *testing.T) { click(t, app.options, missing, app.elements, nil) })
	}
}

// actionOf is the action of a button or a menu, or nil.
func actionOf(element slack.Element) slack.Action {
	switch element := element.(type) {
	case slack.Button:
		return element.Action
	case slack.UsersSelect:
		return element.Action
	case slack.ConversationsSelect:
		return element.Action
	case slack.Select:
		return element.Options[0].Action
	}

	return nil
}

func typeOf(action slack.Action) string { return strings.TrimPrefix(fmt.Sprintf("%T", action), "*") }

// click clicks each of elements on an application that lists more beside its own
// actions. Those of unlisted must not run, and all others must.
func click(t *testing.T, options func(laravel.Routes) laravel.Options, more []slack.Action, elements []slack.Element, unlisted map[string]bool) {
	t.Helper()
	o := options(laravel.Routes{API: func(route *routing.Router, _ *config.Config) {
		route.Handle("POST /slack/interactions", slack.Interactions{})
	}})
	o.Config, o.Drivers, o.Logger = appConfig(), []db.Driver{sqlite.Driver}, slog.New(slog.DiscardHandler)
	o.Config.Queue.Default = "sync"
	o.Config.Slack.BotToken, o.Config.Slack.SigningSecret = "xoxb-app", signingSecret
	o.SlackActions = slices.Concat(o.SlackActions, more)
	client := laraveltest.New(t, o)
	api := httpclienttest.New(client).Respond("slack.com/api/*", httpclienttest.JSON(map[string]any{"ok": true}))

	// One message has room for 25 of them, and Slack isn't asked.
	message := slack.Message{Text: "Hello", Blocks: []slack.Block{slack.Actions{Elements: elements}}}
	routes := notification.Routes{"slack": slack.Route{Channel: "C1"}}
	if err := notification.Send(client.Context(), posted{message}, routes); err != nil {
		t.Fatal(err)
	}
	type payload struct {
		Blocks []struct {
			Elements []struct {
				Type     string `json:"type"`
				ActionID string `json:"action_id"`
				Value    string `json:"value"`
				Options  []struct {
					Value string `json:"value"`
				} `json:"options"`
			} `json:"elements"`
		} `json:"blocks"`
	}
	sent, err := api.Sent()[0].JSON[payload]()
	if err != nil {
		t.Fatal(err)
	}
	for i, element := range sent.Blocks[0].Elements {
		name := typeOf(actionOf(elements[i]))
		// The analyzer says nothing of these two, whose names it can't read.
		if name == "actions.Computed" || name == "actions.Counted" || actionOf(elements[i]) == nil {
			continue
		}
		used := map[string]any{"type": element.Type, "action_id": element.ActionID, "value": element.Value, "selected_user": "U2", "selected_conversation": "C2"}
		if len(element.Options) > 0 {
			used["selected_option"] = map[string]any{"value": element.Options[0].Value}
		}
		actions.Ran = nil
		client.Do(clickOn(t, used)).AssertOK()
		if ran := len(actions.Ran) > 0; ran == unlisted[name] {
			t.Errorf("a click on %s runs %v, and an analyzer says that it does nothing: %t", name, actions.Ran, unlisted[name])
		}
	}
}

// posted is a notification with a message for Slack.
type posted struct{ message slack.Message }

func (p posted) Messages(context.Context, notification.Routes) (notification.Messages, error) {
	return notification.Messages{Channels: []any{p.message}}, nil
}

// clickOn is the signed request that Slack sends for a click on an element.
func clickOn(t *testing.T, used map[string]any) *http.Request {
	t.Helper()
	data, err := json.Marshal(map[string]any{
		"type":      "block_actions",
		"user":      map[string]any{"id": "U1", "team_id": "T1"},
		"container": map[string]any{"channel_id": "C1", "message_ts": "1.2"},
		"actions":   []any{used},
	})
	if err != nil {
		t.Fatal(err)
	}
	body := url.Values{"payload": {string(data)}}.Encode()
	timestamp := strconv.FormatInt(time.Now().Unix(), 10)
	mac := hmac.New(sha256.New, []byte(signingSecret))
	mac.Write([]byte("v0:" + timestamp + ":" + body))
	r := httptest.NewRequest(http.MethodPost, "/api/slack/interactions", strings.NewReader(body))
	r.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	r.Header.Set("X-Slack-Request-Timestamp", timestamp)
	r.Header.Set("X-Slack-Signature", "v0="+hex.EncodeToString(mac.Sum(nil)))

	return r
}
