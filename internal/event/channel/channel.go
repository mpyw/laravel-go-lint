// Package channel lists the channels that every application sends notifications
// through, and tells which notifiables can't receive one.
package channel

import (
	"go/types"
	"path"

	"golang.org/x/tools/go/analysis"

	"github.com/mpyw/laravel-go-lint/internal/hint"
	"github.com/mpyw/laravel-go-lint/internal/model/schema"
	"github.com/mpyw/laravel-go-lint/internal/queue/jobtype"
	"github.com/mpyw/laravel-go-lint/internal/typename"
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
func (c Channel) Refuses(pass *analysis.Pass, t types.Type) string {
	if types.IsInterface(t) || typename.Is(t, Notification+".Routes") || jobtype.Signature(t, c.Method) == "() "+c.Route {
		return ""
	}

	return hint.Add(schema.TypeWords("%s can't receive the %s channel: implement %s", t, c.Name, c.Notifiable), c.fix(pass, t))
}

// fix returns the hint that says how a notifiable of type t can receive c, or "" when
// its type can't have the method: only a type with a name can, and no pointer or
// interface, and none with a field of the method's name. The user can't give a type of
// another module a method, but can send to a notification.Routes in its place.
func (c Channel) fix(pass *analysis.Pass, t types.Type) string {
	if jobtype.PointerSignature(t, c.Method) == "() "+c.Route {
		return schema.TypeWords("take a *%s in Messages, since %s has a pointer receiver", t, c.Method)
	}
	declared := types.Unalias(t)
	if pointer, ok := declared.(*types.Pointer); ok {
		declared = types.Unalias(pointer.Elem())
	}
	named, ok := declared.(*types.Named)
	if !ok {
		return ""
	}
	if !hint.Editable(pass, named) {
		return "take a notification.Routes in Messages, which holds the " + c.Name + " route"
	}
	switch named.Underlying().(type) {
	case *types.Pointer, *types.Interface:
		return ""
	}
	source := c.Method + "() " + path.Base(c.Route)
	obj, index, _ := types.LookupFieldOrMethod(named, true, nil, c.Method)
	if len(index) != 1 {
		return schema.TypeWords("give %s a method %s", named, source)
	}
	if _, ok := obj.(*types.Func); !ok {
		return ""
	}

	return schema.TypeWords("declare the %s method of %s as %s", c.Method, named, source)
}
