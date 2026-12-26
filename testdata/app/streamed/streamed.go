// Package streamed holds handlers that answer with a stream whose context they cancel,
// for the analyzer backgroundctx. The wants are its words, since the visitor gets no
// answer, and nothing fails.
package streamed

import (
	"context"
	"time"

	"go.laravel.com/ai"
	"go.laravel.com/db"
	"go.laravel.com/web"
)

var agent = ai.Agent("support")

// Canceled each answer with a stream whose context is over when it starts.
var Canceled = []func(r *web.Request) *web.Response{
	func(r *web.Request) *web.Response {
		ctx, cancel := context.WithTimeout(r, time.Minute)
		defer cancel()

		return agent.Prompt("q").Stream(ctx).Response() // want `the visitor gets no answer, since defer cancel\(\) cancels ctx before the stream runs: pass r to Stream`
	},
	func(r *web.Request) *web.Response {
		ctx, stop := context.WithCancel(r)
		defer stop()
		stream := agent.Prompt("q").Stream(ctx) // want `the visitor gets no answer, since defer stop\(\) cancels ctx before the stream runs: pass r to Stream`

		return (stream.Vercel()).WithHeader("X-Test", "1").WithStatus(200)
	},
	func(r *web.Request) *web.Response {
		if r != nil {
			ctx, cancel := context.WithTimeout(r, time.Minute)
			defer cancel()

			return ai.Prompt("q").Stream(ctx).OnFinish(nil).OnAbort(nil).AGUI() // want `the visitor gets no answer, since defer cancel\(\) cancels ctx before the stream runs: pass r to Stream`
		}

		return nil
	},
	func(r *web.Request) *web.Response {
		ctx, cancel := context.WithTimeout(r, time.Minute)
		defer cancel()

		return ai.Prompt("q").Stream(ctx).OnError(nil).Response() // want `the visitor gets no answer, since defer cancel\(\) cancels ctx before the stream runs: pass r to Stream`
	},
	func(r *web.Request) *web.Response {
		ctx, cancel := context.WithTimeout(r, time.Minute)
		defer cancel()

		return ai.Prompt("q").Stream(ctx).ThreadID("7").RunID("1").AGUI() // want `the visitor gets no answer, since defer cancel\(\) cancels ctx before the stream runs: pass r to Stream`
	},
	func(r *web.Request) *web.Response {
		parent := context.WithValue(r, key{}, 1)
		ctx, cancel := context.WithTimeout(parent, time.Minute)
		defer cancel()

		return agent.Prompt("q").Stream(ctx).Response() // want `the visitor gets no answer, since defer cancel\(\) cancels ctx before the stream runs$`
	},
	func(r *web.Request) *web.Response {
		request := r
		ctx, cancel := context.WithTimeout(request, time.Minute)
		defer cancel()

		return agent.Prompt("q").Stream(ctx).Response() // want `the visitor gets no answer, since defer cancel\(\) cancels ctx before the stream runs$`
	},
}

// Lent is given the context of a transaction, which ends as it returns, so tx is no fix.
func Lent(tx context.Context) (*web.Response, error) {
	ctx, cancel := context.WithTimeout(tx, time.Minute)
	defer cancel()

	return agent.Prompt("q").Stream(ctx).Response(), nil // want `the visitor gets no answer, since defer cancel\(\) cancels ctx before the stream runs$`
}

type key struct{}

// Answer is a helper that returns the response of the handler's stream.
func Answer(ctx context.Context) *web.Response {
	ctx, cancel := context.WithTimeout(ctx, time.Minute)
	defer cancel()

	return agent.Prompt("q").Stream(ctx).Response() // want `the visitor gets no answer, since defer cancel\(\) cancels ctx before the stream runs$`
}

