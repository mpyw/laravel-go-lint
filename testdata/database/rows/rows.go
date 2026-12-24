// Package rows holds the cases of db.Rows that dbquery checks. The oracle asks for
// the SQL of each case of Inserts, which returns the error that the value holds.
package rows

import (
	"time"

	"go.laravel.com/db"

	"example.com/app/database/operator"
)

// A Built is a query whose SQL the oracle asks for.
type Built = operator.Built

type (
	address struct {
		City string
		Zip  string
	}
	base struct {
		ID        int64
		CreatedAt time.Time
	}
	user struct {
		base
		Name    string
		Email   string  `db:"email_address"`
		Secret  string  `db:"-"`
		Home    address `db:",embed"`
		private string
	}
	users []user
	named *user
	// A pair is an array.
	pair [2]user
)

// Rows isn't db's.
func Rows(any, ...string) db.Expr { return db.Raw("(1)") }

var (
	one    = user{Name: "a"}
	list   = []user{one}
	ids    = []int64{1}
	column = "name"
)

func insert(rows db.Expr) Built { return db.Table("rows_users").WhereRaw("(name) in (values ?)", rows) }

// Inserts are the cases of db.Rows.
var Inserts = []func() Built{
	func() Built { return insert(db.Rows(list, "name", "emial_address")) }, // want `Rows was given rows\.user, which has no field for the column emial_address(?<hint> \(did you mean "email_address"\?\))$`
	func() Built { return insert(db.Rows(list, "email")) },                 // want `Rows was given rows\.user, which has no field for the column email`
	func() Built { return insert(db.Rows(list, "Name")) },                  // want `Rows was given rows\.user, which has no field for the column Name(?<hint> \(did you mean "name"\?\))$`
	func() Built { return insert(db.Rows(list, "secret")) },                // want `Rows was given rows\.user, which has no field for the column secret`
	func() Built { return insert(db.Rows(list, "private")) },               // want `Rows was given rows\.user, which has no field for the column private`
	func() Built { return insert(db.Rows(list, "home")) },                  // want `Rows was given rows\.user, which has no field for the column home`
	func() Built { return insert(db.Rows([]*user{&one}, "nam")) },          // want `Rows was given rows\.user, which has no field for the column nam(?<hint> \(did you mean "name"\?\))$`
	func() Built { return insert(db.Rows([]named{&one}, "nam")) },          // want `Rows was given rows\.user, which has no field for the column nam(?<hint> \(did you mean "name"\?\))$`
	func() Built { return insert(db.Rows(users{one}, "nam")) },             // want `Rows was given rows\.user, which has no field for the column nam(?<hint> \(did you mean "name"\?\))$`
	func() Built { return insert(db.Rows([]time.Time{{}}, "at")) },         // want `Rows was given time\.Time, which has no field for the column at`
	// The first name that has no field is the framework's.
	func() Built { return insert(db.Rows(list, "one", "two")) }, // want `Rows was given rows\.user, which has no field for the column one`
	func() Built {
		return insert(db.Rows(
			list,
			"name",
			"nam", // want `Rows was given rows\.user, which has no field for the column nam(?<hint> \(did you mean "name"\?\))$`
		))
	},

	func() Built { return insert(db.Rows(ids, "id")) },                 // want `Rows needs rows that are structs or db\.Values, but it was given int64`
	func() Built { return insert(db.Rows([]*int64{&ids[0]}, "id")) },   // want `Rows needs rows that are structs or db\.Values, but it was given int64`
	func() Built { return insert(db.Rows([][]string{{"a"}}, "name")) }, // want `Rows needs rows that are structs or db\.Values, but it was given \[\]string`
	func() Built { return insert(db.Rows(ids, column)) },               // want `Rows needs rows that are structs or db\.Values, but it was given int64`

	func() Built { return insert(db.Rows(one, "name")) },                    // want `Rows needs a slice, but it was given rows\.user`
	func() Built { return insert(db.Rows(&list, "name")) },                  // want `Rows needs a slice, but it was given \*\[\]rows\.user`
	func() Built { return insert(db.Rows(db.Values{"name": "a"}, "name")) }, // want `Rows needs a slice, but it was given db\.Values`
	func() Built { return insert(db.Rows(nil, "name")) },                    // want `Rows needs a slice, but it was given <nil>`
	func() Built { return insert(db.Rows(one)) },                            // want `Rows needs a slice, but it was given rows\.user`

	func() Built { return insert(db.Rows(list)) }, // want `Rows needs at least one row and one column`
	func() Built { return insert(db.Rows(ids)) },  // want `Rows needs at least one row and one column`

	func() Built { return insert(db.Rows(list, "name", "email_address")) },
	func() Built { return insert(db.Rows(list, "id", "created_at", "home_city", "home_zip")) },
	func() Built { return insert(db.Rows([]*user{&one}, "name")) },
	func() Built { return insert(db.Rows(pair{one, one}, "name")) },
	func() Built { return insert(db.Rows([]db.Values{{"nam": "a"}}, "nam")) },
	func() Built { return insert(db.Rows([]map[string]string{{"nam": "a"}}, "nam")) },
	func() Built { return insert(db.Rows([]any{one}, "name")) },
	func() Built { return insert(db.Rows(list, column)) },
	func() Built { return insert(Rows(one, "nam")) },
}
