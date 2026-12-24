package column

import (
	"go.laravel.com/model"

	. "example.com/app/model/models"
)

// Cases for the steps of reading a model's schema.
func init() {
	Models = append(Models,
		func() { model.Query[HookAndEmbed]() }, // want `models\.HookAndEmbed's Creating method is func\(\*models\.HookAndEmbed, int\) error, but a hook is func\(context\.Context\) error, so it would never run(?<hint> \(declare it as Creating\(ctx context\.Context\) error\))$`
		func() { model.Query[BadJoin]() },      // want "models\\.BadJoin holds a join row, so it embeds the related model and has one other field, a struct tagged model:\"join\", as in struct \\{ Role; Join Membership `model:\"join\"` \\}"
		func() { model.Query[VarRouted]().Where("name", "=", "x") },
		func() { model.Query[PtrKeyed]().Where("nope", "=", "x") },    // want `PtrKeyed has no column "nope": its columns are id, name`
		func() { model.Query[ShadowedKey]().Where("nope", "=", "x") }, // want `ShadowedKey has no column "nope": its columns are id`
		func() { model.Query[Revisit]().Where("nope", "=", "x") },     // want `Revisit has no column "nope": its columns are name, id`
		func() { model.Query[Scored]().Where("nope", "=", "x") },      // want `Scored has no column "nope": its columns are score, id`
		func() { model.Query[TwiceTop]() },                            // want `a model's key is its ID field, but models\.TwiceTop has no ID column`
		// model.Model adds no column, by value, by pointer, or through a
		// struct of the user's, once or twice. A join row counts it as
		// a field.
		func() { model.Query[Article]().Where("model", "=", "x") }, // want `Article has no column "model": its columns are id, user_id, title`
		func() { model.Query[Draft]().Where("model", "=", "x") },   // want `Draft has no column "model": its columns are id, article_id`
		func() { model.Query[Memo]().Where("model", "=", "x") },    // want `Memo has no column "model": its columns are created_by, id, body`
		func() { model.Query[Twice]().Where("model", "=", "x") },   // want `Twice has no column "model": its columns are created_by, id`
		func() { model.Query[Article]().Where("title", "=", "x").With("user") },
		func() { model.Query[BaseJoin]() }, // want "models\\.BaseJoin holds a join row, so it embeds the related model and has one other field, a struct tagged model:\"join\", as in struct \\{ Role; Join Membership `model:\"join\"` \\}"
		// The framework panics reading these in words the analysis can't
		// tell, or overflows its stack, which would end the oracle, so the
		// cases only build the calls.
		func() { _ = func() { model.Query[LiteralEmbed]().Where("nope", "=", 1) } },
		func() { _ = func() { model.Query[LoopJoin]() } },
		func() { _ = func() { model.Query[OuterCycle]().Where("nope", "=", 1) } },
	)
}