// Live each answer with a stream whose context isn't over, or read it in the function.
var Live = []func(r *web.Request) *web.Response{
	func(r *web.Request) *web.Response { return agent.Prompt("q").Stream(r).Response() },
	func(r *web.Request) *web.Response {
		ctx, cancel := context.WithTimeout(r, time.Minute)
		defer cancel()
		for _, err := range agent.Prompt("q").Stream(ctx).Events() {
			if err != nil {
				return nil
			}
		}

		return web.NoContent()
	},
	func(r *web.Request) *web.Response {
		ctx, cancel := context.WithTimeout(r, time.Minute)
		defer cancel()
		if _, err := agent.Prompt("q").Stream(ctx).Finish(); err != nil {
			return nil
		}

		return agent.Prompt("q").Stream(r).Response()
	},
	// The function that is given the stream's response reads it before the return.
	func(r *web.Request) *web.Response {
		ctx, cancel := context.WithTimeout(r, time.Minute)
		defer cancel()

		return Body(r, agent.Prompt("q").Stream(ctx).Response())
	},
	func(r *web.Request) *web.Response {
		ctx, cancel := context.WithTimeout(r, time.Minute)
		defer cancel()

		return web.Text("old").WithBody(Body(r, agent.Prompt("q").Stream(ctx).Response().WithHeader("X-Test", "1")))
	},
	// The stream isn't sent.
	func(r *web.Request) *web.Response {
		ctx, cancel := context.WithTimeout(r, time.Minute)
		defer cancel()

		return agent.Prompt("q").Stream(ctx).Response().WithBody(web.Text("hello"))
	},
	func(r *web.Request) *web.Response {
		ctx, cancel := context.WithTimeout(r, time.Minute)
		defer cancel()

		return agent.Prompt("q").Stream(ctx).Response().Then(func(_ *web.Request, res *web.Response) error {
			*res = *web.Text("hello")

			return nil
		})
	},
}

// Body sends the response, and returns what it says, as a test does. The oracle sets it.
var Body func(r *web.Request, res *web.Response) *web.Response

// Causes reads the stream's response in the return, and gives none on.
func Causes(r *web.Request) (error, func(int) *web.Response) {
	ctx, cancel := context.WithTimeout(r, time.Minute)
	defer cancel()

	return agent.Prompt("q").Stream(ctx).Response().Cause(), agent.Prompt("q").Stream(ctx).Response().WithStatus
}

// Unsure are streams whose context isn't known to be over when they start. The oracle
// runs none.
func Unsure(r *web.Request, given *ai.Stream[string], make func() *ai.Stream[string]) *web.Response {
	ctx, cancel := context.WithTimeout(r, time.Minute)
	defer cancel()
	// Nothing returns the response here.
	agent.Prompt("q").Stream(ctx).Response()
	response := agent.Prompt("q").Stream(ctx).Response()
	stream := agent.Prompt("q").Stream(ctx)
	stream = agent.Prompt("q").Stream(r)
	outer := func() *web.Response { return agent.Prompt("q").Stream(ctx).Response() }
	switch r.PathValue("which") {
	case "response":
		return response
	case "stream":
		return stream.Response()
	case "given":
		return given.Response()
	case "made":
		return make().Response()
	case "outer":
		return outer()
	}

	return helper(r).Response()
}

func helper(ctx context.Context) *ai.Stream[string] { return agent.Prompt("q").Stream(ctx) }

// Ordered is given what the query of the order tool returns. The oracle sets it.
var Ordered = func(error) {}

// Ended streams with a transaction, which has ended when the tool runs.
func Ended(r *web.Request) *web.Response {
	res, err := db.TransactionValue(r, func(tx context.Context) (*web.Response, error) {
		order := ai.Function("order", "Counts orders.", func(ctx context.Context, _ struct{}) (int, error) {
			n, err := db.SelectOne[int](ctx, "select 1")
			Ordered(err)

			return n, err
		})

		return agent.Prompt("q").Tools(order).Stream(tx).Response(), nil
	})
	if err != nil {
		return web.Fail(err)
	}

	return res
}
