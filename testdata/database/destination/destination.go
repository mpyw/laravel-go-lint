// Package destination holds the cases of the destinations that dbquery
// checks: the values that db's functions and methods scan rows into. The
// oracle runs each case of Queries, Conns, and Sets.
package destination

import (
	"context"
	"unsafe"

	"go.laravel.com/db"

	"example.com/app/database/operator"
)

// A Built is a query whose SQL the oracle asks for. A case here has run its
// query already, and gives the error of that.
type Built = operator.Built

type ran struct{ err error }

func (r ran) ToSQL(context.Context) (string, []any, error) { return "", nil, r.err }

// Use gives the cases the context to read with, and makes the table that they
// read and write, with one row.
func Use(c context.Context) {
	ctx, conn = c, db.From(c)
	for _, statement := range []string{
		"create table destination_members (id integer primary key, name text not null)",
		"insert into destination_members (id, name) values (1, 'a')",
	} {
		if _, err := conn.Exec(ctx, statement); err != nil {
			panic(err)
		}
	}
}

type (
	member struct {
		ID   int64
		Name string
	}
	group      []member
	sink       *[]member
	box[T any] struct{ V T }
	dsts       []any
	// recent and store embed the framework's types, whose methods they have.
	recent struct{ *db.Query }
	store  struct{ *db.DB }
	// A copier has a method of the framework's name, which takes a value.
	copier struct{}
)

func (copier) GetInto(context.Context, any) error { return nil }

func both() (*member, *member) { return &one, &one }

func first(into *member) error { return members().FirstInto(ctx, into) }

// SelectInto isn't db's.
func SelectInto(context.Context, any, string) error { return nil }

const all = "select id, name from destination_members"

var (
	ctx      = context.Background()
	conn     *db.DB
	one      member
	people   []member
	team     group
	pointer  = &people
	pair     [2]member
	set      map[int64]member
	stream   chan member
	raw      []byte
	letter   byte
	anything any = &people
	values       = db.Values{"name": "b"}
)

func members() *db.Query { return db.Table("destination_members") }

func nobody() *db.Query { return members().WhereEq("id", -1) }

func missing() *db.Query { return db.Table("destination_missing") }

func load() []member { return people }

