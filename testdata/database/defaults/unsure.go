package defaults

import "go.laravel.com/db"

var (
	name         = "status"
	enum     any = draft
	counted      = db.Raw("(?)", 1)
	values       = []any{1}
	argument any = 1
)

// A maker names its columns in its own way.
type maker struct{ t T }

func (m maker) String(name string) C { return m.t.String("order_" + name) }

func named(t T) C { return t.String("status") }

func both(t T) (C, any) { return t.String("status"), draft }

func priced() (string, int, int) { return name, 8, 2 }

// Unsure are defaults that the analyzer leaves alone, and that the framework
// refuses. The oracle doesn't run them.
var Unsure = []func(T) C{
	// The type isn't known, or how %T prints it: a struct literal in a type
	// argument.
	func(t T) C { return t.String("status").Default(enum) },
	func(t T) C { return t.String("status").Default(box[struct{ X int }]{}) },

	// The words hold the column's name.
	func(t T) C { return t.String(name).Default(draft) },
	func(t T) C { return t.Decimal(priced()).Default(draft) },
	func(t T) C { return t.ID().Default(draft) },
	func(t T) C { return named(t).Default(draft) },
	func(t T) C { return maker{t}.String("status").Default(draft) },
	func(t T) C { return (*db.Column).Default(both(t)) },
	func(t T) C { c := t.String("status"); return c.Default(draft) },
	func(t T) C { set := t.String("status").Default; return set(draft) },

	// The arguments aren't in the call, or one is a db.Expr.
	func(t T) C { return t.Integer("votes").Default(counted) },
	func(t T) C { return t.Integer("votes").Default(db.Expr{SQL: "(?)", Args: values}) },
	func(t T) C { return t.Integer("votes").Default(db.In([]int{1})) },
	func(t T) C { return t.Integer("votes").Default(db.Raw("(?)", values...)) },
	func(t T) C { return t.Integer("votes").Default(db.Raw("(?)", argument)) },
	func(t T) C { return t.Integer("votes").Default(db.Raw("(? + ?)", db.Raw("1"), 1)) },
}

// Later are defaults that the framework refuses once an earlier mistake is
// fixed.
var Later = []func(T) C{
	func(t T) C { return t.Enum("plan").Default(draft) },              // want "the enum column `plan` needs at least one value" "the default of `plan` is a defaults\\.status: use a string, a number, a bool, or db\\.Raw"
	func(t T) C { return t.String("status").Fixed().Default(draft) },  // want "Fixed is for Binary columns, but `status` isn't one(?<hint> \\(for text of a fixed length, use Char without Fixed\\))$" "the default of `status` is a defaults\\.status: use a string, a number, a bool, or db\\.Raw"
	func(t T) C { return t.String("status").Change().Default(draft) }, // want "the default of `status` is a defaults\\.status: use a string, a number, a bool, or db\\.Raw"
}

// generic takes a value of any type.
func generic[V any](t T, value V) []C {
	return []C{
		t.String("status").Default([]V{value}),
		t.String("status").Default(db.Raw("(?)", value)),
		t.String("status").Default(draft), // want "the default of `status` is a defaults\\.status: use a string, a number, a bool, or db\\.Raw"
	}
}
