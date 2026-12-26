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
	ctx = log.WithHidden(ctx, "a", time.Second) // want `every start of a workflow with the hidden value time\.Duration fails, since`
	_, _ = workflow.Start(ctx, Onboard{})
}

// A package's variable may be changed by any function.
var outer = log.WithHidden(context.Background(), "a", time.Second)

func onOuter() { _, _ = workflow.Start(outer, Onboard{}) }

func three() (context.Context, string, any) { return shared, "a", time.Second }

func two() (context.Context, any) { return shared, Onboard{} }

type held struct{ ctx context.Context }

func other(ctx context.Context) context.Context { return ctx }

func replace(ctx *context.Context) { *ctx = context.Background() }

// Unsure are contexts that may not carry the value where they are stored.
func Unsure(r *web.Request, key string, keys []string, value any, ok bool, given func() context.Context) {
	bad := log.WithHidden(r, "a", time.Second)
	_, _ = queue.Dispatch(bad, Import{})
	_ = queue.DispatchSync(bad, Import{})
	_, _ = queue.OnConnection("sync").Dispatch(bad, Import{})
	_, _ = workflow.Start(given(), Onboard{})
	_, _ = workflow.Start(other(bad), Onboard{})
	_, _ = workflow.Start(r.Context(), Onboard{})
	_, _ = workflow.Start(two())
	_, _ = workflow.Start(log.WithHidden(three()), Onboard{})
	_, _ = workflow.Start(log.WithHidden(r, "a", value), Onboard{})
	_, _ = workflow.Start(context.Context(bad), Onboard{})
	_, _ = workflow.Start(nil, Onboard{})
	_, _ = workflow.Start(held{bad}.ctx, Onboard{})
	_, _ = workflow.Start(log.WithHidden(bad, key, 1), Onboard{})
	_, _ = workflow.Start(log.WithHidden(log.WithHidden(r, key, time.Second), "a", 1), Onboard{})
	_, _ = workflow.Start(log.WithoutHidden(bad, key), Onboard{})
	_, _ = workflow.Start(log.WithoutHidden(bad, keys...), Onboard{})

	shared = log.WithHidden(r, "a", time.Second)
	_, _ = workflow.Start(shared, Onboard{})

	some := context.Context(r)
	if ok {
		some = log.WithHidden(r, "a", time.Second)
	}
	_, _ = workflow.Start(some, Onboard{})

	pointed := log.WithHidden(r, "a", time.Second)
	replace(&pointed)
	_, _ = workflow.Start(pointed, Onboard{})

	called := context.Context(r)
	reset := func() { called = r }
	called = log.WithHidden(r, "a", time.Second)
	reset()
	_, _ = workflow.Start(called, Onboard{})

	later := log.WithHidden(r, "a", time.Second)
	for range 2 {
		_, _ = workflow.Start(later, Onboard{})
		later = r
	}

	inside := log.WithHidden(r, "a", time.Second)
	work := func() { _, _ = workflow.Start(inside, Onboard{}) }
	work()

	var none context.Context
	_, _ = workflow.Start(none, Onboard{})
	first, second := twoContexts()
	_, _ = workflow.Start(second, Onboard{})
	_, _ = workflow.Start(first, Onboard{})
	if ctx := log.WithHidden(r, "a", time.Second); ok {
		_, _ = workflow.Start(ctx, Onboard{})
	}
}

func twoContexts() (context.Context, context.Context) { return shared, shared }

func jumps(ctx context.Context) {
	ctx = log.WithHidden(ctx, "a", time.Second)
again:
	_, _ = workflow.Start(ctx, Onboard{})
	ctx = shared
	goto again
}

// Sure are contexts that are certain to carry the value.
func Sure(r *web.Request, kind int, key string, results chan int) {
	for range 2 {
		ctx := context.Context(r)
		ctx = context.WithValue(log.Without(log.WithHidden(ctx, key, time.Second), "b"), key, 1) // want `every start of a workflow with the hidden value time\.Duration fails, since`
		if kind > 0 {
			switch kind {
			case 1:
				const unused = 1
				_, _ = workflow.Start(ctx, Onboard{})
				_, _ = workflow.Start((ctx), Onboard{})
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
		ctx = log.WithHidden(ctx, "a", time.Second) // want `every start of a workflow with the hidden value time\.Duration fails, since`
		_, _ = workflow.Start(ctx, Onboard{})
	}(r)
}
