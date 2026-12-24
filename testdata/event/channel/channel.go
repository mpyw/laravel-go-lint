// Package channel holds notifications that build messages for their notifiables. The
// oracle sends each one.
package channel

import (
	"context"
	"errors"
	"net/url"

	"go.laravel.com/mail"
	"go.laravel.com/notification"
	"go.laravel.com/slack"
	"go.laravel.com/sms"
)

// User has no address on any channel.
type User struct {
	ID    int64
	Email string
}

// Customer is a User.
type Customer = User

// Member has an address on each channel.
type Member struct{ Name string }

// MailAddress is the member's email address.
func (Member) MailAddress() mail.Address { return mail.Address{Email: "member@example.com"} }

// SMSNumber is the member's phone number.
func (Member) SMSNumber() string { return "+15555550123" }

// SlackRoute is the member's Slack channel.
func (Member) SlackRoute() slack.Route { return slack.Route{Channel: "C0123ABCDEF"} }

// Staff has the addresses of the Member that it embeds.
type Staff struct {
	*Member
	Desk int
}

// Owner has an email address when it is a pointer.
type Owner struct{ Email string }

// MailAddress is the owner's email address.
func (o *Owner) MailAddress() mail.Address { return mail.Address{Email: o.Email} }

// Team has methods of the right names, with other results.
type Team struct{ Phone int }

// MailAddress is the text of the team's email address.
func (Team) MailAddress() string { return "team@example.com" }

// SMSNumber is the team's phone number.
func (t Team) SMSNumber() int { return t.Phone }

// SlackRoute is the team's Slack route, or a pointer to none.
func (Team) SlackRoute() *slack.Route { return nil }

// Shop has a method with a type parameter, which no interface asks for.
type Shop struct{ ID int64 }

// MailAddress is the shop's email address.
func (Shop) MailAddress[T any]() mail.Address { return mail.Address{Email: "shop@example.com"} }

// Boss has the methods of the Team that it embeds.
type Boss struct{ Team }

// Card has a field in the place of a method, so it can't have the method.
type Card struct{ SMSNumber string }

// UserPointer is a pointer with a name, which can't have a method.
type UserPointer *User

// Reachable is anything with an email address.
type Reachable interface{ MailAddress() mail.Address }

// Receipt is an email.
type Receipt struct{ Number string }

// Build writes the email.
func (r Receipt) Build(context.Context) mail.Message {
	return mail.Message{Subject: "Receipt " + r.Number, Text: "Thanks."}
}

// Paid emails a user.
type Paid struct{}

// Messages builds the email.
func (Paid) Messages(_ context.Context, _ *User) (notification.Messages, error) {
	return notification.Messages{
		Mail: mail.Message{Subject: "Paid", Text: "Thanks."}, // want `\*channel\.User can't receive the mail channel: implement mail\.Recipient(?<hint> \(give channel\.User a method MailAddress\(\) mail\.Address\))$`
	}, nil
}

// Received emails a user by an alias, with an email of the application's.
type Received struct{}

// Messages builds the email.
func (*Received) Messages(context.Context, *Customer) (notification.Messages, error) {
	return (notification.Messages{Mail: Receipt{Number: "1"}}), nil // want `\*channel\.User can't receive the mail channel: implement mail\.Recipient(?<hint> \(give channel\.User a method MailAddress\(\) mail\.Address\))$`
}

// Texted texts a user.
type Texted struct{ Body string }

// Messages builds the text.
func (n Texted) Messages(context.Context, *User) (notification.Messages, error) {
	return notification.Messages{Channels: []any{sms.Text{Body: n.Body}}}, nil // want `\*channel\.User can't receive the sms channel: implement sms\.Notifiable(?<hint> \(give channel\.User a method SMSNumber\(\) string\))$`
}

// Posted posts to a user's Slack.
type Posted struct{}

// Messages builds the post.
func (Posted) Messages(context.Context, *User) (notification.Messages, error) {
	return notification.Messages{Channels: []any{0: slack.Message{Text: "Paid"}}}, nil // want `\*channel\.User can't receive the slack channel: implement slack\.Notifiable(?<hint> \(give channel\.User a method SlackRoute\(\) slack\.Route\))$`
}

// Everything is on each channel. Each send stops at the email.
type Everything struct{}

// Messages builds the messages.
func (Everything) Messages(context.Context, *User) (notification.Messages, error) {
	text := sms.Text{Body: "Paid"}

	return notification.Messages{
		Mail: Receipt{Number: "1"}, // want `\*channel\.User can't receive the mail channel: implement mail\.Recipient(?<hint> \(give channel\.User a method MailAddress\(\) mail\.Address\))$`
		Channels: []any{
			text,                        // want `\*channel\.User can't receive the sms channel: implement sms\.Notifiable(?<hint> \(give channel\.User a method SMSNumber\(\) string\))$`
			slack.Message{Text: "Paid"}, // want `\*channel\.User can't receive the slack channel: implement slack\.Notifiable(?<hint> \(give channel\.User a method SlackRoute\(\) slack\.Route\))$`
		},
	}, nil
}

