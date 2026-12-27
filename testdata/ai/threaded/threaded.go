// Package threaded holds the streams with an ID that their answer doesn't hold, for the
// analyzer aiagent. The wants are its words, since the framework says nothing.
package threaded

import (
	"context"

	"go.laravel.com/ai"
	"go.laravel.com/web"
)

// ID is the ID that each case gives its stream.
const ID = "thread-from-the-client"

func finished(context.Context, *ai.Response[string]) error { return nil }

func failed(context.Context, error) {}

// Answers each answer with a stream that is given ID.
var Answers = []func(ctx context.Context) *web.Response{
	func(ctx context.Context) *web.Response {
		return ai.Prompt("q").Stream(ctx).ThreadID(ID).Vercel() // want `^ThreadID is never sent, since only AGUI sends it and this stream ends in Vercel: remove ThreadID$`
	},
	func(ctx context.Context) *web.Response {
		return ai.Agent("support").Prompt("q").Stream(ctx).RunID(ID).Response() // want `^RunID is never sent, since only AGUI sends it and this stream ends in Response: remove RunID$`
	},
	func(ctx context.Context) *web.Response {
		return (ai.Prompt("q").Stream(ctx).
			OnFinish(finished).
			ThreadID(ID). // want `^ThreadID is never sent, since only AGUI sends it and this stream ends in Vercel: remove ThreadID$`
			OnError(failed).
			RunID(ID)). // want `^RunID is never sent, since only AGUI sends it and this stream ends in Vercel: remove RunID$`
			Vercel()
	},
	// AGUI sends both.
	func(ctx context.Context) *web.Response { return ai.Prompt("q").Stream(ctx).ThreadID(ID).AGUI() },
	func(ctx context.Context) *web.Response { return ai.Prompt("q").Stream(ctx).RunID(ID).AGUI() },
	func(ctx context.Context) *web.Response {
		stream := ai.Prompt("q").Stream(ctx)
		_ = stream.ThreadID(ID).Vercel()

		return stream.AGUI()
	},
}

// Unsure are streams that something else may answer with AGUI, or that get no ID.
func Unsure(ctx context.Context, stream *ai.Stream[string], start func() *ai.Stream[string]) {
	_ = stream.ThreadID(ID).Vercel()
	_ = start().RunID(ID).Response()
	_ = ai.Prompt("q").Stream(ctx).Vercel()
	_, _ = ai.Prompt("q").Stream(ctx).ThreadID(ID).Finish()
}
