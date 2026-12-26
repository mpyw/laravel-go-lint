package example1069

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

type Checkout struct{ OrderID int64 }

func (Checkout) Handle(run *workflow.Run) error { return nil }

func (*Checkout) WorkflowOptions() workflow.Options {
	return workflow.Options{Queue: "workflows"}
}

func _(r *web.Request, s *schedule.Schedule) {
workflow.Start(r, Checkout{OrderID: 1})
}