// ToValue emails an Owner that isn't a pointer.
type ToValue struct{}

// Messages builds the email.
func (ToValue) Messages(context.Context, Owner) (notification.Messages, error) {
	return notification.Messages{Mail: Receipt{Number: "1"}}, nil // want `channel\.Owner can't receive the mail channel: implement mail\.Recipient(?<hint> \(take a \*channel\.Owner in Messages, since MailAddress has a pointer receiver\))$`
}

// TeamPaid emails a Team.
type TeamPaid struct{}

// Messages builds the email.
func (TeamPaid) Messages(context.Context, *Team) (notification.Messages, error) {
	return notification.Messages{Mail: Receipt{Number: "1"}}, nil // want `\*channel\.Team can't receive the mail channel: implement mail\.Recipient(?<hint> \(declare the MailAddress method of channel\.Team as MailAddress\(\) mail\.Address\))$`
}

// TeamTexted texts a Team.
type TeamTexted struct{}

// Messages builds the text.
func (TeamTexted) Messages(context.Context, *Team) (notification.Messages, error) {
	return notification.Messages{Channels: []any{sms.Text{Body: "Paid"}}}, nil // want `\*channel\.Team can't receive the sms channel: implement sms\.Notifiable(?<hint> \(declare the SMSNumber method of channel\.Team as SMSNumber\(\) string\))$`
}

// TeamPosted posts to a Team's Slack.
type TeamPosted struct{}

// Messages builds the post.
func (TeamPosted) Messages(context.Context, *Team) (notification.Messages, error) {
	return notification.Messages{Channels: []any{slack.Message{Text: "Paid"}}}, nil // want `\*channel\.Team can't receive the slack channel: implement slack\.Notifiable(?<hint> \(declare the SlackRoute method of channel\.Team as SlackRoute\(\) slack\.Route\))$`
}

// ShopPaid emails a Shop.
type ShopPaid struct{}

// Messages builds the email.
func (ShopPaid) Messages(context.Context, Shop) (notification.Messages, error) {
	return notification.Messages{Mail: Receipt{Number: "1"}}, nil // want `channel\.Shop can't receive the mail channel: implement mail\.Recipient(?<hint> \(declare the MailAddress method of channel\.Shop as MailAddress\(\) mail\.Address\))$`
}

// BossTexted texts a Boss.
type BossTexted struct{}

// Messages builds the text.
func (BossTexted) Messages(context.Context, Boss) (notification.Messages, error) {
	return notification.Messages{Channels: []any{sms.Text{Body: "Paid"}}}, nil // want `channel\.Boss can't receive the sms channel: implement sms\.Notifiable(?<hint> \(give channel\.Boss a method SMSNumber\(\) string\))$`
}

// CardTexted texts a Card.
type CardTexted struct{}

// Messages builds the text.
func (CardTexted) Messages(context.Context, Card) (notification.Messages, error) {
	return notification.Messages{Channels: []any{sms.Text{Body: "Paid"}}}, nil // want `channel\.Card can't receive the sms channel: implement sms\.Notifiable$`
}

// LinkPaid emails a type of another module.
type LinkPaid struct{}

// Messages builds the email.
func (LinkPaid) Messages(context.Context, *url.URL) (notification.Messages, error) {
	return notification.Messages{Mail: Receipt{Number: "1"}}, nil // want `\*url\.URL can't receive the mail channel: implement mail\.Recipient(?<hint> \(take a notification\.Routes in Messages, which holds the mail route\))$`
}

// AllPaid emails several users as one notifiable.
type AllPaid struct{}

// Messages builds the email.
func (AllPaid) Messages(context.Context, []User) (notification.Messages, error) {
	return notification.Messages{Mail: Receipt{Number: "1"}}, nil // want `\[\]channel\.User can't receive the mail channel: implement mail\.Recipient$`
}

// PointerPaid emails a UserPointer.
type PointerPaid struct{}

// Messages builds the email.
func (PointerPaid) Messages(context.Context, UserPointer) (notification.Messages, error) {
	return notification.Messages{Mail: Receipt{Number: "1"}}, nil // want `channel\.UserPointer can't receive the mail channel: implement mail\.Recipient$`
}

// ReachablePaid emails a pointer to an interface, which has no methods.
type ReachablePaid struct{}

