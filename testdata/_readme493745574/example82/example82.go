package example82

import (
	"context"
	"html/template"
	"testing"
	"time"

	"go.laravel.com"
	"go.laravel.com/auth"
	"go.laravel.com/cache"
	"go.laravel.com/config"
	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/laraveltest"
	"go.laravel.com/mail"
	"go.laravel.com/model"
	"go.laravel.com/queue"
	"go.laravel.com/schema"
	"go.laravel.com/validation"
	"go.laravel.com/web"
)

type SendMail struct{}

func (SendMail) Handle(context.Context) error { return nil }

type User struct {
	ID    int64
	Posts []Post `model:"has_many"`
}

type Post struct {
	ID     int64
	UserID int64
	User   *User `model:"belongs_to"`
}

func count(context.Context) (int, error) { return 0, nil }

func (User) AuthIdentifier() string    { return "1" }
func (User) AuthPassword() string      { return "" }
func (User) AuthRememberToken() string { return "" }

var (
	app      *laravel.App
	client   *laraveltest.Client
	options  laravel.Options
	conn     *db.DB
	form     struct{ Name string }
	transfer func(context.Context) error
	r        *web.Request
	customer mail.Address
	shipped  mail.Mailable
	post     *Post
	values   db.Values
	_        testing.TB

	CountUsers = laravel.Once(count)
	_        time.Duration
	_        cache.Cache
	_        config.Config
	_        template.FuncMap
	_        date.Date
	_        = auth.WithUser[User]
	_        = model.Query[User]
	_        = queue.From
	_        = schema.HasTable
	_        = validation.Validate[struct{ Name string }]
)

func _(t *testing.T) {
_, _ = model.Query[User]().LockForUpdate().First(context.Background())
_, _ = model.Query[User]().Has("posts").First(context.Background())
_, _ = model.Related[User](post, "user").First(context.Background())
}