// Queries are the cases of db.Query.
var Queries = []func() Built{
	// GetInto needs a pointer to a slice, also when it finds no row, or no table.
	func() Built { return ran{members().GetInto(ctx, people)} }, // want `scanning rows needs a pointer to a slice, but it was given \[\]destination\.member`
	func() Built { return ran{nobody().GetInto(ctx, people)} },  // want `scanning rows needs a pointer to a slice, but it was given \[\]destination\.member`
	func() Built { return ran{missing().GetInto(ctx, people)} }, // want `scanning rows needs a pointer to a slice, but it was given \[\]destination\.member`
	func() Built { return ran{members().GetInto(ctx, one)} },    // want `scanning rows needs a pointer to a slice, but it was given destination\.member$`
	func() Built { return ran{members().GetInto(ctx, &one)} },   // want `scanning rows needs a pointer to a slice, but it was given \*destination\.member(?<hint> \(for one row, use FirstInto\))$`

	// The types of values, as %T prints them.
	func() Built { return ran{members().GetInto(ctx, nil)} },                  // want `scanning rows needs a pointer to a slice, but it was given <nil>`
	func() Built { return ran{members().GetInto(ctx, (nil))} },                // want `scanning rows needs a pointer to a slice, but it was given <nil>`
	func() Built { return ran{members().GetInto(ctx, team)} },                 // want `scanning rows needs a pointer to a slice, but it was given destination\.group`
	func() Built { return ran{members().Select("id").GetInto(ctx, &one.ID)} }, // want `scanning rows needs a pointer to a slice, but it was given \*int64$`
	func() Built { return ran{members().GetInto(ctx, &pair)} },                // want `scanning rows needs a pointer to a slice, but it was given \*\[2\]destination\.member`
	func() Built { return ran{members().GetInto(ctx, &pointer)} },             // want `scanning rows needs a pointer to a slice, but it was given \*\*\[\]destination\.member`
	func() Built { return ran{members().GetInto(ctx, &anything)} },            // want `scanning rows needs a pointer to a slice, but it was given \*interface \{\}`
	func() Built { return ran{members().GetInto(ctx, set)} },                  // want `scanning rows needs a pointer to a slice, but it was given map\[int64\]destination\.member`
	func() Built { return ran{members().GetInto(ctx, load)} },                 // want `scanning rows needs a pointer to a slice, but it was given func\(\) \[\]destination\.member`
	func() Built { return ran{members().GetInto(ctx, box[member]{})} },        // want `scanning rows needs a pointer to a slice, but it was given destination\.box\[example\.com/app/database/destination\.member\]`
	func() Built { return ran{members().GetInto(ctx, unsafe.Pointer(&one))} }, // want `scanning rows needs a pointer to a slice, but it was given unsafe\.Pointer`
	// A type declared in a function is named as any other.
	func() Built {
		type row struct{ ID int64 }
		return ran{members().GetInto(ctx, []row{})} // want `scanning rows needs a pointer to a slice, but it was given \[\]destination\.row`
	},

	func() Built { return ran{members().GetInto(ctx, &people)} },
	func() Built { return ran{members().GetInto(ctx, (&people))} },
	func() Built { return ran{members().GetInto(ctx, pointer)} },
	func() Built { return ran{members().GetInto(ctx, sink(&people))} },
	func() Built { return ran{members().GetInto(ctx, &team)} },
	func() Built { return ran{members().GetInto(ctx, new([]member))} },
	func() Built { return ran{members().GetInto(ctx, anything)} },
	func() Built { return ran{members().Select("id").GetInto(ctx, &raw)} },

	// A nil pointer is refused too.
	func() Built { return ran{members().GetInto(ctx, (*[]member)(nil))} },            // want `scanning rows needs a non-nil pointer to a slice, but it was given a nil \*\[\]destination\.member$`
	func() Built { return ran{members().GetInto(ctx, (sink)((nil)))} },               // want `scanning rows needs a non-nil pointer to a slice, but it was given a nil destination\.sink$`
	func() Built { return ran{members().GetInto(ctx, (*member)(nil))} },              // want `scanning rows needs a pointer to a slice, but it was given \*destination\.member(?<hint> \(for one row, use FirstInto\))$`
	func() Built { return ran{members().FirstInto(ctx, (*member)(nil))} },            // want `scanning a row needs a non-nil pointer, but it was given a nil \*destination\.member$`
	func() Built { return ran{members().SoleInto(ctx, (*member)(nil))} },             // want `^Sole needs a non-nil pointer, but it was given a nil \*destination\.member$`
	func() Built { return ran{nobody().DeleteReturningInto(ctx, (*[]member)(nil))} }, // want `scanning a row needs a non-nil pointer, but it was given a nil \*\[\]destination\.member$`

	// So is one in a variable that nothing sets.
	func() Built {
		var into *member
		return ran{members().FirstInto(ctx, into)} // want `scanning a row needs a non-nil pointer, but it was given a nil \*destination\.member(?<hint> \(into is nil here: set it with new first\))$`
	},
	func() Built {
		var into *[]member = nil
		return ran{members().GetInto(ctx, (into))} // want `scanning rows needs a non-nil pointer to a slice, but it was given a nil \*\[\]destination\.member(?<hint> \(into is nil here: set it with new first\))$`
	},
	func() Built {
		var _, into = &one, (*member)(nil)
		return ran{members().SoleInto(ctx, into)} // want `^Sole needs a non-nil pointer, but it was given a nil \*destination\.member(?<hint> \(into is nil here: set it with new first\))$`
	},
	func() Built {
		var into *member
		return ran{members().GetInto(ctx, into)} // want `scanning rows needs a pointer to a slice, but it was given \*destination\.member(?<hint> \(for one row, use FirstInto\))$`
	},
	func() Built {
		into := new(member)
		return ran{members().FirstInto(ctx, into)}
	},
	func() Built {
		var into *member
		into = new(member)
		return ran{members().FirstInto(ctx, into)}
	},
	func() Built {
		var into *member
		set := func(p **member) { *p = &one }
		set(&into)
		return ran{members().FirstInto(ctx, into)}
	},
	func() Built {
		var into *member
		func() { into = &one }()
		return ran{members().FirstInto(ctx, into)}
	},
	func() Built {
		var into = &one
		return ran{members().FirstInto(ctx, into)}
	},
	func() Built {
		var other, into = both()
		_ = other
		return ran{members().FirstInto(ctx, into)}
	},
	func() Built { return ran{first(&one)} },

	// SoleInto needs any pointer.
	func() Built { return ran{members().SoleInto(ctx, one)} },    // want `Sole needs a pointer, but it was given destination\.member`
	func() Built { return ran{missing().SoleInto(ctx, one)} },    // want `Sole needs a pointer, but it was given destination\.member`
	func() Built { return ran{members().SoleInto(ctx, people)} }, // want `Sole needs a pointer, but it was given \[\]destination\.member`
	func() Built { return ran{members().SoleInto(ctx, nil)} },    // want `Sole needs a pointer, but it was given <nil>`

	func() Built { return ran{members().SoleInto(ctx, &one)} },

	// FirstInto and FindInto need any pointer too.
	func() Built { return ran{members().FirstInto(ctx, one)} },                  // want `scanning a row needs a pointer, but it was given destination\.member$`
	func() Built { return ran{nobody().FirstInto(ctx, one)} },                   // want `scanning a row needs a pointer, but it was given destination\.member$`
	func() Built { return ran{members().FindInto(ctx, one, 1)} },                // want `scanning a row needs a pointer, but it was given destination\.member$`
	func() Built { return ran{members().FirstInto(ctx, nil)} },                  // want `scanning a row needs a pointer, but it was given <nil>$`
	func() Built { return ran{members().FirstInto(ctx, people)} },               // want `scanning a row needs a pointer, but it was given \[\]destination\.member(?<hint> \(to read every row, use GetInto with a pointer to the slice\))$`
	func() Built { return ran{members().FindInto(ctx, people, 1)} },             // want `scanning a row needs a pointer, but it was given \[\]destination\.member$`
	func() Built { return ran{members().Select("name").FirstInto(ctx, raw)} },   // want `scanning a row needs a pointer, but it was given \[\]uint8$`
	func() Built { return ran{members().FirstInto(ctx, pair)} },                 // want `scanning a row needs a pointer, but it was given \[2\]destination\.member$`
	func() Built { return ran{members().FirstInto(ctx, set)} },                  // want `scanning a row needs a pointer, but it was given map\[int64\]destination\.member$`
	func() Built { return ran{members().FirstInto(ctx, stream)} },               // want `scanning a row needs a pointer, but it was given chan destination\.member$`
	func() Built { return ran{members().FirstInto(ctx, load)} },                 // want `scanning a row needs a pointer, but it was given func\(\) \[\]destination\.member$`
	func() Built { return ran{members().FirstInto(ctx, one.ID)} },               // want `scanning a row needs a pointer, but it was given int64$`
	func() Built { return ran{members().FirstInto(ctx, one.Name)} },             // want `scanning a row needs a pointer, but it was given string$`
	func() Built { return ran{members().FirstInto(ctx, letter)} },               // want `scanning a row needs a pointer, but it was given uint8$`
	func() Built { return ran{members().FirstInto(ctx, 1)} },                    // want `scanning a row needs a pointer, but it was given int$`
	func() Built { return ran{members().FirstInto(ctx, unsafe.Pointer(&one))} }, // want `scanning a row needs a pointer, but it was given unsafe\.Pointer$`
	func() Built {
		type row struct{ ID int64 }
		return ran{members().Select("id").FirstInto(ctx, row{})} // want `scanning a row needs a pointer, but it was given destination\.row$`
	},

	func() Built { return ran{members().FirstInto(ctx, &one)} },
	func() Built { return ran{members().FirstInto(ctx, anything)} },
	func() Built { return ran{members().Select("id").FirstInto(ctx, &one.ID)} },
	func() Built { return ran{members().FindInto(ctx, &one, 1)} },
	func() Built { return ran{members().Select("name").FirstInto(ctx, &raw)} },
	// An error of database/sql, and no panic.
	func() Built { return ran{members().FirstInto(ctx, &people)} },

	// What a write returns goes into a pointer to a slice or to anything else. The
	// destination comes before the values, which the second write lacks.
	func() Built { return ran{members().InsertReturningInto(ctx, one, values)} },    // want `scanning a row needs a pointer, but it was given destination\.member$`
	func() Built { return ran{members().InsertReturningInto(ctx, people, values)} }, // want `scanning a row needs a pointer, but it was given \[\]destination\.member$`
	func() Built { return ran{members().InsertReturningInto(ctx, one)} },            // want `scanning a row needs a pointer, but it was given destination\.member$`
	func() Built { return ran{nobody().DeleteReturningInto(ctx, nil)} },             // want `scanning a row needs a pointer, but it was given <nil>$`
	func() Built { return ran{nobody().UpdateReturningInto(ctx, one, values)} },     // want `scanning a row needs a pointer, but it was given destination\.member$`
	func() Built { return ran{nobody().DeleteReturningInto(ctx, people)} },          // want `scanning a row needs a pointer, but it was given \[\]destination\.member$`

	func() Built { return ran{members().InsertReturningInto(ctx, &one, values)} },
	func() Built { return ran{members().InsertReturningInto(ctx, &people, values, values)} },
	func() Built { return ran{nobody().UpdateReturningInto(ctx, &people, values)} },
	func() Built { return ran{nobody().DeleteReturningInto(ctx, &people)} },

	// Calls written in other ways.
	func() Built { return ran{(members().GetInto)(ctx, people)} },            // want `scanning rows needs a pointer to a slice, but it was given \[\]destination\.member`
	func() Built { return ran{(*db.Query).GetInto(members(), ctx, people)} }, // want `scanning rows needs a pointer to a slice, but it was given \[\]destination\.member`
	func() Built { return ran{recent{members()}.GetInto(ctx, people)} },      // want `scanning rows needs a pointer to a slice, but it was given \[\]destination\.member`

	// The report is at the destination.
	func() Built {
		return ran{members().GetInto(
			ctx,
			people, // want `scanning rows needs a pointer to a slice, but it was given \[\]destination\.member`
		)}
	},

	func() Built { return ran{(*db.Query).GetInto(members(), ctx, &people)} },
	func() Built { return ran{copier{}.GetInto(ctx, people)} },
}

