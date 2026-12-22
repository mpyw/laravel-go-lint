package oracle_test

import (
	"context"
	"testing"

	"go.laravel.com/db"
	"go.laravel.com/db/sqlite"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
)

// locally gives a type that it declares to each area's checks, and returns the
// framework's words of each.
func locally[T any](ctx context.Context) []string {
	type row struct{ ID int64 }
	_, _, err := db.Table("rows").WhereIn("id", row{1}).ToSQL(ctx)
	message := ""
	if err != nil {
		message = err.Error()
	}

	return []string{
		message,
		panicOf(func() { model.Query[row]().With("nope") }),
		panicOf(func() {
			var f row
			_ = validation.For(&f, rule.Field(&f.ID, rule.Each(rule.Max(10))))
		}),
	}
}

// TestAGenericFunctionsTypeIsNamedWithItsArguments shows why the analyzers are
// silent on a type declared in a generic function: the framework's words hold
// the types that the function was called with. The cases of the areas hold the
// names of the types that other functions declare.
func TestAGenericFunctionsTypeIsNamedWithItsArguments(t *testing.T) {
	conn, err := db.Open(db.Config{URL: "sqlite::memory:"}, sqlite.Driver)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = conn.Close() })
	want := []string{
		"db: WhereIn needs a slice or a subquery, but it was given oracle_test.row[int]",
		`model: row[int] has no relationship "nope": it has none, so tag a field such as model:"has_many"`,
		"validation: rule.Each on oracle_test.row[int].ID requires a slice, array, or map field, not int64",
	}
	for i, got := range locally[int](conn.Context(context.Background())) {
		if got != want[i] {
			t.Errorf("the framework says %q, not %q", got, want[i])
		}
	}
}
