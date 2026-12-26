package example1030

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

type Import struct{}

func (Import) Handle(ctx context.Context) error { return nil }

type Index struct{}

func (Index) Handle(ctx context.Context) error { return nil }

func _(r *web.Request, s *schedule.Schedule) {
s.Call("import", func(ctx context.Context) error {
	_, err := queue.NewChain(Import{}, Index{}).Dispatch(ctx)

	return err
}).Daily()
}
