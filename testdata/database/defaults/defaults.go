// Package defaults holds the cases of the column defaults that dbmigrate
// checks. The oracle creates a table with the column of each case of Columns
// and Raws.
package defaults

import (
	"context"
	"database/sql"
	"encoding/json"
	"time"

	"go.laravel.com/db"
	"go.laravel.com/schema"

	"example.com/app/database/operator"
)

// A Built is a query whose SQL the oracle asks for. A case here has created
// its table already, and gives the error of that.
type Built = operator.Built

type done struct{ err error }

func (d done) ToSQL(context.Context) (string, []any, error) { return "", nil, d.err }

var ctx = context.Background()

// Use gives the cases the context to create their tables with.
func Use(c context.Context) { ctx = c }

// Created creates a table with the column that add gives it, and drops it.
func Created(add func(T) C) Built {
	err := schema.Create(ctx, "defaults", func(t *schema.Blueprint) { add(t) })
	if err == nil {
		err = schema.Drop(ctx, "defaults")
	}

	return done{err}
}

// T and C keep a case on one line, where its want is found.
type (
	T = *schema.Blueprint
	C = *db.Column
)

type (
	status string
	// A raw isn't a db.Expr to a type switch, and an Expr isn't db's.
	raw  db.Expr
	Expr struct{ SQL string }
	// The aliases are the types themselves.
	text       = string
	expression = db.Expr
	box[V any] struct{ V V }
	// table embeds a blueprint, whose methods it has.
	table struct{ *schema.Blueprint }
	// A lazy has a method of the column's name.
	lazy struct{ c C }
)

func (l lazy) Default(s status) C { return l.c.Default(string(s)) }

const (
	draft  status = "draft"
	column        = "status"
)

var (
	absent *string
	today  = db.Raw("(current_date)")
	// The interfaces hold what the framework takes.
	anything any = "draft"
	inner    any = db.Raw("1")
	none     []any
)

// Raw isn't db's.
func Raw(sql string, _ int) db.Expr { return db.Raw(sql) }

func parts() (string, any) { return "(?)", inner }

// Columns are the cases of a default of any type but db.Expr.
var Columns = []func(T) C{
	func(t T) C { return t.String("status").Default(draft) },                  // want "the default of `status` is a defaults\\.status: use a string, a number, a bool, or db\\.Raw"
	func(t T) C { return t.Integer("timeout").Default(30 * time.Second) },     // want "the default of `timeout` is a time\\.Duration: use a string, a number, a bool, or db\\.Raw"
	func(t T) C { return t.Timestamp("starts_at").Default(time.Time{}) },      // want "the default of `starts_at` is a time\\.Time: use a string, a number, a bool, or db\\.Raw"
	func(t T) C { return t.JSON("tags").Default([]string{}) },                 // want "the default of `tags` is a \\[\\]string: use a string, a number, a bool, or db\\.Raw"
	func(t T) C { return t.Enum("plan", "draft", "sent").Default(draft) },     // want "the default of `plan` is a defaults\\.status: use a string, a number, a bool, or db\\.Raw"
	func(t T) C { return t.Decimal("price", 8, 2).Default(json.Number("1")) }, // want "the default of `price` is a json\\.Number: use a string, a number, a bool, or db\\.Raw"

	// The types of values, as %T prints them.
	func(t T) C { return t.Binary("data").Default([]byte("a")) },         // want "the default of `data` is a \\[\\]uint8: use a string, a number, a bool, or db\\.Raw"
	func(t T) C { return t.String("name").Default(new("a")) },            // want "the default of `name` is a \\*string: use a string, a number, a bool, or db\\.Raw"
	func(t T) C { return t.String("name").Default(absent) },              // want "the default of `name` is a \\*string: use a string, a number, a bool, or db\\.Raw"
	func(t T) C { return t.String("name").Default(sql.NullString{}) },    // want "the default of `name` is a sql\\.NullString: use a string, a number, a bool, or db\\.Raw"
	func(t T) C { return t.JSON("options").Default(db.Values{}) },        // want "the default of `options` is a db\\.Values: use a string, a number, a bool, or db\\.Raw"
	func(t T) C { return t.Integer("votes").Default(uintptr(1)) },        // want "the default of `votes` is a uintptr: use a string, a number, a bool, or db\\.Raw"
	func(t T) C { return t.Integer("votes").Default(1i) },                // want "the default of `votes` is a complex128: use a string, a number, a bool, or db\\.Raw"
	func(t T) C { return t.Date("day").Default(&today) },                 // want "the default of `day` is a \\*db\\.Expr: use a string, a number, a bool, or db\\.Raw"
	func(t T) C { return t.Date("day").Default(raw(today)) },             // want "the default of `day` is a defaults\\.raw: use a string, a number, a bool, or db\\.Raw"
	func(t T) C { return t.Date("day").Default(Expr{"(current_date)"}) }, // want "the default of `day` is a defaults\\.Expr: use a string, a number, a bool, or db\\.Raw"
	func(t T) C { return t.Date("day").Default(box[db.Expr]{today}) },    // want "the default of `day` is a defaults\\.box\\[go\\.laravel\\.com/db\\.Expr\\]: use a string, a number, a bool, or db\\.Raw"

	// Calls written in other ways, and between other modifiers.
	func(t T) C { return t.String(column).Default(draft) },                                 // want "the default of `status` is a defaults\\.status: use a string, a number, a bool, or db\\.Raw"
	func(t T) C { return t.String("status").Length(50).Nullable().Default(draft).Index() }, // want "the default of `status` is a defaults\\.status: use a string, a number, a bool, or db\\.Raw"
	func(t T) C { return t.String("status").Default(draft).Default("draft") },              // want "the default of `status` is a defaults\\.status: use a string, a number, a bool, or db\\.Raw"
	func(t T) C { return t.Integer("votes").StoredAs("1").Default(time.Second) },           // want "the default of `votes` is a time\\.Duration: use a string, a number, a bool, or db\\.Raw"
	func(t T) C { return (t.String("status")).Default((draft)) },                           // want "the default of `status` is a defaults\\.status: use a string, a number, a bool, or db\\.Raw"
	func(t T) C { return table{t}.String("status").Default(draft) },                        // want "the default of `status` is a defaults\\.status: use a string, a number, a bool, or db\\.Raw"
	func(t T) C { return (*db.Column).Default(t.String("status"), draft) },                 // want "the default of `status` is a defaults\\.status: use a string, a number, a bool, or db\\.Raw"
	func(t T) C { return (*db.Column).Nullable(t.String("status")).Default(draft) },        // want "the default of `status` is a defaults\\.status: use a string, a number, a bool, or db\\.Raw"
	func(t T) C { return (*schema.Blueprint).String(t, "status").Default(draft) },          // want "the default of `status` is a defaults\\.status: use a string, a number, a bool, or db\\.Raw"

	// A report is at its value.
	func(t T) C {
		return t.String("status").
			Nullable().
			Default(draft) // want "the default of `status` is a defaults\\.status: use a string, a number, a bool, or db\\.Raw"
	},

	// Each type that the framework takes.
	func(t T) C { return t.String("status").Default("draft") },
	func(t T) C { return t.String("status").Default(string(draft)) },
	func(t T) C { return t.String("status").Default(text("draft")) },
	func(t T) C { return t.String("status").Default(nil) },
	func(t T) C { return t.String("status").Default(column) },
	func(t T) C { return t.Boolean("active").Default(false) },
	func(t T) C { return t.Boolean("active").Default(absent == nil) },
	func(t T) C { return t.Integer("votes").Default(0) },
	func(t T) C { return t.Integer("votes").Default('a') },
	func(t T) C { return t.Integer("votes").Default(rune(1)) },
	func(t T) C { return t.Integer("votes").Default(int8(1)) },
	func(t T) C { return t.Integer("votes").Default(int16(1)) },
	func(t T) C { return t.Integer("votes").Default(int32(1)) },
	func(t T) C { return t.Integer("votes").Default(int64(1)) },
	func(t T) C { return t.Integer("votes").Default(uint(1)) },
	func(t T) C { return t.Integer("votes").Default(byte(1)) },
	func(t T) C { return t.Integer("votes").Default(uint16(1)) },
	func(t T) C { return t.Integer("votes").Default(uint32(1)) },
	func(t T) C { return t.Integer("votes").Default(uint64(1)) },
	func(t T) C { return t.Double("rate").Default(1.5) },
	func(t T) C { return t.Double("rate").Default(float32(1.5)) },
	func(t T) C { return t.String("status").Default(anything) },
	func(t T) C { return with(t, "draft") },

	// Another method of the column, and one of another type.
	func(t T) C { return t.String("status").Lock(db.LockNone) },
	func(t T) C { return lazy{t.String("status")}.Default(draft) },

	// SQLite refuses the column first, as each database but some does.
	func(t T) C { return t.Set("flags", "a", "b").Default([]string{"a"}) },
	func(t T) C { return t.Vector("embedding", 3).Default(db.Vector{1, 2, 3}) },
}

