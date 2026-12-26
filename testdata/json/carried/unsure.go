package carried

import (
	"context"
	"time"

	"go.laravel.com/log"
	"go.laravel.com/queue"
	"go.laravel.com/web"
	"go.laravel.com/workflow"
)

var shared context.Context

var literal = func(ctx context.Context) {
	ctx = log.WithHidden(ctx, "a", time.Second) // want `every dispatch to a worker with the hidden value time\.Duration fails, since`
	_, _ = queue.Dispatch(ctx, Import{})
}

// A package's variable may be changed by any function.
var outer = log.WithHidden(context.Background(), "a", time.Second)

func onOuter() { _, _ = queue.Dispatch(outer, Import{}) }

func three() (context.Context, string, any) { return shared, "a", time.Second }

func two() (context.Context, any) { return shared, Import{} }

type held struct{ ctx context.Context }

func other(ctx context.Context) context.Context { return ctx }

func replace(ctx *context.Context) { *ctx = context.Background() }

// Unsure are contexts that may not carry the value where they are stored.
func Unsure(r *web.Request, key string, keys []string, value any, ok bool, given func() context.Context) {
	bad := log.WithHidden(r, "a", time.Second)
	_ = queue.DispatchSync(bad, Import{})
	_, _ = queue.OnConnection("sync").Dispatch(bad, Import{})
	_, _ = queue.Dispatch(given(), Import{})
	_, _ = queue.Dispatch(other(bad), Import{})
	_, _ = queue.Dispatch(r.Context(), Import{})
	_, _ = queue.Dispatch(two())
	_, _ = queue.Dispatch(log.WithHidden(three()), Import{})
	_, _ = queue.Dispatch(log.WithHidden(r, "a", value), Import{})
	_, _ = queue.Dispatch(context.Context(bad), Import{})
	_, _ = queue.Dispatch(nil, Import{})
	_, _ = queue.Dispatch(held{bad}.ctx, Import{})
	_, _ = queue.Dispatch(log.WithHidden(bad, key, 1), Import{})
	_, _ = queue.Dispatch(log.WithHidden(log.WithHidden(r, key, time.Second), "a", 1), Import{})
	_, _ = queue.Dispatch(log.WithoutHidden(bad, key), Import{})
	_, _ = queue.Dispatch(log.WithoutHidden(bad, keys...), Import{})

	shared = log.WithHidden(r, "a", time.Second)
	_, _ = queue.Dispatch(shared, Import{})

	some := context.Context(r)
	if ok {
		some = log.WithHidden(r, "a", time.Second)
	}
	_, _ = queue.Dispatch(some, Import{})

	pointed := log.WithHidden(r, "a", time.Second)
	replace(&pointed)
	_, _ = queue.Dispatch(pointed, Import{})

	called := context.Context(r)
	reset := func() { called = r }
	called = log.WithHidden(r, "a", time.Second)
	reset()
	_, _ = queue.Dispatch(called, Import{})

	later := log.WithHidden(r, "a", time.Second)
	for range 2 {
		_, _ = queue.Dispatch(later, Import{})
		later = r
	}

	inside := log.WithHidden(r, "a", time.Second)
	work := func() { _, _ = queue.Dispatch(inside, Import{}) }
	work()

	var none context.Context
	_, _ = queue.Dispatch(none, Import{})
	first, second := twoContexts()
	_, _ = queue.Dispatch(second, Import{})
	_, _ = queue.Dispatch(first, Import{})
	if ctx := log.WithHidden(r, "a", time.Second); ok {
		_, _ = queue.Dispatch(ctx, Import{})
	}
}

func twoContexts() (context.Context, context.Context) { return shared, shared }

func jumps(ctx context.Context) {
	ctx = log.WithHidden(ctx, "a", time.Second)
again:
	_, _ = queue.Dispatch(ctx, Import{})
	ctx = shared
	goto again
}

// Sure are contexts that are certain to carry the value.
func Sure(r *web.Request, kind int, key string, results chan int) {
	for range 2 {
		ctx := context.Context(r)
		ctx = context.WithValue(log.Without(log.WithHidden(ctx, key, time.Second), "b"), key, 1) // want `every dispatch to a worker with the hidden value time\.Duration fails, since`
		if kind > 0 {
			switch kind {
			case 1:
				const unused = 1
				_, _ = queue.Dispatch(ctx, Import{})
				_, _ = queue.Dispatch((ctx), Import{})
			}
		}
		ctx = r
	}
	select {
	case <-results:
		var ctx context.Context = log.WithHidden(r, "a", make(chan int)) // want `every start of a workflow with the hidden value chan int fails, since encoding/json/v2 can't encode it \(JSON has no form for a chan\)`
		ctx = log.WithHidden(ctx, "b", 1)
		_, _ = workflow.StartOnce(ctx, "a", Onboard{})
	}
	func(ctx context.Context) {
		ctx = log.WithHidden(ctx, "a", time.Second) // want `every dispatch to a worker with the hidden value time\.Duration fails, since`
		_, _ = queue.Dispatch(ctx, Import{})
	}(r)
}
