package builder

import (
	"context"
	"encoding/json/jsontext"
	"time"

	"go.laravel.com/ai"
	"go.laravel.com/lang"
)

// Search is a tool of the agents.
var Search = ai.Dynamic("search", "Searches the orders.", ai.Schema{}, func(context.Context, jsontext.Value) (any, error) {
	return "", nil
})

// Agents are the methods of an agent.
var Agents = []Case[ai.Definition[string]]{
	{
		func(a ai.Definition[string]) { a.Tools(Search) }, // want "this Tools changes nothing, since it returns a new definition, which is dropped: use the definition it returns"
		func(a ai.Definition[string]) ai.Definition[string] { return a.Tools(Search) },
	},
	{
		func(a ai.Definition[string]) { a.Header("X-Team", "7") }, // want "this Header changes nothing, since it returns a new definition, which is dropped: use the definition it returns"
		func(a ai.Definition[string]) ai.Definition[string] { return a.Header("X-Team", "7") },
	},
	{
		func(a ai.Definition[string]) { a.Option("store", false) }, // want "this Option changes nothing, since it returns a new definition, which is dropped: use the definition it returns"
		func(a ai.Definition[string]) ai.Definition[string] { return a.Option("store", false) },
	},
	{
		func(a ai.Definition[string]) { a.Timeout(time.Minute) }, // want "this Timeout changes nothing, since it returns a new definition, which is dropped: use the definition it returns"
		func(a ai.Definition[string]) ai.Definition[string] { return a.Timeout(time.Minute) },
	},
}

// Prompts are the methods of a prompt.
var Prompts = []Case[ai.Pending[string]]{
	{
		func(p ai.Pending[string]) { p.MaxSteps(20) }, // want "this MaxSteps changes nothing, since it returns a new prompt, which is dropped: use the prompt it returns"
		func(p ai.Pending[string]) ai.Pending[string] { return p.MaxSteps(20) },
	},
	{
		func(p ai.Pending[string]) { p.Meta("ticket", "T-2") }, // want "this Meta changes nothing, since it returns a new prompt, which is dropped: use the prompt it returns"
		func(p ai.Pending[string]) ai.Pending[string] { return p.Meta("ticket", "T-2") },
	},
	{
		func(p ai.Pending[string]) { p.Header("X-Team", "7") }, // want "this Header changes nothing, since it returns a new prompt, which is dropped: use the prompt it returns"
		func(p ai.Pending[string]) ai.Pending[string] { return p.Header("X-Team", "7") },
	},
	{
		func(p ai.Pending[string]) { p.Option("store", false) }, // want "this Option changes nothing, since it returns a new prompt, which is dropped: use the prompt it returns"
		func(p ai.Pending[string]) ai.Pending[string] { return p.Option("store", false) },
	},
	{
		func(p ai.Pending[string]) { p.Timeout(time.Minute) }, // want "this Timeout changes nothing, since it returns a new prompt, which is dropped: use the prompt it returns"
		func(p ai.Pending[string]) ai.Pending[string] { return p.Timeout(time.Minute) },
	},
}

// Images are the methods of an image.
var Images = []Case[*ai.PendingImage]{
	{
		func(p *ai.PendingImage) { p.Landscape() }, // want "this Landscape changes nothing, since it returns a new image, which is dropped: use the image it returns"
		func(p *ai.PendingImage) *ai.PendingImage { return p.Landscape() },
	},
	{
		func(p *ai.PendingImage) { p.ProviderOption("openai", "style", "vivid") }, // want "this ProviderOption changes nothing, since it returns a new image, which is dropped: use the image it returns"
		func(p *ai.PendingImage) *ai.PendingImage { return p.ProviderOption("openai", "style", "vivid") },
	},
}

// Questions are the methods of a yes/no question.
var Questions = []Case[*ai.PendingBoolean]{
	{
		func(p *ai.PendingBoolean) { p.Threshold(0.9) }, // want "this Threshold changes nothing, since it returns a new question, which is dropped: use the question it returns"
		func(p *ai.PendingBoolean) *ai.PendingBoolean { return p.Threshold(0.9) },
	},
	{
		func(p *ai.PendingBoolean) { p.IfTrue("an advertisement") }, // want "this IfTrue changes nothing, since it returns a new question, which is dropped: use the question it returns"
		func(p *ai.PendingBoolean) *ai.PendingBoolean { return p.IfTrue("an advertisement") },
	},
}

// Embeddings are the methods of an embedding.
var Embeddings = []Case[*ai.PendingEmbedding]{
	{
		func(p *ai.PendingEmbedding) { p.Attach(ai.FromURL("https://example.com/a.png", "image/png")) }, // want "this Attach changes nothing, since it returns a new embedding, which is dropped: use the embedding it returns"
		func(p *ai.PendingEmbedding) *ai.PendingEmbedding {
			return p.Attach(ai.FromURL("https://example.com/a.png", "image/png"))
		},
	},
}

// Decisions are the answers to the approvals that a run asks for.
var Decisions = []Case[ai.Decisions]{
	{
		func(d ai.Decisions) { d.Approve("call-1") }, // want "this Approve changes nothing, since it returns a new decision list, which is dropped: use the decision list it returns"
		func(d ai.Decisions) ai.Decisions { return d.Approve("call-1") },
	},
	{
		func(d ai.Decisions) { d.Deny("call-1", "no") }, // want "this Deny changes nothing, since it returns a new decision list, which is dropped: use the decision list it returns"
		func(d ai.Decisions) ai.Decisions { return d.Deny("call-1", "no") },
	},
}

// Histories are the messages of a conversation.
var Histories = []Case[[]ai.Message]{
	{
		func(m []ai.Message) { ai.PruneMessages(m, ai.PruneOptions{KeepLastMessages: 1}) }, // want "this PruneMessages changes nothing, since it returns a new message list, which is dropped: use the message list it returns"
		func(m []ai.Message) []ai.Message { return ai.PruneMessages(m, ai.PruneOptions{KeepLastMessages: 1}) },
	},
}

// Locales are the languages of a context.
var Locales = []Case[context.Context]{
	{
		func(ctx context.Context) { lang.WithLocale(ctx, "es") }, // want "this WithLocale changes nothing, since it returns a new context, which is dropped: use the context it returns"
		func(ctx context.Context) context.Context { return lang.WithLocale(ctx, "es") },
	},
}
