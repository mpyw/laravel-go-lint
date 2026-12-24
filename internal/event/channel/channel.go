// Package channel lists the channels that every application sends notifications
// through, and tells which notifiables can't receive one.
package channel

import (
	"go/types"

	"github.com/mpyw/laravel-go-lint/internal/model/schema"
	"github.com/mpyw/laravel-go-lint/internal/queue/jobtype"
)

// Notification is the path of the framework's package.
const Notification = "go.laravel.com/notification"

// A Channel is what the framework gives notification.NewChannel for one.
type Channel struct {
	// Name is its key in a notification.Routes.
	Name string
	// Message is the type of its messages, or "" for mail, whose message has
	// a field of its own in notification.Messages.
	Message string
	// Notifiable is the interface of what receives it, as a panic names it, and
	// Method the interface's only method.
	Notifiable, Method string
	// Route is the type that Method returns, and that a notification.Routes
	// holds.
	Route string
}

// Mail is the channel that notification.New adds itself (notification/mail.go:14).
var Mail = Channel{Name: "mail", Notifiable: "mail.Recipient", Method: "MailAddress", Route: "go.laravel.com/mail.Address"}

// Listed are the channels that laravel.New registers (laravel.go:566). An
// application that registers another with the same name or message type doesn't
// start (notification/notification.go:130).
var Listed = []Channel{
	{Name: "sms", Message: "go.laravel.com/sms.Text", Notifiable: "sms.Notifiable", Method: "SMSNumber", Route: "string"},
	{Name: "slack", Message: "go.laravel.com/slack.Message", Notifiable: "slack.Notifiable", Method: "SlackRoute", Route: "go.laravel.com/slack.Route"},
}

// Refuses returns the framework's words when it panics for each notifiable of
// type t that a notification has a message on c for (notification/channel.go:136),
// or "". The value in an interface may be of a type that can receive c, and a
// notification.Routes has a route or skips the channel. TypeWords gives nothing for a
// type that mentions a type parameter. The framework asserts t to an interface, which
// looks in the same method set as the reflection that jobtype follows.
func (c Channel) Refuses(t types.Type) string {
	if types.IsInterface(t) || jobtype.Spell(t) == Notification+".Routes" || jobtype.Signature(t, c.Method) == "() "+c.Route {
		return ""
	}

	return schema.TypeWords("%s can't receive the %s channel: implement %s", t, c.Name, c.Notifiable)
}
