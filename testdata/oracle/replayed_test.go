package oracle_test

import (
	"context"
	"fmt"
	"log/slog"
	"reflect"
	"slices"
	"testing"
	"time"

	"go.laravel.com"
	"go.laravel.com/db"
	"go.laravel.com/db/sqlite"
	"go.laravel.com/laraveltest"
	"go.laravel.com/mail"
	"go.laravel.com/model"
	"go.laravel.com/workflow"

	"example.com/app/queue/replayed"
)

// counted is a mail.Transport that counts the emails.
type counted struct{ sent *int }

func (c counted) Send(context.Context, *mail.Email) error {
	*c.sent++

	return nil
}

// TestWorkOutsideAStepRunsAgain runs each workflow of package replayed to its end, over
// the sleeps and the waits of each. One with a want does its work twice or more.
func TestWorkOutsideAStepRunsAgain(t *testing.T) {
	for i, flow := range slices.Concat(replayed.Cases, replayed.Right) {
		t.Run(fmt.Sprintf("%T", flow), func(t *testing.T) {
			sent := 0
			options := laravel.Options{Config: appConfig(), Drivers: []db.Driver{sqlite.Driver}, Logger: slog.New(slog.DiscardHandler), Workflows: []any{flow}, Mailers: map[string]mail.Transport{"count": counted{&sent}}}
			options.Config.Mail.Mailer = "count"
			options.Config.Queue.Default = "sync"
			client := laraveltest.New(t, options)
			ctx := client.Context()
			for _, statement := range []string{"create table stats (id integer primary key, count integer not null, marked integer not null default 0, winner_id integer, owner_id integer not null default 0)", "insert into stats (id, count) values (1, 0)"} {
				if _, err := db.Exec(ctx, statement); err != nil {
					t.Fatal(err)
				}
			}
			client.Freeze()
			id, err := workflow.Start(ctx, flow)
			if err != nil {
				t.Fatal(err)
			}
			for range 10 {
				_, _ = workflow.Resume(ctx, replayed.Approved, true)
				client.Travel(48 * time.Hour)
				if err := workflow.From(ctx).Advance(ctx, id, nil); err != nil {
					t.Fatal(err)
				}
			}
			stat, err := model.Find[replayed.Stat](ctx, 1)
			if err != nil {
				t.Fatal(err)
			}
			count := int(stat.Count)
			name := reflect.TypeOf(flow).Name()
			// A want in the Handle of a workflow says that it does its work again.
			method, _ := reflect.TypeOf(flow).MethodByName("Handle")
			file, line := placeOf(method.Func.Interface())
			if wants := len(wantsWithin(t, file, line)); wants != map[bool]int{true: 1}[i < len(replayed.Cases)] {
				t.Errorf("%d wants in the Handle of %s", wants, name)
			}
			done := sent + count
			t.Log(name, done)
			if i < len(replayed.Cases) {
				if done < 2 {
					t.Errorf("the analyzer reports the workflow, which does its work %d times", done)
				}
			} else if done > 1 && name != "Looping" {
				t.Errorf("the workflow does its work %d times, and has no report", done)
			}
		})
	}
}
