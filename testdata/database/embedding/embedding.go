// Package embedding holds the cases of the embeddings that dbquery checks:
// the values of WhereVectorSimilarTo and OrderByVectorDistance. The oracle
// runs each case of Queries, Builders, and Panics.
package embedding

import (
	"go.laravel.com/db"
	"go.laravel.com/model"

	"example.com/app/database/operator"
	. "example.com/app/model/models"
)

// A Built is a query whose SQL the oracle asks for.
type Built = operator.Built

type (
	text string
	list []float32
	// A stored isn't a *db.Vector to a type switch, and a vector isn't a
	// db.Vector.
	stored *db.Vector
	vector db.Vector
	// A Vector isn't db's.
	Vector []float32
	// The aliases are the types themselves.
	words      = string
	floats     = []number
	number     = float32
	embedding  = db.Vector
	box[T any] struct{ V T }
	// near embeds a builder, whose methods it has.
	near struct{ *db.Query }
	// A finder has a method of the builder's name.
	finder struct{ q *db.Query }
)

func (f finder) WhereVectorSimilarTo(column string, value []float64, _ float64) *db.Query {
	return f.q.WhereEq(column, len(value))
}

var (
	column = "embedding"
	wide   = []float64{1}
	known  = db.Vector{1}
	absent *db.Vector
)

func docs() *db.Query { return db.Table("documents") }

func posts() *model.Builder[Post] { return model.Query[Post]() }

func ordering() (string, any) { return column, known }

