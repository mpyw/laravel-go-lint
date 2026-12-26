package example1695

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

type Order struct {
	ID    int64
	Total int
}

type Line struct {
	ID      int64
	OrderID int64
}

func store(r *web.Request, order *Order, line *Line) *web.Response {
	res, err := db.TransactionValue(r, func(ctx context.Context) (*web.Response, error) {
		if err := model.Create(ctx, order); err != nil {
			return nil, err
		}
		if err := model.Create(ctx, line); err != nil {
			return web.Fail(err), nil
		}

		return web.Redirect("/orders"), nil
	})
	if err != nil {
		return web.Fail(err)
	}

	return res
}