func with[V any](t T, value V) C { return t.String("status").Default(value) }

// Raws are the cases of a db.Expr.
var Raws = []func(T) C{
	func(t T) C { return t.Integer("votes").Default(db.Raw("(?)", 1)) },           // want "the default of `votes` can't have \\? placeholders: write its values into the SQL"
	func(t T) C { return t.String("name").Default(db.Raw("(? || ?)", "a", "b")) }, // want "the default of `name` can't have \\? placeholders: write its values into the SQL"
	func(t T) C { return t.String("name").Default((db.Raw("(?)", nil))) },         // want "the default of `name` can't have \\? placeholders: write its values into the SQL"
	func(t T) C { return t.String("name").Default(db.Raw("(?)", raw(today))) },    // want "the default of `name` can't have \\? placeholders: write its values into the SQL"
	func(t T) C {
		return t.Integer("votes").
			Default(db.Raw("(?)", 1)) // want "the default of `votes` can't have \\? placeholders: write its values into the SQL"
	},
	// No placeholder takes the argument.
	func(t T) C { return t.String("name").Default(db.Raw("(1)", 1)) }, // want "the default of `name` can't have \\? placeholders: write its values into the SQL"

	func(t T) C { return t.Date("day").Default(today) },
	func(t T) C { return t.Date("day").Default(expression{SQL: "(current_date)"}) },
	func(t T) C { return t.String("name").Default(db.Raw("'why?'")) },
	func(t T) C { return t.Integer("votes").Default(db.Raw("(?)", db.Raw("1"))) },
	func(t T) C { return t.Integer("votes").Default(db.Raw("(?)", inner)) },
	func(t T) C { return t.Integer("votes").Default(db.Raw("(1)", none...)) },
	func(t T) C { return t.Integer("votes").Default(db.Raw(parts())) },
	func(t T) C { return t.Integer("votes").Default(Raw("(1)", 1)) },
	// The error of db.In or db.Rows takes the arguments away, and the default
	// has no SQL.
	func(t T) C { return t.Integer("votes").Default(db.Raw("(? + ?)", db.In(1), 1)) },
	func(t T) C { return t.Integer("votes").Default(db.Rows([]db.Values{}, "votes")) },
}
