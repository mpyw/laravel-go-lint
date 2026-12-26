package oracle_test

import (
	"context"
	"fmt"
	"log/slog"
	"testing"

	"go.laravel.com"
	"go.laravel.com/db"
	"go.laravel.com/db/sqlite"
	"go.laravel.com/laraveltest"
	"go.laravel.com/mailtest"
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
