package oracle_test

import (
	"context"
	"fmt"
	"log/slog"
	"testing"

	"go.laravel.com"
	"go.laravel.com/ai"
	"go.laravel.com/db"
	"go.laravel.com/db/sqlite"
	"go.laravel.com/lang"

	"example.com/app/route/builder"
)

// TestADroppedCopyOfAiOrLangHasNoEffect runs the cases of package builder that are of
// ai and lang. A value is compared by all that it holds.
func TestADroppedCopyOfAiOrLangHasNoEffect(t *testing.T) {
	held := func(value any) string { return fmt.Sprintf("%+v", value) }
	drops(t, "Agents", builder.Agents, func() ai.Definition[string] { return ai.Agent("support") },
		func(_ *testing.T, a ai.Definition[string]) string { return held(a) })
	drops(t, "Prompts", builder.Prompts, func() ai.Pending[string] { return ai.Prompt("Hi") },
		func(_ *testing.T, p ai.Pending[string]) string { return held(p) })
	drops(t, "Images", builder.Images, func() *ai.PendingImage { return ai.Image("a cat") },
		func(_ *testing.T, p *ai.PendingImage) string { return held(*p) })
	drops(t, "Questions", builder.Questions, func() *ai.PendingBoolean { return ai.Classify("Buy now").Decide("Is it spam?") },
		func(_ *testing.T, p *ai.PendingBoolean) string { return held(*p) })
	drops(t, "Embeddings", builder.Embeddings, func() *ai.PendingEmbedding { return ai.Embed("a cat") },
		func(_ *testing.T, p *ai.PendingEmbedding) string { return held(*p) })
	drops(t, "Decisions", builder.Decisions, ai.NewDecisions,
		func(_ *testing.T, d ai.Decisions) string { return held(d) })
	drops(t, "Histories", builder.Histories, func() []ai.Message {
		return []ai.Message{ai.UserMessage("Hello"), ai.UserMessage("Where is my order?")}
	}, func(_ *testing.T, m []ai.Message) string { return held(m) })

	app, err := laravel.New(laravel.Options{Config: appConfig(), Drivers: []db.Driver{sqlite.Driver}, Logger: slog.New(slog.DiscardHandler)})
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = app.Close() }()
	drops(t, "Locales", builder.Locales, func() context.Context { return app.Context(t.Context()) },
		func(_ *testing.T, ctx context.Context) string { return lang.Locale(ctx) })
}
