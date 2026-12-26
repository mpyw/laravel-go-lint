// Package mailed holds the cases of the options of a queued email.
package mailed

import (
	"time"

	"go.laravel.com/mail"
	"go.laravel.com/web"

	"example.com/app/json/cases"
	"example.com/app/json/mailed/mails"
)

func to() *mail.Mailer { return mail.To(mail.Addr("a@example.com")) }

// queued is a case with a queue that stores jobs.
func queued(fails string, run func(r *web.Request) (*web.Response, error)) cases.Case {
	return cases.Case{Fails: fails, At: run, Run: run, Queued: true}
}

const refused = "mail: the email can't be queued"

// Cases are what the oracle runs.
var Cases = []cases.Case{
	queued(refused, func(r *web.Request) (*web.Response, error) {
		return nil, to().Queue(r, mails.Welcome{}) // want `every queued mails\.Welcome with the option \*mails\.Track fails, since its field Wait, a time\.Duration, can't be written as JSON: make it an int64, such as a number of seconds$`
	}),
	queued(refused, func(r *web.Request) (*web.Response, error) {
		return nil, to().Queue(r, mail.Message{
			Subject: "a", Text: "a",
			Options: []mail.TransportOption{mails.Track{}}, // want `every queued email with the option mails\.Track fails, since`
		})
	}),
	queued(refused, func(r *web.Request) (*web.Response, error) {
		return nil, to().QueueEmail(r, &mail.Email{
			To:      []mail.Address{mail.Addr("a@example.com")},
			Options: []mail.TransportOption{mails.Custom{Data: map[string]any{"wait": time.Second}}}, // want `this queued email with the option mails\.Custom fails, since its field Data\["wait"\], a time\.Duration, can't be written as JSON: make it an int64, such as a number of seconds`
		})
	}),
	queued("", func(r *web.Request) (*web.Response, error) { return nil, to().Queue(r, mails.Digest{}) }),
	queued("", func(r *web.Request) (*web.Response, error) { return nil, to().Queue(r, mails.Wrapped{}) }),
	queued("", func(r *web.Request) (*web.Response, error) { return nil, to().Queue(r, mails.Deferred{}) }),
	queued(refused, func(r *web.Request) (*web.Response, error) {
		return nil, to().Queue(r, mails.Logged{}) // want `every queued mails\.Logged with the option mails\.Track fails, since`
	}),
	queued(refused, func(r *web.Request) (*web.Response, error) {
		return nil, to().Queue(r, mails.Titled{}) // want `every queued mails\.Titled with the option mails\.Track fails, since`
	}),
	queued("", func(r *web.Request) (*web.Response, error) {
		// An email that is sent at once isn't encoded.
		return nil, to().Send(r, mails.Welcome{})
	}),
}
