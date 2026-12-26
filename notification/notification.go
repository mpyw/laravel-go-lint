// Package notification defines an analyzer that reports a notification that can't
// be delivered: one that builds a message for a notifiable that can't receive it,
// such as an email for a type without a MailAddress method, a message that no
// channel sends, and a route of the wrong type in a notification.Routes.
package notification

import (
	"golang.org/x/tools/go/analysis"
	"golang.org/x/tools/go/analysis/passes/inspect"

	"github.com/mpyw/laravel-go-lint/internal/event/message"
	"github.com/mpyw/laravel-go-lint/internal/event/route"
)

// Analyzer reports the notifications of go.laravel.com/notification that panic when
// they are sent.
var Analyzer = &analysis.Analyzer{
	Name:     "notification",
	Doc:      "report a notification that can't be delivered: an email, a text, or a Slack message for a type that can't receive it, a message that no channel sends, and a route of the wrong type in notification.Routes",
	URL:      "https://mpyw.github.io/laravel-go-lint/latest/mail/#notification",
	Requires: []*analysis.Analyzer{inspect.Analyzer},
	Run: func(pass *analysis.Pass) (any, error) {
		message.Run(pass)
		route.Run(pass)

		return nil, nil
	},
}
