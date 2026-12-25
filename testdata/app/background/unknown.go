package background

import (
	"context"
	"io"
	"time"

	"go.laravel.com"
	"go.laravel.com/db"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/web"
)

// tenant gives a context whose values nothing here shows, such as its connection.
func tenant() context.Context { return context.Background() }

// The functions below cancel such a context. The one that the work is given may have other
// values, so no report names it. The oracle runs none: a query needs the application.

func Props() any {
	ctx, cancel := context.WithTimeout(tenant(), time.Second)
	defer cancel()

	return inertia.Defer(func(own context.Context) (int, error) {
		return 1, model.Create(ctx, &Order{}) // want `^ctx is canceled by defer cancel\(\) before this function runs, so model\.Create fails: use context\.WithoutCancel\(ctx\) instead$`
	})
}

// Neither context is known here, and they aren't the same.
func Finish() {
	ctx, cancel := context.WithTimeout(tenant(), time.Second)
	defer cancel()
	laravel.OnFinish(db.Connection(tenant(), "reports"), func(own context.Context) error {
		return model.Create(ctx, &Order{}) // want `^ctx is canceled by defer cancel\(\) before this function runs, so model\.Create fails: use context\.WithoutCancel\(ctx\) instead$`
	})
}

func Then(res *web.Response) *web.Response {
	ctx, cancel := context.WithTimeout(tenant(), time.Second)
	defer cancel()

	return res.Then(func(own *web.Request, _ *web.Response) error {
		return model.Create(ctx, &Order{}) // want `^ctx is canceled by defer cancel\(\) before this function runs, so model\.Create fails: use context\.WithoutCancel\(ctx\) instead$`
	})
}

func Stream() *web.Response {
	ctx, cancel := context.WithTimeout(tenant(), time.Second)
	defer cancel()

	return web.Stream(func(io.Writer) error {
		return model.Create(ctx, &Order{}) // want `^ctx is canceled by defer cancel\(\) before this function runs, so model\.Create fails: use context\.WithoutCancel\(ctx\) instead$`
	})
}
