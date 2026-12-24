// Package bound holds raw SQL with a slice for in (?), for dbquery. The wants are
// in our words, since each driver has its own. The oracle runs each case of
// Queries on SQLite. One with a want must bind the slice as one value, which the
// driver refuses, and one without must pass.
package bound

import (
	"context"
	"database/sql/driver"
	"encoding/json"
	"strings"
	"time"

	"go.laravel.com/db"
	"go.laravel.com/model"
)

type (
	status string
	level  uint8
	roles  []string
	bytes  []byte
	// A csv binds as one text.
	csv []string
	// A code binds as its number.
	code struct{ n int64 }
	// A Tag is a model, and a row of the table bound_tags.
	Tag struct {
		ID   int64
		Name string
	}
	store struct{ *db.DB }
)

func (Tag) TableName() string { return "bound_tags" }

func (c csv) Value() (driver.Value, error) { return strings.Join(c, ","), nil }

func (c code) Value() (driver.Value, error) { return c.n, nil }

// Select isn't db's.
func Select(context.Context, string, ...any) error { return nil }

const byID = "select * from bound_tags where id in (?)"

var (
	id     int64 = 1
	ids          = []int64{1, 2}
	names        = []string{"a", "b"}
	values       = []any{1, 2}
	texts        = [][]byte{[]byte("a")}
	days         = []time.Time{{}}
	codes        = []code{{1}}
)

func tags() *db.Query { return db.Table("bound_tags") }

func only(_ any, err error) error { return err }

