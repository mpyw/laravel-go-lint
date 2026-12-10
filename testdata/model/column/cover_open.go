package column

import (
	"go.laravel.com/model"

	. "example.com/app/model/models"
)

// Cases for rows of proof/INVARIANTS.md that nothing checked before.
func init() {
	Models = append(Models,
		// B2: of two embeds called total, the framework takes the first.
		func() { model.Query[TwoTotals]().Where("total", "=", money) },
		func() { model.Query[TwoTotals]().Where("total", ">", money) },  // want `TwoTotals's total spans several columns, so a condition on it compares with =, not >: compare one of its columns, such as total_amount`
		func() { model.Query[TwoTotals]().Where("total", "=", Coin{}) }, // want `TwoTotals's total is a models\.Money, which spans the columns total_\*, but it was given a models\.Coin`
		func() { model.Query[TwoTotals]().Where("total_cents", "=", 1) },

		// B1b: embeds that db.Fields gives no columns.
		func() {
			model.Query[DeepEmbeds]().Where("cost", "=", money).Where("price", "=", &money).Where("country_id", "=", 1)
		},
		func() { model.Query[DeepEmbeds]().Where("cost", ">", money) },  // want `DeepEmbeds's cost spans several columns, so a condition on it compares with =, not >: compare one of its columns, such as cost_amount`
		func() { model.Query[DeepEmbeds]().Where("price", "<", money) }, // want `DeepEmbeds's price spans several columns, so a condition on it compares with =, not <: compare one of its columns, such as price_amount`
		func() { model.Query[DeepEmbeds]().Where("-", "!=", money) },    // want `DeepEmbeds's - spans several columns, so a condition on it compares with =, not !=: compare one of its columns, such as -_amount`
		func() { model.Query[DeepEmbeds]().Where("country", "=", 1) },   // want `DeepEmbeds's country is a \*models\.Country, which spans the columns country_\*, but it was given a int`

		// B5b: join rows of another shape.
		func() { model.Related[UserRole](&User{ID: 1}, "roles").Where("name", "=", "x") },
		func() { model.Query[PtrJoin]() },    // want "models\\.PtrJoin holds a join row, so it embeds the related model and has one other field, a struct tagged model:\"join\", as in struct \\{ Role; Join Membership `model:\"join\"` \\}"
		func() { model.Query[PtrRowJoin]() }, // want "models\\.PtrRowJoin holds a join row, so it embeds the related model and has one other field, a struct tagged model:\"join\", as in struct \\{ Role; Join Membership `model:\"join\"` \\}"

		// B12b: the kinds in the non-struct message.
		func() { model.Query[Country]() },
		func() { model.Query[[]int]() },          // want `a model is a struct with an ID field, but \[\]int is a slice`
		func() { model.Query[[2]int]() },         // want `a model is a struct with an ID field, but \[2\]int is a array`
		func() { model.Query[map[string]int]() }, // want `a model is a struct with an ID field, but map\[string\]int is a map`
		func() { model.Query[chan int]() },       // want `a model is a struct with an ID field, but chan int is a chan`
		func() { model.Query[func()]() },         // want `a model is a struct with an ID field, but func\(\) is a func`
		func() { model.Query[error]() },          // want `a model is a struct with an ID field, but error is a interface`
		func() { model.Query[any]() },            // want `a model is a struct with an ID field, but interface \{\} is a interface`
		func() { model.Query[*int]() },           // want `a model is a struct with an ID field, but \*int is a ptr`

		// N2b: the framework panics on these in words the analysis can't
		// tell, so the cases only build the calls. VarRouted, in
		// cover_schema.go, runs.
		func() { _ = func() { model.Query[TwoHooks]().Where("nope", "=", 1) } },
		func() { _ = func() { model.Query[VarMisrouted]().Where("nope", "=", 1) } },
	)
}