// Conns are the cases of db's functions and of db.DB, which run SQL.
var Conns = []func() Built{
	func() Built { return ran{db.SelectInto(ctx, people, all)} },       // want `scanning rows needs a pointer to a slice, but it was given \[\]destination\.member`
	func() Built { return ran{conn.SelectInto(ctx, &one, all)} },       // want `scanning rows needs a pointer to a slice, but it was given \*destination\.member(?<hint> \(for one row, use SelectOneInto\))$`
	func() Built { return ran{db.SelectOneInto(ctx, people, all)} },    // want `scanning a row needs a pointer, but it was given \[\]destination\.member(?<hint> \(to read every row, use SelectInto with a pointer to the slice\))$`
	func() Built { return ran{db.SelectOneInto(ctx, one, all)} },       // want `scanning a row needs a pointer, but it was given destination\.member$`
	func() Built { return ran{conn.SelectOneInto(ctx, one, all)} },     // want `scanning a row needs a pointer, but it was given destination\.member$`
	func() Built { return ran{store{conn}.SelectInto(ctx, one, all)} }, // want `scanning rows needs a pointer to a slice, but it was given destination\.member`

	func() Built { return ran{db.SelectInto(ctx, &people, all)} },
	func() Built { return ran{conn.SelectInto(ctx, &people, all)} },
	func() Built { return ran{db.SelectOneInto(ctx, &one, all)} },
	func() Built { return ran{conn.SelectOneInto(ctx, &one, all)} },
	func() Built { return ran{SelectInto(ctx, people, all)} },
}

