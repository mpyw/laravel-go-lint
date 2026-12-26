package example590

import (
	"context"
	"time"

	"go.laravel.com"
	"go.laravel.com/auth"
	"go.laravel.com/broadcast"
	"go.laravel.com/event"
	"go.laravel.com/mail"
	"go.laravel.com/model"
	"go.laravel.com/notification"
	"go.laravel.com/routing"
	"go.laravel.com/slack"
	"go.laravel.com/sms"
	"go.laravel.com/web"
)

type User struct {
	ID    int64
	Email string
	Phone string
}

type Order struct {
	ID   int64
	Slug string
}

// An Account is who logs in.
type Account struct{ ID int64 }

func (Account) AuthIdentifier() string    { return "" }
func (Account) AuthPassword() string      { return "" }
func (Account) AuthRememberToken() string { return "" }

func authorize(*web.Request) (bool, error) { return false, nil }
func mayView(*web.Request) (bool, error)   { return false, nil }
func isStaff(*web.Request) (bool, error)   { return false, nil }

type Approve struct{ InvoiceID int64 }

type Refund struct{ InvoiceID int64 }

func (Approve) Handle(context.Context, *slack.Interaction) error { return nil }
func (Refund) Handle(context.Context, *slack.Interaction) error  { return nil }

func listedActions() []slack.Action { return nil }

var (
	customer mail.Address
	shipped  mail.Message
	paid     notification.Notification[mail.Address]
	_        = listedActions

	_ context.Context
	_ time.Time
	_ laravel.Listener
	_ broadcast.Channel
	_ event.Listener
	_ mail.Message
	_ model.Change
	_ notification.Messages
	_ routing.Channels
	_ slack.Message
	_ sms.Text
	_ auth.Authenticatable
	_ = authorize
	_ = mayView
	_ = isStaff
)

func eitherOrder(r *web.Request) (bool, error) {
	if id := r.PathValue("id"); id != "" {
		return id == "1", nil
	}

	return r.PathValue("order") == "1", nil
}

func Channels(channel *routing.Channels) {
	channel.PrivateRequest("orders.{order}", eitherOrder)
	channel.PrivateRequest("old.orders.{id}", eitherOrder)
}

func _(r *web.Request) {
var _ = laravel.Options{
	Routes: laravel.Routes{Channels: Channels},
}
}
