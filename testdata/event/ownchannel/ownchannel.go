// Package ownchannel makes a channel whose messages are pointers to a text, so a
// notification that holds one is sent. An application may list the channel in
// laravel.Options.NotificationChannels. The oracle does, and sends each
// notification.
package ownchannel

import (
	"context"

	"go.laravel.com/notification"
	"go.laravel.com/slack"
	"go.laravel.com/sms"
)

// User has a pager.
type User struct{}

// Pager is the number of the user's pager.
func (*User) Pager() string { return "42" }

// Channel sends texts to pagers.
var Channel = notification.NewChannel("pager", (*User).Pager, func(context.Context, string, *sms.Text) error { return nil })

// last returns its argument. Its last type argument isn't a channel's message.
func last[A, B, C any](c C) C { return c }

var _ = last[int, int](&slack.Message{})

// Paged pages a user.
type Paged struct{}

// Messages builds the page.
func (Paged) Messages(context.Context, *User) (notification.Messages, error) {
	return notification.Messages{Channels: []any{&sms.Text{Body: "Paid"}}}, nil
}

// Posted has a message that the channel doesn't send.
type Posted struct{}

// Messages builds the post.
func (Posted) Messages(context.Context, *User) (notification.Messages, error) {
	return notification.Messages{Channels: []any{&slack.Message{Text: "Paid"}}}, nil // want `no channel sends \*slack\.Message: register the channel's package, or add the channel to Options\.NotificationChannels(?<hint> \(remove the &: a channel sends slack\.Message\))$`
}