// Queries each run one query with the context.
var Queries = []func(ctx context.Context) error{
	// Each function that takes SQL and its values.
	func(ctx context.Context) error { return only(db.Select[Tag](ctx, byID, ids)) },           // want `^in \(\?\) doesn't get the items of ids, since db binds a \[\]int64 as one value: write db\.In\(ids\) instead of ids$`
	func(ctx context.Context) error { return only(db.SelectOne[Tag](ctx, byID, ids)) },        // want `^in \(\?\) doesn't get the items of ids, since db binds a \[\]int64 as one value: write db\.In\(ids\) instead of ids$`
	func(ctx context.Context) error { return db.SelectInto(ctx, &[]Tag{}, byID, ids) },        // want `^in \(\?\) doesn't get the items of ids, since db binds a \[\]int64 as one value: write db\.In\(ids\) instead of ids$`
	func(ctx context.Context) error { return db.SelectOneInto(ctx, &Tag{}, byID, ids) },       // want `^in \(\?\) doesn't get the items of ids, since db binds a \[\]int64 as one value: write db\.In\(ids\) instead of ids$`
	func(ctx context.Context) error { return db.SelectSets(ctx, []any{&[]Tag{}}, byID, ids) }, // want `^in \(\?\) doesn't get the items of ids, since db binds a \[\]int64 as one value: write db\.In\(ids\) instead of ids$`
	func(ctx context.Context) error {
		return only(db.Exec(ctx, "delete from bound_tags where id in (?)", ids)) // want `^in \(\?\) doesn't get the items of ids, since db binds a \[\]int64 as one value: write db\.In\(ids\) instead of ids$`
	},
	func(ctx context.Context) error {
		for _, err := range db.Cursor[Tag](ctx, byID, ids) { // want `^in \(\?\) doesn't get the items of ids, since db binds a \[\]int64 as one value: write db\.In\(ids\) instead of ids$`
			return err
		}
		return nil
	},
	func(ctx context.Context) error { return only(db.From(ctx).Select[Tag](ctx, byID, ids)) },      // want `^in \(\?\) doesn't get the items of ids, since db binds a \[\]int64 as one value: write db\.In\(ids\) instead of ids$`
	func(ctx context.Context) error { return only(store{db.From(ctx)}.Exec(ctx, byID, ids)) },      // want `^in \(\?\) doesn't get the items of ids, since db binds a \[\]int64 as one value: write db\.In\(ids\) instead of ids$`
	func(ctx context.Context) error { return only(tags().WhereRaw("id in (?)", ids).Exists(ctx)) }, // want `^in \(\?\) doesn't get the items of ids, since db binds a \[\]int64 as one value: write db\.In\(ids\) instead of ids$`
	func(ctx context.Context) error {
		return only(tags().Where("id", "=", 9).OrWhereRaw("id in (?)", ids).Exists(ctx)) // want `^in \(\?\) doesn't get the items of ids, since db binds a \[\]int64 as one value: write db\.In\(ids\) instead of ids$`
	},
	func(ctx context.Context) error {
		return only(tags().SelectRaw("id in (?) as known", ids).Get[int](ctx)) // want `^in \(\?\) doesn't get the items of ids, since db binds a \[\]int64 as one value: write db\.In\(ids\) instead of ids$`
	},
	func(ctx context.Context) error {
		return only(tags().OrderByRaw("id in (?) desc", ids).Get[Tag](ctx)) // want `^in \(\?\) doesn't get the items of ids, since db binds a \[\]int64 as one value: write db\.In\(ids\) instead of ids$`
	},
	func(ctx context.Context) error {
		return only(tags().GroupBy("id").HavingRaw("id in (?)", ids).Pluck[int](ctx, "id")) // want `^in \(\?\) doesn't get the items of ids, since db binds a \[\]int64 as one value: write db\.In\(ids\) instead of ids$`
	},
	func(ctx context.Context) error {
		return only(model.Query[Tag]().WhereRaw("id in (?)", ids).Get(ctx)) // want `^in \(\?\) doesn't get the items of ids, since db binds a \[\]int64 as one value: write db\.In\(ids\) instead of ids$`
	},
	func(ctx context.Context) error {
		return only(tags().Update(ctx, db.Values{"name": db.Raw("case when id in (?) then 'x' end", ids)})) // want `^in \(\?\) doesn't get the items of ids, since db binds a \[\]int64 as one value: write db\.In\(ids\) instead of ids$`
	},

	// Other slices, and other ways to write the list.
	func(ctx context.Context) error {
		return only(tags().WhereRaw("name NOT IN ( ? ) and id > ?", names, id).Exists(ctx)) // want `^in \(\?\) doesn't get the items of names, since db binds a \[\]string as one value: write db\.In\(names\) instead of names$`
	},
	func(ctx context.Context) error {
		return only(tags().WhereRaw("name <> '?' and id > ? and id in\n(?)", id, values).Exists(ctx)) // want `^in \(\?\) doesn't get the items of values, since db binds a \[\]interface \{\} as one value: write db\.In\(values\) instead of values$`
	},
	func(ctx context.Context) error {
		return only(tags().WhereRaw(`"name" in (?)`, roles{"a"}).Exists(ctx)) // want `^in \(\?\) doesn't get the items of roles\{…\}, since db binds a bound\.roles as one value: write db\.In\(roles\{…\}\) instead of roles\{…\}$`
	},
	func(ctx context.Context) error {
		return only(tags().WhereRaw("name in (?)", []status{"a"}).Exists(ctx)) // want `^in \(\?\) doesn't get the items of \[\]status\{…\}, since db binds a \[\]bound\.status as one value: write db\.In\(\[\]status\{…\}\) instead of \[\]status\{…\}$`
	},
	func(ctx context.Context) error {
		return only(tags().WhereRaw("name in (?)", texts).Exists(ctx)) // want `^in \(\?\) doesn't get the items of texts, since db binds a \[\]\[\]uint8 as one value: write db\.In\(texts\) instead of texts$`
	},
	func(ctx context.Context) error {
		return only(tags().WhereRaw("name in (?)", days).Exists(ctx)) // want `^in \(\?\) doesn't get the items of days, since db binds a \[\]time\.Time as one value: write db\.In\(days\) instead of days$`
	},
	func(ctx context.Context) error {
		return only(tags().WhereRaw("id in (?)", codes).Exists(ctx)) // want `^in \(\?\) doesn't get the items of codes, since db binds a \[\]bound\.code as one value: write db\.In\(codes\) instead of codes$`
	},
	func(ctx context.Context) error {
		return only(tags().WhereRaw("id in (?) or id in (?)", db.In(ids), ids).Exists(ctx)) // want `^in \(\?\) doesn't get the items of ids, since db binds a \[\]int64 as one value: write db\.In\(ids\) instead of ids$`
	},
	func(ctx context.Context) error {
		return only(tags().WhereRaw("name ?? 'a' and id in (?)", ids).Exists(ctx)) // want `^in \(\?\) doesn't get the items of ids, since db binds a \[\]int64 as one value: write db\.In\(ids\) instead of ids$`
	},
	func(ctx context.Context) error {
		return only(db.Select[Tag](ctx,
			byID,
			ids, // want `^in \(\?\) doesn't get the items of ids, since db binds a \[\]int64 as one value: write db\.In\(ids\) instead of ids$`
		))
	},

	func(ctx context.Context) error { return only(db.Select[Tag](ctx, byID, db.In(ids))) },
	func(ctx context.Context) error { return only(db.Select[Tag](ctx, byID, id)) },
	func(ctx context.Context) error { return only(db.Select[Tag](ctx, byID, values[:1]...)) },
	func(ctx context.Context) error { return only(tags().WhereIn("id", ids).Exists(ctx)) },
	// A value that is one to a driver: bytes, and a type that says what it binds.
	func(ctx context.Context) error { return only(tags().WhereRaw("name in (?)", []byte("a")).Exists(ctx)) },
	func(ctx context.Context) error { return only(tags().WhereRaw("name in (?)", bytes("a")).Exists(ctx)) },
	func(ctx context.Context) error { return only(tags().WhereRaw("name in (?)", []level{97}).Exists(ctx)) },
	func(ctx context.Context) error {
		return only(tags().WhereRaw("name in (?)", json.RawMessage(`"a"`)).Exists(ctx))
	},
	func(ctx context.Context) error { return only(tags().WhereRaw("name in (?)", csv{"a"}).Exists(ctx)) },
	// Not a call of the framework.
	func(ctx context.Context) error { return Select(ctx, byID, ids) },
}