// Sets are the cases of SelectSets. The framework panics on the first
// destination that it refuses, before it asks for the result sets.
var Sets = []func() Built{
	func() Built { return ran{db.SelectSets(ctx, []any{people}, all)} },       // want `scanning rows needs a pointer to a slice, but it was given \[\]destination\.member`
	func() Built { return ran{conn.SelectSets(ctx, []any{&one}, all)} },       // want `scanning rows needs a pointer to a slice, but it was given \*destination\.member$`
	func() Built { return ran{db.SelectSets(ctx, []any{nil}, all)} },          // want `scanning rows needs a pointer to a slice, but it was given <nil>`
	func() Built { return ran{db.SelectSets(ctx, ([]any{people}), all)} },     // want `scanning rows needs a pointer to a slice, but it was given \[\]destination\.member`
	func() Built { return ran{db.SelectSets(ctx, dsts{people}, all)} },        // want `scanning rows needs a pointer to a slice, but it was given \[\]destination\.member`
	func() Built { return ran{db.SelectSets(ctx, []any{0: people}, all)} },    // want `scanning rows needs a pointer to a slice, but it was given \[\]destination\.member`
	func() Built { return ran{db.SelectSets(ctx, []any{people, one}, all)} },  // want `scanning rows needs a pointer to a slice, but it was given \[\]destination\.member` `scanning rows needs a pointer to a slice, but it was given destination\.member`
	func() Built { return ran{db.SelectSets(ctx, []any{&people, one}, all)} }, // want `scanning rows needs a pointer to a slice, but it was given destination\.member`

	func() Built { return ran{db.SelectSets(ctx, []any{&people}, all)} },
	func() Built { return ran{db.SelectSets(ctx, []any{0: &people}, all)} },
	func() Built { return ran{db.SelectSets(ctx, []any{anything}, all)} },
	func() Built { return ran{db.SelectSets(ctx, []any{}, all)} },
	func() Built { return ran{db.SelectSets(ctx, nil, all)} },
}
