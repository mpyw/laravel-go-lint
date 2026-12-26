package main // example215

import (
	"context"
	"flag"
	"fmt"
	"io"
	"log/slog"
	"os"
	"regexp"
	"strconv"
	"strings"
	"time"

	"go.laravel.com"
	"go.laravel.com/ai"
	"go.laravel.com/auth"
	"go.laravel.com/cache"
	"go.laravel.com/config"
	"go.laravel.com/console"
	"go.laravel.com/db"
	"go.laravel.com/feature"
	"go.laravel.com/httpclient"
	"go.laravel.com/log"
	"go.laravel.com/middleware"
	"go.laravel.com/model"
	"go.laravel.com/routing"
	"go.laravel.com/tracing"
	"go.laravel.com/web"
	semconv "go.opentelemetry.io/otel/semconv/v1.43.0"
)

type Order struct {
	ID   int64
	Path string
}

type Base struct{}

func (Base) Name() string                                { return "drafts:prune" }
func (Base) Description() string                         { return "Delete old drafts" }
func (Base) Run(context.Context, *console.Console) error { return nil }

func push(context.Context, string) error { return nil }

func countOrdersOf(context.Context, string) (int, error) { return 0, nil }

var _ = ai.Prompt

var _ = auth.ID

var _ = regexp.MustCompile

func configure(*laravel.Middleware) {}

var (
	order Order
	url   string
	id    string
	_     context.Context
	_     time.Duration
	_     laravel.Options
	_     *cache.Cache
	_     *config.Config
	_     *console.Console
	_     *db.DB
	_     *httpclient.Client
	_     model.Model
	_     *routing.Router
	_     *web.Request
	_     *flag.FlagSet
	_     = strconv.Itoa
	_     = fmt.Sprint
	_     io.Writer
	_     os.Signal
	_     = strings.Join
	_     = slog.Int
	_     middleware.TrimStrings
	_     = log.With
	_     tracing.Span
	_     = semconv.UserIDKey
	_     feature.Global
)

func main() {  }

func bootstrap() laravel.Options {
	options := laravel.Options{Middleware: func(m *laravel.Middleware, _ *config.Config) {
		m.Web.Append(middleware.ValidateCSRFToken{Except: []string{"webhooks/*"}})
	}}
	base := options.Middleware
	options.Middleware = func(m *laravel.Middleware, c *config.Config) {
		m.Remove(middleware.ValidateCSRFToken{})
		base(m, c)
	}

	return options
}
