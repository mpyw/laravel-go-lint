package example1006

import (
	"context"
	"fmt"
	"log/slog"
	"strconv"
	"sync"
	"time"

	"go.laravel.com"
	"go.laravel.com/auth"
	"go.laravel.com/db"
	"go.laravel.com/mail"
	"go.laravel.com/model"
	"go.laravel.com/queue"
	"go.laravel.com/schedule"
	"go.laravel.com/web"
	"go.laravel.com/workflow"
)

type (
	Post struct {
		ID           int64
		CommentCount int
		Builds       int64
	}
	Comment struct {
		ID     int64
		PostID int64
	}
	Build struct {
		ID   int64
		Live bool
	}
)

func rebuildAll(context.Context) error { return nil }

func deliver(context.Context, string) error { return nil }

var (
	_ = mail.Send
	_ = deliver
	_ = auth.ID
	_ = rebuildAll
	_ = slog.Info
	_ db.Values
	_ = []any{Post{}, Comment{}, Build{}}
	_ model.CreatingHook
	_ context.Context
	_ = fmt.Sprintf
	_ = strconv.FormatInt
	_ sync.Mutex
	_ time.Duration
	_ laravel.Options
	_ queue.Options
	_ schedule.Config
	_ *web.Request
	_ workflow.Options
)

func ReleaseOnError(ctx context.Context, next func(ctx context.Context) error) error {
	if err := next(ctx); err != nil {
		return queue.Release(time.Minute)
	}

	return nil
}

type SyncContacts struct{}

func (SyncContacts) Handle(ctx context.Context) error { return nil }

func (SyncContacts) Middleware() []queue.Middleware { return []queue.Middleware{ReleaseOnError} }

func (SyncContacts) JobOptions() queue.Options { return queue.Options{RetryFor: time.Hour} }

func _(r *web.Request, s *schedule.Schedule) {
queue.Dispatch(r, SyncContacts{})
}
