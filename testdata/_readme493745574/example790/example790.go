package example790

import (
	"context"
	"strconv"
	"sync"
	"time"

	"go.laravel.com"
	"go.laravel.com/broadcast"
	"go.laravel.com/cache"
	"go.laravel.com/crypt"
	"go.laravel.com/db"
	"go.laravel.com/feature"
	"go.laravel.com/httpclient"
	"go.laravel.com/log"
	"go.laravel.com/mail"
	"go.laravel.com/model"
	"go.laravel.com/notification"
	"go.laravel.com/queue"
	"go.laravel.com/slack"
	"go.laravel.com/web"
	"go.laravel.com/workflow"
)

type Import struct{}

func (Import) Handle(ctx context.Context) error { return nil }

type Account struct {
	ID       int64
	Password string `json:"-"`
}

var _ = cache.Forget

func sendAfter(context.Context, time.Duration) error { return nil }

func deliver(context.Context, string) error { return nil }

func exported(path string) {}

type Customer struct{ Email string }

func (c Customer) MailAddress() mail.Address { return mail.Addr(c.Email) }

type Notice struct{ Message mail.Message }

func (n Notice) Messages(context.Context, Customer) (notification.Messages, error) {
	return notification.Messages{Mail: n.Message}, nil
}

type Onboard struct{}

func (Onboard) Handle(*workflow.Run) error { return nil }

var (
	_    = sendAfter
	_    broadcast.Channel
	_    = crypt.Encrypt
	_    db.Values
	_    feature.Global
	_    = httpclient.JSON
	_    = log.With
	_    slack.Button
	_    = deliver
	_    model.CreatingHook
	_    = exported
	_    context.Context
	_    sync.Mutex
	_    time.Duration
	_    = strconv.Itoa
	_    laravel.Options
	_    queue.Options
	_    *web.Request
	_    workflow.Options
)

type Level int

func (l Level) MarshalText() ([]byte, error) {
	return strconv.AppendInt(nil, int64(l), 10), nil
}

func (l *Level) UnmarshalText(text []byte) error {
	n, err := strconv.Atoi(string(text))
	*l = Level(n)

	return err
}

type Review struct{ PostID int64 }

func (w Review) Handle(run *workflow.Run) error {
	_, err := run.Step("rate", w.rate)

	return err
}

func (w Review) rate(ctx context.Context) (Level, error) {
	return 1, nil
}