// Messages builds the email.
func (ReachablePaid) Messages(context.Context, *Reachable) (notification.Messages, error) {
	return notification.Messages{Mail: Receipt{Number: "1"}}, nil // want `\*channel\.Reachable can't receive the mail channel: implement mail\.Recipient$`
}

// Chosen texts a user who wants it, as the framework's docs do.
type Chosen struct{ Texts bool }

// Messages builds the text.
func (n Chosen) Messages(_ context.Context, user *User) (notification.Messages, error) {
	messages := notification.Messages{}
	if user.ID == 0 {
		return messages, nil
	}
	if n.Texts {
		text := sms.Text{Body: "Paid"}
		messages.Channels = append(messages.Channels, text) // want `\*channel\.User can't receive the sms channel: implement sms\.Notifiable(?<hint> \(give channel\.User a method SMSNumber\(\) string\))$`
	}

	return messages, nil
}

// Declared starts from a variable without a value.
type Declared struct{}

// Messages builds the email.
func (Declared) Messages(context.Context, *User) (notification.Messages, error) {
	var messages notification.Messages
	messages.Mail = Receipt{Number: "1"} // want `\*channel\.User can't receive the mail channel: implement mail\.Recipient(?<hint> \(give channel\.User a method MailAddress\(\) mail\.Address\))$`

	return messages, nil
}

// Valued starts from a var declaration with a value.
type Valued struct{}

// Messages builds the email.
func (Valued) Messages(context.Context, *User) (notification.Messages, error) {
	var messages = notification.Messages{Mail: Receipt{Number: "1"}} // want `\*channel\.User can't receive the mail channel: implement mail\.Recipient(?<hint> \(give channel\.User a method MailAddress\(\) mail\.Address\))$`

	return messages, nil
}

// Switched builds its messages in the cases of a switch and a select, and returns
// them early in one.
type Switched struct{ Email, Slack bool }

// Messages builds the messages.
func (n Switched) Messages(ctx context.Context, _ *User) (notification.Messages, error) {
	messages := notification.Messages{}
	switch {
	case n.Email:
		messages.Mail = Receipt{Number: "1"} // want `\*channel\.User can't receive the mail channel: implement mail\.Recipient(?<hint> \(give channel\.User a method MailAddress\(\) mail\.Address\))$`

		return messages, nil
	case n.Slack:
		messages.Channels = append(messages.Channels, slack.Message{Text: "Paid"}) // want `\*channel\.User can't receive the slack channel: implement slack\.Notifiable(?<hint> \(give channel\.User a method SlackRoute\(\) slack\.Route\))$`
	}
	select {
	case <-ctx.Done():
		return messages, ctx.Err()
	default:
		messages.Channels = append(messages.Channels, sms.Text{Body: "Paid"}) // want `\*channel\.User can't receive the sms channel: implement sms\.Notifiable(?<hint> \(give channel\.User a method SMSNumber\(\) string\))$`
		if n.Slack {
			return messages, nil
		}
	}

	return messages, nil
}

// Named has a named result.
type Named struct{}

// Messages builds the post.
func (Named) Messages(context.Context, *User) (messages notification.Messages, err error) {
	messages.Channels = []any{slack.Message{Text: "Paid"}} // want `\*channel\.User can't receive the slack channel: implement slack\.Notifiable(?<hint> \(give channel\.User a method SlackRoute\(\) slack\.Route\))$`

	return messages, nil
}

// Pointed has a pointer to a text.
type Pointed struct{}

// Messages builds the text.
func (Pointed) Messages(context.Context, *Member) (notification.Messages, error) {
	return notification.Messages{Channels: []any{&sms.Text{Body: "Paid"}}}, nil // want `no channel sends \*sms\.Text: register the channel's package, or add the channel to Options\.NotificationChannels(?<hint> \(remove the &: a channel sends sms\.Text\))$`
}

// Held has a pointer to a text in a variable.
type Held struct{}

// Messages builds the text.
func (Held) Messages(context.Context, *Member) (notification.Messages, error) {
	text := &sms.Text{Body: "Paid"}

	return notification.Messages{Channels: []any{text}}, nil // want `no channel sends \*sms\.Text: register the channel's package, or add the channel to Options\.NotificationChannels(?<hint> \(put a \* before it: a channel sends sms\.Text\))$`
}

// Received​Text takes its text from a channel.
type Sent struct{ Texts chan *sms.Text }

// Messages builds the text.
func (n Sent) Messages(context.Context, *Member) (notification.Messages, error) {
	return notification.Messages{Channels: []any{<-n.Texts}}, nil // want `no channel sends \*sms\.Text: register the channel's package, or add the channel to Options\.NotificationChannels(?<hint> \(put a \* before it: a channel sends sms\.Text\))$`
}

// Copied has the text that a pointer points to.
type Copied struct{}

