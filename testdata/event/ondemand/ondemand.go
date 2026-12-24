// Package ondemand holds the routes of on-demand notifications.
package ondemand

import (
	"go.laravel.com/mail"
	"go.laravel.com/notification"
	"go.laravel.com/slack"
)

// Phone is a phone number.
type Phone string

// Box is a type whose text in a panic isn't known for some T.
type Box[T any] struct{ Value T }

const channel = "slack"

var (
	name  = "mail"
	value any
)

// Routes each give a notifiable. The oracle sends it a message on each channel.
var Routes = []func() notification.Routes{
	func() notification.Routes {
		return notification.Routes{"mail": "ops@example.com"} // want `the mail route in notification\.Routes is a string, but the channel takes a mail\.Address$`
	},
	func() notification.Routes {
		to := mail.Addr("ops@example.com")

		return notification.Routes{"mail": &to} // want `the mail route in notification\.Routes is a \*mail\.Address, but the channel takes a mail\.Address$`
	},
	func() notification.Routes {
		return notification.Routes{"mail": nil} // want `the mail route in notification\.Routes is a <nil>, but the channel takes a mail\.Address$`
	},
	func() notification.Routes {
		return notification.Routes{"sms": 15555550123} // want `the sms route in notification\.Routes is a int, but the channel takes a string$`
	},
	func() notification.Routes {
		return notification.Routes{"sms": Phone("+15555550123")} // want `the sms route in notification\.Routes is a ondemand\.Phone, but the channel takes a string$`
	},
	func() notification.Routes {
		return notification.Routes{
			"mail":  mail.Addr("ops@example.com"),
			channel: "https://hooks.slack.com/services/T0/B0/XXXX", // want `the slack route in notification\.Routes is a string, but the channel takes a slack\.Route(?<hint> \(put a webhook's URL in slack\.Route\{Webhook: \.\.\.\}, or a channel in slack\.Route\{Channel: \.\.\.\}\))$`
		}
	},
	func() notification.Routes {
		return notification.Routes{"mail": mail.Addr("ops@example.com"), "sms": "+15555550123", "slack": slack.Route{Channel: "#ops"}}
	},
	func() notification.Routes {
		return notification.Routes{"slack": Phone("#ops")} // want `the slack route in notification\.Routes is a ondemand\.Phone, but the channel takes a slack\.Route$`
	},
	func() notification.Routes {
		return notification.Routes{"slack": slack.Route{Webhook: "https://hooks.slack.com/services/T0/B0/XXXX"}}
	},
	// No message is for such a channel.
	func() notification.Routes { return notification.Routes{"discord": 1} },
}

// Unsure has no report, though the framework may panic. The oracle doesn't run it.
func Unsure[T any](given T) []any {
	return []any{
		notification.Routes{name: "ops@example.com"},
		notification.Routes{"mail": value},
		notification.Routes{"mail": given},
		notification.Routes{"mail": Box[struct{ ID int64 }]{}},
		map[string]any{"mail": "ops@example.com"},
	}
}
