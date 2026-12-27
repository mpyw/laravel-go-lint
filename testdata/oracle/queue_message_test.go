package oracle_test

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"testing"

	"go.laravel.com"
	"go.laravel.com/db"
	"go.laravel.com/db/sqlite"
	"go.laravel.com/laraveltest"
	"go.laravel.com/mail"
	"go.laravel.com/mailtest"
	"go.laravel.com/queue"
	"go.laravel.com/smstest"

	"example.com/app/event/delayed"
)

// TestAMessageWithADelayIsSentAtOnce runs each case of package delayed with fakes for the
// providers. One with a want must send its message, and queue none, and each other of
// Cases must queue it. Those of Immediate send theirs, as they mean to.
func TestAMessageWithADelayIsSentAtOnce(t *testing.T) {
	check := func(name string, run func(context.Context) error, immediate bool) {
		file, line := placeOf(run)
		t.Run(fmt.Sprintf("%s:%d", name, line), func(t *testing.T) {
			client := laraveltest.New(t, laravel.Options{Config: appConfig(), Drivers: []db.Driver{sqlite.Driver}, Logger: slog.New(slog.DiscardHandler)})
			emails, texts := mailtest.New(client), smstest.New(client)
			if err := run(client.Context()); err != nil {
				t.Fatal(err)
			}
			sent, queued := len(emails.Emails())+len(texts.Sent()), len(emails.QueuedEmails())+len(texts.Queued())
			if sent+queued != 1 {
				t.Fatalf("%d messages are sent, and %d queued", sent, queued)
			}
			reported := len(wantsAt(t, file, line)) > 0
			if (sent == 1) != (reported || immediate) {
				t.Errorf("the message is sent at once: %t, and an analyzer says so: %t", sent == 1, reported)
			}
		})
	}
	for _, run := range delayed.Cases {
		check("Cases", run, false)
	}
	for _, run := range delayed.Immediate {
		check("Immediate", run, true)
	}
}

// refusing is a mail transport whose provider has an outage.
type refusing struct{ sends int }

func (r *refusing) Send(context.Context, *mail.Email) error {
	r.sends++

	return errors.New("the provider is down")
}

// TestAnEmailWithASingleTryIsNotTriedAgain queues the email of each case of
// delayed.Queued, and runs a worker on it, whose provider refuses it. One with a want must
// fail for good on the first error, and each other one must be tried again.
func TestAnEmailWithASingleTryIsNotTriedAgain(t *testing.T) {
	for _, run := range delayed.Queued {
		file, at := placeOf(run)
		t.Run(fmt.Sprintf("Queued:%d", at), func(t *testing.T) {
			provider := &refusing{}
			options := laravel.Options{
				Config: appConfig(), Drivers: []db.Driver{sqlite.Driver}, Logger: slog.New(slog.DiscardHandler),
				Mailers: map[string]mail.Transport{"broken": provider}, QueueConnections: map[string]queue.Connection{"line": {Driver: &line{}}},
			}
			options.Config.Mail.Mailer, options.Config.Queue.Default, options.Config.Queue.Failed.Discard = "broken", "line", true
			app, err := laravel.New(options)
			if err != nil {
				t.Fatal(err)
			}
			defer func() { _ = app.Close() }()
			ctx := app.Context(context.Background())
			if err := run(ctx); err != nil {
				t.Fatal(err)
			}
			var outcomes []queue.Outcome
			worker, err := queue.From(ctx).Worker("line")
			if err != nil {
				t.Fatal(err)
			}
			for {
				reserved, err := worker.Reserve(ctx, []string{"default"})
				if err != nil {
					t.Fatal(err)
				}
				if reserved == nil {
					break
				}
				processed, err := worker.Process(ctx, reserved)
				if err != nil {
					t.Fatal(err)
				}
				outcomes = append(outcomes, processed.Outcome)
			}
			if provider.sends != len(outcomes) || outcomes[len(outcomes)-1] != queue.Failed {
				t.Fatalf("the provider gets the email %d times, and the runs end as %v", provider.sends, outcomes)
			}
			if reported := len(wantsWithin(t, file, at)) > 0; reported != (provider.sends == 1) {
				t.Errorf("the email is tried %d times, and an analyzer reports its Backoff: %t", provider.sends, reported)
			}
		})
	}
}
