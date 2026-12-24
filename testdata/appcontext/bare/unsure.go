package bare

import (
	"context"
	"testing"

	"go.laravel.com"
	"go.laravel.com/cache"
	"go.laravel.com/config"
	"go.laravel.com/mail"
	"go.laravel.com/model"
	"go.laravel.com/queuetest"
)

// Shared may be given another context by another package, and changed is given
// one below.
var (
	Shared  = context.Background()
	changed = context.Background()
	unset   context.Context
)

type holder struct{ ctx context.Context }

type user struct{ ID int64 }

// custom is a test with a Context of its own.
type custom struct{ *testing.T }

func (custom) Context() context.Context { return App.Context(context.Background()) }

func wrap(ctx context.Context) context.Context { return App.Context(ctx) }

func attempt() (testing.TB, context.Context, any) {
	return nil, context.Background(), SendMail{}
}

func replace(ctx *context.Context) { *ctx = wrap(*ctx) }

// Unsure are calls that the analyzer says nothing of. In some the context may
// have the application. In the others it has none, and the analyzer doesn't see
// it, or doesn't check the function.
func Unsure(ctx context.Context, h holder, t custom) {
	_ = config.From(ctx)
	_ = config.From(h.ctx)
	_ = config.From(t.Context())
	_ = config.From(wrap(context.Background()))
	_ = config.From(Shared)
	_ = config.From(changed)
	_ = config.From(unset)
	changed = wrap(changed)

	assigned := context.Background()
	assigned = wrap(assigned)
	_ = config.From(assigned)

	addressed := context.Background()
	replace(&addressed)
	_ = config.From(addressed)

	var later context.Context
	later = context.Background()
	_ = config.From(later)

	for _, each := range []context.Context{context.Background()} {
		_ = config.From(each)
	}

	// It is assigned again, though from itself.
	again, cancel := context.WithCancel(context.Background())
	defer cancel()
	again, stop := context.WithCancel(again)
	defer stop()
	_ = config.From(again)

	// The call may give another function than the one that it names.
	from := config.From
	_ = from(context.Background())

	// Only the argument for ctx is read as one.
	_ = cache.Put(Request, "k", context.Background(), 0)

	// One call gives every argument.
	queuetest.Attempt(attempt())

	// The panic needs a receiver without an application of its own, or names
	// one function or another.
	_, _, _ = cache.Use("redis").Get[string](context.Background(), "k")
	_ = mail.To(mail.Address{Email: "a@example.com"}).Send(context.Background(), nil)
	_, _ = model.Query[user]().First(context.Background())
	_ = model.Create(context.Background(), &user{})
	_, _ = laravel.Once(func(context.Context) (int, error) { return 0, nil })(context.Background())
}