// Messages builds the text.
func (Copied) Messages(context.Context, *Member) (notification.Messages, error) {
	text := &sms.Text{Body: "Paid"}

	return notification.Messages{Channels: []any{*text}}, nil
}

// PointedPost has a pointer to a post, for any notifiable.
type PointedPost struct{}

// Messages builds the post.
func (PointedPost) Messages(context.Context, any) (notification.Messages, error) {
	return notification.Messages{Channels: []any{&slack.Message{Text: "Paid"}}}, nil // want `no channel sends \*slack\.Message: register the channel's package, or add the channel to Options\.NotificationChannels(?<hint> \(remove the &: a channel sends slack\.Message\))$`
}

// Missing has a nil among its messages, for a notifiable with routes.
type Missing struct{}

// Messages builds the messages.
func (Missing) Messages(context.Context, notification.Routes) (notification.Messages, error) {
	return notification.Messages{Channels: []any{nil}}, nil // want `no channel sends <nil>: register the channel's package, or add the channel to Options\.NotificationChannels(?<hint> \(remove the nil\))$`
}

// Welcome is on each channel.
type Welcome struct{}

// Messages builds the messages.
func (Welcome) Messages(context.Context, *Member) (notification.Messages, error) {
	return notification.Messages{Mail: Receipt{Number: "1"}, Channels: []any{sms.Text{Body: "Hi"}, slack.Message{Text: "Hi"}}}, nil
}

// StaffWelcome is on each channel, for a type that embeds its methods.
type StaffWelcome struct{}

// Messages builds the messages.
func (StaffWelcome) Messages(context.Context, Staff) (notification.Messages, error) {
	messages := notification.Messages{Mail: Receipt{Number: "1"}}
	messages.Channels = append(messages.Channels, sms.Text{Body: "Hi"}, slack.Message{Text: "Hi"})

	return messages, nil
}

// ToPointer emails an Owner that is a pointer.
type ToPointer struct{}

// Messages builds the email.
func (ToPointer) Messages(context.Context, *Owner) (notification.Messages, error) {
	return notification.Messages{Mail: Receipt{Number: "1"}}, nil
}

// OnDemand is on each channel, for the routes that it is given.
type OnDemand struct{}

// Messages builds the messages.
func (OnDemand) Messages(context.Context, notification.Routes) (notification.Messages, error) {
	return notification.Messages{Mail: Receipt{Number: "1"}, Channels: []any{sms.Text{Body: "Hi"}, slack.Message{Text: "Hi"}}}, nil
}

// ToReachable emails anything with an address.
type ToReachable struct{}

// Messages builds the email.
func (ToReachable) Messages(context.Context, Reachable) (notification.Messages, error) {
	return notification.Messages{Mail: Receipt{Number: "1"}}, nil
}

// NoMail sets Mail to nil, which sends no email.
type NoMail struct{}

// Messages builds nothing.
func (NoMail) Messages(context.Context, *User) (notification.Messages, error) {
	return notification.Messages{Mail: nil, Channels: nil}, nil
}

// Replaced drops what it built first.
type Replaced struct{}

// Messages builds nothing in the end.
func (Replaced) Messages(context.Context, *User) (notification.Messages, error) {
	messages := notification.Messages{Mail: Receipt{Number: "1"}}
	messages.Channels = append(messages.Channels, sms.Text{Body: "Paid"})
	messages.Mail = nil
	messages.Channels = []any{}

	return messages, nil
}

// Spread appends a nil list, which adds nothing.
type Spread struct{}

// Messages builds nothing.
func (Spread) Messages(context.Context, *User) (notification.Messages, error) {
	messages := notification.Messages{}
	messages.Channels = append(messages.Channels, nil...)

	return messages, nil
}

// Refused gives its messages back only with an error, which drops them.
type Refused struct{}

// Messages builds nothing for a user with an ID.
func (Refused) Messages(ctx context.Context, user *User) (notification.Messages, error) {
	messages := notification.Messages{}
	if user.ID == 0 {
		messages.Mail = Receipt{Number: "1"}

		return messages, errors.New("the user has no ID")
	}
	switch user.Email {
	case "none":
		messages.Mail = Receipt{Number: "1"}

		return messages, errors.New("the user has no email address")
	}
	select {
	case <-ctx.Done():
		messages.Mail = Receipt{Number: "1"}

		return messages, ctx.Err()
	default:
	}

	return messages, nil
}

// Restarted starts again with other messages.
type Restarted struct{}

// Messages builds nothing in the end.
func (Restarted) Messages(context.Context, *User) (notification.Messages, error) {
	messages := notification.Messages{Mail: Receipt{Number: "1"}, Channels: []any{sms.Text{Body: "Paid"}}}
	messages = notification.Messages{}

	return messages, nil
}
