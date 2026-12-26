package example1700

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

func busy(r *web.Request) *web.Response {
	least, err := strconv.Atoi(r.FormValue("least"))
	if err != nil {
		return web.Abort(400)
	}
	teams, err := db.Table("users").
		Select("team_id").
		GroupBy("team_id").
		HavingRaw("count(*) > ?", least).
		Get[TeamSize](r)
	if err != nil {
		return web.Fail(err)
	}

	return web.JSON(teams)
}
