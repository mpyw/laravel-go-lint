package example1016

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

type Charge struct{ OrderID int64 }

func (Charge) Handle(ctx context.Context) error { return nil }

type SendApology struct{ OrderID int64 }

func (SendApology) Handle(ctx context.Context) error { return nil }

type ChargeFailed struct{ OrderID int64 }

func (c ChargeFailed) Catch(ctx context.Context, err error) error {
	_, err = queue.Dispatch(ctx, SendApology{OrderID: c.OrderID})
	return err
}

func _(r *web.Request, s *schedule.Schedule) {
queue.NewChain(Charge{OrderID: 1}).
	Catch(ChargeFailed{OrderID: 1}).
	Dispatch(r)
}
