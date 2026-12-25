package oracle_test

import (
	"context"
	"fmt"
	"log/slog"
	"testing"
	"testing/fstest"

	"go.laravel.com"
	"go.laravel.com/db"
	"go.laravel.com/db/sqlite"
	"go.laravel.com/laraveltest"
	"go.laravel.com/mail"
	"go.laravel.com/mailtest"
	"go.laravel.com/notification"

	"example.com/app/event/mailbody"
	"example.com/app/event/mailbody/decorated"
	"example.com/app/event/mailbody/opened"
	"example.com/app/event/mailbody/outbox"
	"example.com/app/event/mailbody/plain"
)

// TestABodyThatAnotherReplacesIsNotSent sends each email of package mailbody, with views
// that render "view" and "text view". One with a want must hold what the views render, or
// its Text, in place of the body that is reported. One without a want must hold the body
// that it gives.
func TestABodyThatAnotherReplacesIsNotSent(t *testing.T) {
	views := fstest.MapFS{
		"mails/shipped.html": {Data: []byte("view")},
		"mails/shipped.txt":  {Data: []byte("text view")},
	}
	send := func(mailable mail.Mailable) func(context.Context) error {
		return func(ctx context.Context) error { return mail.To(mail.Addr("b@example.com")).Send(ctx, mailable) }
	}
	// Each body is what the email holds, or "" for one that the case says nothing of.
	check := func(name string, place any, run func(context.Context) error, html, text string) {
		file, line := placeOf(place)
		t.Run(fmt.Sprintf("%s:%d", name, line), func(t *testing.T) {
			client := laraveltest.New(t, laravel.Options{Config: appConfig(), Drivers: []db.Driver{sqlite.Driver}, Logger: slog.New(slog.DiscardHandler), Views: views})
			emails := mailtest.New(client)
			if err := run(client.Context()); err != nil {
				t.Fatal(err)
			}
			if len(emails.Emails()) != 1 {
				t.Fatalf("%d emails are sent", len(emails.Emails()))
			}
			email := emails.Emails()[0]
			if html != "" && email.HTML != html {
				t.Errorf("the HTML is %q, not %q", email.HTML, html)
			}
			if text != "" && email.Text != text {
				t.Errorf("the text is %q, not %q", email.Text, text)
			}
			// A want says that what the case writes isn't sent.
			if reported := len(wantsAt(t, file, line)) > 0; reported == (email.HTML == "<p>html</p>" || email.HTML == "<p>draft</p>" || email.Text == "text view") {
				t.Errorf("an analyzer says that a body is lost: %t, and the email holds %q and %q", reported, email.HTML, email.Text)
			}
		})
	}
	check("Welcome", mailbody.Welcome.Build, send(mailbody.Welcome{}), "view", "")
	check("Receipt", mailbody.Receipt.Build, send(mailbody.Receipt{Number: 7}), "", "Receipt 7")
	check("Quoted", mailbody.Quoted, send(mailbody.Quoted("Ann")), "", "Hello, Ann")
	check("Drafted", mailbody.Drafted, send(mailbody.Drafted()), "view", "")
	check("Sent", mailbody.Sent, mailbody.Sent, "view", "")
	check("Paid", mailbody.Paid.Messages, func(ctx context.Context) error {
		return notification.Send(ctx, mailbody.Paid{}, mail.Addr("b@example.com"))
	}, "view", "")
	check("Chosen", mailbody.Chosen.Build, send(mailbody.Chosen{}), "", "text view")
	check("Either", mailbody.Either.Build, send(mailbody.Either{}), "<p>html</p>", "")
	check("Formatted", mailbody.Formatted, send(mailbody.Formatted()), "", "text view")
	check("Trimmed", mailbody.Trimmed, send(mailbody.Trimmed()), "", "text view")
	check("Plain", mailbody.Plain.Build, send(mailbody.Plain{}), "<p>html</p>", "")
	check("Changed", mailbody.Changed.Build, send(mailbody.Changed{}), "<p>html</p>", "")
	check("Builder", mailbody.Builder.Build, func(ctx context.Context) error {
		message := mailbody.Builder{}.Build("")
		message.View = ""

		return send(message)(ctx)
	}, "<p>html</p>", "")
	check("decorated.Welcome", decorated.Welcome.Build, send(decorated.Fallback{Mailable: decorated.Welcome{}}), "<p>html</p>", "")
	check("decorated.Goodbye", decorated.Goodbye, send(decorated.Fallback{Mailable: decorated.Goodbye()}), "<p>html</p>", "")
	check("opened.Welcome", opened.Welcome, send(opened.Welcome()), "<p>html</p>", "")
	check("outbox.Welcome", outbox.Welcome, outbox.Welcome, "view", "")
	check("outbox.Goodbye", outbox.Goodbye, outbox.Goodbye, "", "text")
	check("outbox.Billed", outbox.Billed.Messages, func(ctx context.Context) error {
		return notification.Send(ctx, outbox.Billed{}, mail.Addr("b@example.com"))
	}, "view", "")
	check("plain.Welcome", plain.Welcome.Build, send(plain.Welcome{}), "<p>html</p>", "")
	check("opened.Paid", opened.Paid, send(opened.Paid()), "<p>html</p>", "")
}
