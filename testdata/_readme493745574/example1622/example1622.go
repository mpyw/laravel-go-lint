package example1622

import (
	"context"
	"fmt"
	"io"
	"net/http"
	"net/netip"
	"strconv"
	"strings"

	"go.laravel.com/auth"
	"go.laravel.com/db"
	"go.laravel.com/head"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/pagination"
	"go.laravel.com/mail"
	"go.laravel.com/notification"
	"go.laravel.com/process"
	"go.laravel.com/slack"
	"go.laravel.com/storage"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"
)

var (
	_ context.Context
	_ pagination.Page
	_ = fmt.Sprintf
	_ = http.StatusGone
	_ validation.Rules
	_ rule.Check
	_ auth.Denial
	_ io.Reader
	_ netip.Addr
	_ head.Head
	_ inertia.Props
	_ *web.Request
	_ *db.Query
	_ model.UpdatingHook
	_ = strings.HasPrefix
	_ = strconv.Atoi
	_ *db.Query
	_ *process.Result
	_ = storage.From

	support mail.Address
	sales   Office
)

type User struct {
	ID   int64
	Name string
}

type TeamSize struct {
	TeamID int64
}

type ListUsers struct {
	Sort string
}

func (f *ListUsers) Rules() validation.Rules {
	return validation.For(f, rule.Field(&f.Sort, rule.In("id", "name")))
}

type Office struct{ ID int64 }

func (Office) SlackRoute() slack.Route { return slack.Route{Channel: "C0123ABCDEF"} }

type alert struct{ message slack.Message }

func (a alert) Messages(context.Context, Office) (notification.Messages, error) {
	return notification.Messages{Channels: []any{a.message}}, nil
}

func save(*web.Request) error { return nil }

type Address struct{ City string }

func (Address) authorize(r *web.Request) error {
	return auth.Allow(r.Header.Get("X-Team") != "")
}

type StoreOrder struct {
	Shipping Address `json:"shipping"`
}

func (f *StoreOrder) Authorize(r *web.Request) error {
	return f.Shipping.authorize(r)
}

func _(ctx context.Context, r *web.Request) {
r.Validate[StoreOrder]()
}
