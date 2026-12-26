package example1253

import (
	"context"
	"net/http"
	"time"

	"go.laravel.com"
	"go.laravel.com/ai"
	"go.laravel.com/auth"
	"go.laravel.com/broadcast"
	"go.laravel.com/config"
	"go.laravel.com/db"
	"go.laravel.com/event"
	"go.laravel.com/lang"
	"go.laravel.com/log"
	"go.laravel.com/middleware"
	"go.laravel.com/model"
	"go.laravel.com/queue"
	"go.laravel.com/routing"
	"go.laravel.com/urls"
	"go.laravel.com/view"
	"go.laravel.com/web"
)

type Order struct{ ID int64 }

type Post struct {
	ID   int64
	Slug string
}

func answer(any, error) *web.Response { return nil }

type SignedUp struct{ Name string }

type Sync struct{}

func noIndex(r *web.Request, next web.Next) *web.Response { return next(r) }

func published(q *db.Query) *db.Query { return q.Where("status", "=", "published") }

var (
	_ model.Request
	_ = lang.Get

	search ai.Tool
	ids    []string
	_ = queue.Release
	_ time.Duration

	ctx      context.Context
	id       int64
	post     struct{ ID int64 }
	comment  struct{ ID int64 }
	params   []any
	key      any
	path     string
	team     string
	debug    bool
	admin    func(*routing.Router)
	show     web.Handler
	metrics  http.Handler
	throttle middleware.Throttle
	r        *web.Request
	_        routing.Resource
	_        auth.Authenticate
	_        = view.Share
	_        = urls.Route
	_        = broadcast.ToOthers
	_        db.Values
	_        = event.Muted
	_        = log.With
	_        laravel.Routes
	_        config.Config
)

func Web(route *routing.Router, _ *config.Config) {
	route.Get("/orders", func(r *web.Request) *web.Response { return web.JSON(sidebar(r)) })
}

func sidebar(r *web.Request) map[string]any {
	return map[string]any{"open": r.PathValue("order")}
}

func _(route *routing.Router) {
_ = laravel.Routes{Web: Web}
}