// Queries are the cases of db.Query.
var Queries = []func() Built{
	func() Built { return docs().WhereVectorSimilarTo("embedding", wide, 0.4) }, // want `WhereVectorSimilarTo expects a string, db\.Vector, or \[\]float32, got \[\]float64(?<hint> \(make a new \[\]float32, and convert each number to float32\))$`
	func() Built { return docs().OrderByVectorDistance("embedding", wide) },     // want `OrderByVectorDistance expects a string, db\.Vector, or \[\]float32, got \[\]float64(?<hint> \(make a new \[\]float32, and convert each number to float32\))$`

	// The types of values, as %T prints them.
	func() Built { return docs().OrderByVectorDistance("embedding", 1) },                     // want `OrderByVectorDistance expects a string, db\.Vector, or \[\]float32, got int`
	func() Built { return docs().OrderByVectorDistance("embedding", &wide) },                 // want `OrderByVectorDistance expects a string, db\.Vector, or \[\]float32, got \*\[\]float64(?<hint> \(make a new \[\]float32, and convert each number to float32\))$`
	func() Built { return docs().OrderByVectorDistance("embedding", nil) },                   // want `OrderByVectorDistance expects a string, db\.Vector, or \[\]float32, got <nil>`
	func() Built { return docs().OrderByVectorDistance("embedding", []byte("a")) },           // want `OrderByVectorDistance expects a string, db\.Vector, or \[\]float32, got \[\]uint8`
	func() Built { return docs().OrderByVectorDistance("embedding", [1]float32{1}) },         // want `OrderByVectorDistance expects a string, db\.Vector, or \[\]float32, got \[1\]float32`
	func() Built { return docs().OrderByVectorDistance("embedding", &[]float32{1}) },         // want `OrderByVectorDistance expects a string, db\.Vector, or \[\]float32, got \*\[\]float32$`
	func() Built { return docs().OrderByVectorDistance("embedding", new("a")) },              // want `OrderByVectorDistance expects a string, db\.Vector, or \[\]float32, got \*string`
	func() Built { return docs().OrderByVectorDistance("embedding", text("a")) },             // want `OrderByVectorDistance expects a string, db\.Vector, or \[\]float32, got embedding\.text`
	func() Built { return docs().OrderByVectorDistance("embedding", list{1}) },               // want `OrderByVectorDistance expects a string, db\.Vector, or \[\]float32, got embedding\.list$`
	func() Built { return docs().OrderByVectorDistance("embedding", vector{1}) },             // want `OrderByVectorDistance expects a string, db\.Vector, or \[\]float32, got embedding\.vector`
	func() Built { return docs().OrderByVectorDistance("embedding", Vector{1}) },             // want `OrderByVectorDistance expects a string, db\.Vector, or \[\]float32, got embedding\.Vector`
	func() Built { return docs().OrderByVectorDistance("embedding", stored(&known)) },        // want `OrderByVectorDistance expects a string, db\.Vector, or \[\]float32, got embedding\.stored`
	func() Built { return docs().OrderByVectorDistance("embedding", new(&known)) },           // want `OrderByVectorDistance expects a string, db\.Vector, or \[\]float32, got \*\*db\.Vector`
	func() Built { return docs().OrderByVectorDistance("embedding", []db.Vector{known}) },    // want `OrderByVectorDistance expects a string, db\.Vector, or \[\]float32, got \[\]db\.Vector$`
	func() Built { return docs().OrderByVectorDistance("embedding", db.Raw("embedding")) },   // want `OrderByVectorDistance expects a string, db\.Vector, or \[\]float32, got db\.Expr`
	func() Built { return docs().OrderByVectorDistance("embedding", docs()) },                // want `OrderByVectorDistance expects a string, db\.Vector, or \[\]float32, got \*db\.Query`
	func() Built { return docs().OrderByVectorDistance("embedding", box[db.Vector]{known}) }, // want `OrderByVectorDistance expects a string, db\.Vector, or \[\]float32, got embedding\.box\[go\.laravel\.com/db\.Vector\]`

	// A column that isn't a constant, since the builder checks it later.
	func() Built { return docs().OrderByVectorDistance(column, wide) }, // want `OrderByVectorDistance expects a string, db\.Vector, or \[\]float32, got \[\]float64(?<hint> \(make a new \[\]float32, and convert each number to float32\))$`

	// Calls written in other ways.
	func() Built { return (*db.Query).OrderByVectorDistance(docs(), "embedding", wide) }, // want `OrderByVectorDistance expects a string, db\.Vector, or \[\]float32, got \[\]float64(?<hint> \(make a new \[\]float32, and convert each number to float32\))$`
	func() Built { return near{docs()}.OrderByVectorDistance("embedding", wide) },        // want `OrderByVectorDistance expects a string, db\.Vector, or \[\]float32, got \[\]float64(?<hint> \(make a new \[\]float32, and convert each number to float32\))$`

	// A report is at its value.
	func() Built {
		return docs().
			WhereEq("id", 1).
			OrderByVectorDistance("embedding", wide) // want `OrderByVectorDistance expects a string, db\.Vector, or \[\]float32, got \[\]float64(?<hint> \(make a new \[\]float32, and convert each number to float32\))$`
	},

	// SQLite has no vectors, so each query fails for that reason alone.
	func() Built { return docs().WhereVectorSimilarTo("embedding", known, 0.4) },
	func() Built { return docs().WhereVectorSimilarTo("embedding", "wineries", 0.4) },
	func() Built { return docs().WhereVectorSimilarTo("embedding", []float32{1}, 0.4) },
	func() Built { return docs().OrderByVectorDistance("embedding", known) },
	func() Built { return docs().OrderByVectorDistance("embedding", &known) },
	func() Built { return docs().OrderByVectorDistance("embedding", absent) },
	func() Built { return docs().OrderByVectorDistance("embedding", "wineries") },
	func() Built { return docs().OrderByVectorDistance("embedding", []float32(nil)) },
	func() Built { return docs().OrderByVectorDistance("embedding", words("wineries")) },
	func() Built { return docs().OrderByVectorDistance("embedding", floats{1}) },
	func() Built { return docs().OrderByVectorDistance("embedding", embedding{1}) },
	func() Built { return docs().OrderByVectorDistance("embedding", db.Embed("wineries")) },
	func() Built { return docs().OrderByVectorDistance(ordering()) },
	func() Built { return finder{docs()}.WhereVectorSimilarTo("embedding", wide, 0.4) },
}

// Builders are the cases of model.Builder.
var Builders = []func() Built{
	func() Built { return posts().WhereVectorSimilarTo("title", wide, 0.4) }, // want `WhereVectorSimilarTo expects a string, db\.Vector, or \[\]float32, got \[\]float64(?<hint> \(make a new \[\]float32, and convert each number to float32\))$`
	func() Built { return posts().OrderByVectorDistance("title", wide) },     // want `OrderByVectorDistance expects a string, db\.Vector, or \[\]float32, got \[\]float64(?<hint> \(make a new \[\]float32, and convert each number to float32\))$`

	func() Built { return posts().WhereVectorSimilarTo("title", known, 0.4) },
	func() Built { return posts().OrderByVectorDistance("title", "wineries") },
}

// Panics are calls with a value that isn't an embedding whose column the
// framework panics on first. modelcolumn reports each, and dbquery none.
var Panics = []func() Built{
	func() Built { return posts().WhereVectorSimilarTo("titel", wide, 0.4) },
	func() Built { return posts().OrderByVectorDistance("titel", wide) },
}
