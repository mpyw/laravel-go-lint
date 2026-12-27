package oracle_test

import (
	"context"
	"log/slog"
	"regexp"
	"strings"
	"testing"
	"time"

	"go.laravel.com"
	"go.laravel.com/config"
	"go.laravel.com/db"
	"go.laravel.com/db/sqlite"
	"go.laravel.com/laraveltest"
	"go.laravel.com/queue"
	"go.laravel.com/routing"
	"go.laravel.com/slack"

	"example.com/app/event/configured"
	"example.com/app/event/configured/actions"
)

// defaultsRE finds the action's type in a want on its JobOptions.
var defaultsRE = regexp.MustCompile(`^([\w.]+) runs with the default options`)

// lanes is a queue driver that keeps the names of the queues that it is given jobs for.
type lanes struct {
	line
	names []string
}

func (l *lanes) Push(_ context.Context, name string, _ []byte, _ time.Duration) error {
	l.names = append(l.names, name)

	return nil
}

// TestAClickIgnoresTheOptionsOfAnAction clicks a button of each action of package
// configured, which the application lists. All with a JobOptions ask for the queue
// slow. Those with a want must go to the default queue, as those without options do.
func TestAClickIgnoresTheOptionsOfAnAction(t *testing.T) {
	queues := &lanes{}
	o := configured.Options(laravel.Routes{API: func(route *routing.Router, _ *config.Config) {
		route.Handle("POST /slack/interactions", slack.Interactions{})
	}})
	o.Config, o.Drivers, o.Logger = appConfig(), []db.Driver{sqlite.Driver}, slog.New(slog.DiscardHandler)
	o.QueueConnections = map[string]queue.Connection{"lanes": {Driver: queues, Queue: "default"}}
	o.Config.Queue.Default = "lanes"
	o.Config.Slack.BotToken, o.Config.Slack.SigningSecret = "xoxb-app", signingSecret
	client := laraveltest.New(t, o)

	ignored := map[string]bool{}
	for _, fn := range []any{configured.Options, configured.Package.Register} {
		file, line := placeOf(fn)
		for _, want := range wantsWithin(t, file, line) {
			ignored[defaultsRE.FindStringSubmatch(strings.NewReplacer(`\`, "", "^", "").Replace(want.String()))[1]] = true
		}
	}
	if len(ignored) != 6 {
		t.Fatalf("there are wants for %v, not for six actions", ignored)
	}
	plain := map[string]bool{"actions.Plain": true, "actions.Styled": true, "actions.Shared": true}
	for _, action := range append(append(o.SlackActions, actions.All...), actions.Used...) {
		queues.names = nil
		name := typeOf(action)
		id := "example.com/app/event/configured/" + name
		client.Do(clickOn(t, map[string]any{"type": "button", "action_id": id + "#", "value": "{}"})).AssertOK()
		want := "slow"
		if ignored[name] || plain[name] {
			want = "default"
		}
		if len(queues.names) != 1 || queues.names[0] != want {
			t.Errorf("a click on %s goes to the queues %v, not to %s", name, queues.names, want)
		}
	}
}
