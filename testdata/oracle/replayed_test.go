package oracle_test

import (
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
	"go.laravel.com/mailtest"
	"go.laravel.com/smstest"
	"go.laravel.com/workflow"

	"example.com/app/queue/replayed"
)

// TestWorkOutsideAStepRunsAgain runs each workflow of package replayed to its end, over
// its sleeps. One with a want sends each message that has one twice or more, and one of the
// right ones sends once at most.
func TestWorkOutsideAStepRunsAgain(t *testing.T) {
	for i, flow := range slices.Concat(replayed.Cases, replayed.Right) {
		t.Run(fmt.Sprintf("%T", flow), func(t *testing.T) {
			options := laravel.Options{Config: appConfig(), Drivers: []db.Driver{sqlite.Driver}, Logger: slog.New(slog.DiscardHandler), Workflows: []any{flow}}
			options.Config.Queue.Default = "sync"
			client := laraveltest.New(t, options)
			emails, texts := mailtest.New(client), smstest.New(client)
			ctx := client.Context()
			for _, statement := range []string{"create table stats (id integer primary key, count integer not null, marked integer not null default 0)", "insert into stats (id, count) values (1, 0)"} {
				if _, err := db.Exec(ctx, statement); err != nil {
					t.Fatal(err)
				}
			}
			client.Freeze()
			id, err := workflow.Start(ctx, flow)
			if err != nil {
				t.Fatal(err)
			}
			for range 5 {
				client.Travel(48 * time.Hour)
				if err := workflow.From(ctx).Advance(ctx, id, nil); err != nil {
					t.Fatal(err)
				}
			}
			// A want in the Handle of a workflow says that it sends again.
			method, _ := reflect.TypeOf(flow).MethodByName("Handle")
			file, line := placeOf(method.Func.Interface())
			wants := len(wantsWithin(t, file, line))
			if (wants > 0) != (i < len(replayed.Cases)) {
				t.Errorf("there are %d wants in the Handle", wants)
			}
			sent := []int{len(emails.Emails()), len(emails.QueuedEmails()), len(texts.Sent()), len(texts.Queued())}
			t.Log(sent)
			again := 0
			for _, n := range sent {
				if n > 1 {
					again++
				}
			}
			if again != wants {
				t.Errorf("%v messages are sent, and %d of them have a report", sent, wants)
			}
		})
	}
}
