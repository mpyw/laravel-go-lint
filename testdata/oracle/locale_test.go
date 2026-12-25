package oracle_test

import (
	"fmt"
	"log/slog"
	"slices"
	"testing"

	"go.laravel.com"
	"go.laravel.com/db"
	"go.laravel.com/db/sqlite"
	"go.laravel.com/laraveltest"
	"go.laravel.com/mailtest"

	localenotifying "example.com/app/event/locale/notifying"
	localesending "example.com/app/event/locale/sending"
	localetold "example.com/app/event/locale/told"
	localeloosely "example.com/app/event/locale/told/loosely"
)

// TestARecipientIsAskedForItsLanguage runs each case, whose email has the language that
// it is written in as its subject. The application's is "en", and each recipient prefers
// "es".
func TestARecipientIsAskedForItsLanguage(t *testing.T) {
	cases := slices.Concat(localesending.Unasked, localesending.Asked, localesending.Held, localenotifying.Unasked, localenotifying.Held, localetold.Told, localeloosely.Told)
	for _, c := range cases {
		file, line := placeOf(c)
		t.Run(fmt.Sprintf("Locales:%d", line), func(t *testing.T) {
			cfg := appConfig()
			cfg.Queue.Default = "sync"
			client := laraveltest.New(t, laravel.Options{Config: cfg, Drivers: []db.Driver{sqlite.Driver}, Logger: slog.New(slog.DiscardHandler)})
			emails := mailtest.New(client)
			if err := c(client.Context()); err != nil {
				t.Fatal(err)
			}
			sent := emails.Emails()
			for _, queued := range emails.QueuedEmails() {
				sent = append(sent, queued.Email)
			}
			if len(sent) != 1 {
				t.Fatalf("%d emails are sent or queued", len(sent))
			}
			want := "es"
			if len(wantsAt(t, file, line)) > 0 {
				want = "en"
			}
			if got := sent[0].Subject; got != want {
				t.Errorf("%s:%d: the email is in %q, not %q", file, line, got, want)
			}
		})
	}
}
