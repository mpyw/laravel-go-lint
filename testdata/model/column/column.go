package column

import (
	"context"
	"unsafe"

	"go.laravel.com/db"
	"go.laravel.com/model"

	. "example.com/app/model/models"
)

// Use makes the cases run on ctx.
func Use(c context.Context) { ctx = c }

// Columns are the cases that each run one call.
var (
	ctx    = context.Background()
	u      = User{ID: 1}
	a      Address
	ur     UserRole
	column = "name"
	money  Money
)

var Columns = []func(){
	func() {
		model.Query[User]().Where("name", "=", "x").OrWhere("address", "=", a).WhereNull("address_city")
	},
	func() { model.Query[User]().Where("nmae", "=", "x") },         // want `User has no column "nmae": its columns are id, name, email, country_id, address_street, address_city(?<hint> \(did you mean "name"\?\))$`
	func() { model.Query[User]().Where("address", "!=", a) },       // want `User's address spans several columns, so a condition on it compares with =, not !=: compare one of its columns, such as address_street`
	func() { model.Query[User]().WhereNull("address") },            // want `User has no column "address": its columns are id, name, email, country_id, address_street, address_city`
	func() { model.Query[User]().Where("users.whatever", "=", 1) }, // want `User has no column "whatever": its columns are id, name, email, country_id, address_street, address_city`
	func() { model.Query[User]().Where("posts.whatever", "=", 1).Where(" name ", "=", 1) },
	func() { model.Query[User]().Where(column, "=", 1).Where("users.name", "=", 1).OrderBy("users.id") },
	func() { model.Query[Country]().Where("lands.name", "=", 1).Where("countries.name", "=", 1) },
	func() { model.Query[Country]().Where("countries.nam", "=", 1) }, // want `Country has no column "nam": its columns are id, name(?<hint> \(did you mean "name"\?\))$`
	func() { model.Query[Land]().Where("lands.name", "=", 1).Where("countries.nam", "=", 1) },
	func() { model.Query[Land]().Where("lands.nam", "=", 1) }, // want `Land has no column "nam": its columns are id, name(?<hint> \(did you mean "name"\?\))$`
	func() { model.Query[Post]().Where("options->lang", "=", "en") },
	func() { model.Query[Post]().Where("opts->lang", "=", "en") }, // want `Post has no column "opts": its columns are id, user_id, title, votes, options`
	func() { model.Query[User]().Join("posts", "id", "=", "posts.user_id") },
	func() { model.Query[User]().LeftJoin("posts", "idd", "=", "posts.user_id") }, // want `User has no column "idd": its columns are id, name, email, country_id, address_street, address_city(?<hint> \(did you mean "id"\?\))$`
	func() { model.Query[User]().WhereColumn("name", "=", "emial") },              // want `User has no column "emial": its columns are id, name, email, country_id, address_street, address_city(?<hint> \(did you mean "email"\?\))$`
	func() { model.Query[User]().OrderBy("name").Latest("created_at") },           // want `User has no column "created_at": its columns are id, name, email, country_id, address_street, address_city`
	func() { model.Query[User]().GroupBy("name", "countr_id") },                   // want `User has no column "countr_id": its columns are id, name, email, country_id, address_street, address_city(?<hint> \(did you mean "country_id"\?\))$`
	func() { _, _ = model.Query[User]().Pluck[string](ctx, "emial") },             // want `User has no column "emial": its columns are id, name, email, country_id, address_street, address_city(?<hint> \(did you mean "email"\?\))$`
	func() { _, _ = model.Query[User]().Sum[int](ctx, "id") },
	func() { model.Query[User]().WhereRelationEq("posts", "title", "x") },
	func() { model.Query[User]().WhereRelationEq("posts", "titel", "x") }, // want `Post has no column "titel": its columns are id, user_id, title, votes, options(?<hint> \(did you mean "title"\?\))$`
	func() { model.Query[User]().WhereRelationEq("posts.comments", "body", "x") },
	func() { model.Query[User]().WithSum("posts", "votes") },
	// OrderBySum and the like need no field for the sum. An empty column is *, which the
	// method that runs the query refuses.
	func() {
		ran(model.Query[User]().OrderBySum("posts", "votes").OrderByAvg("posts", "votes").ToSQL(ctx))
	},
	func() { ran(model.Query[User]().OrderBySum("posts", "").ToSQL(ctx)) },               // want `sum\(\*\) isn't an aggregate: only count takes \*(?<hint> \(name one of Post's columns instead of ""\))$`
	func() { ran(model.Query[User]().OrderByMinDesc("posts", "").Reorder().ToSQL(ctx)) }, // want `min\(\*\) isn't an aggregate: only count takes \*(?<hint> \(name one of Post's columns instead of ""\))$`
	func() { model.Query[User]().OrderBySum("posts", "vots") },                           // want `Post has no column "vots": its columns are id, user_id, title, votes, options(?<hint> \(did you mean "votes"\?\))$`
	func() { model.Query[User]().OrderByAvgDesc("posts", "posts.vots") },                 // want `Post has no column "vots": its columns are id, user_id, title, votes, options(?<hint> \(did you mean "votes"\?\))$`
	func() { model.Query[User]().OrderByMinDesc("posts", "address") },                    // want `Post has no column "address": its columns are id, user_id, title, votes, options$`
	func() { model.Query[User]().OrderByMax("posts", "titel") },                          // want `Post has no column "titel": its columns are id, user_id, title, votes, options(?<hint> \(did you mean "title"\?\))$`
	// Latest and Oldest order by created_at when they are given no column.
	func() { model.Query[User]().Latest() },                   // want `User has no column "created_at": its columns are id, name, email, country_id, address_street, address_city(?<hint> \(Latest\(\) orders by created_at: name another column, such as "id"\))$`
	func() { model.Query[User]().Oldest("id", "name") },       // want `model\.Oldest accepts at most one column, got 2; chain calls to break ties`
	func() { model.Query[User]().WhereContains("nmae", "x") }, // want `User has no column "nmae": its columns are id, name, email, country_id, address_street, address_city(?<hint> \(did you mean "name"\?\))$`
	// The If methods check the column only when the condition holds.
	func() { model.Query[User]().WhereContainsIf(false, "nmae", "x").WhereEqIf(false, "nmae", 1) },
	func() { _, _ = model.FromRoute[User](nil, "user", "id") },         // want `model\.FromRoute accepts at most one route parameter; pass the name that identifies the model`
	func() { _, _ = model.Query[User]().FromRoute(nil, "user", "id") }, // want `model\.FromRoute accepts at most one route parameter; pass the name that identifies the model`
}

// ran panics with what a query fails with, as the names of these cases do.
func ran(_ string, _ []any, err error) {
	if err != nil {
		panic(err.Error())
	}
}

func paired(q *db.Query) *db.Query { return q.WhereColumn("posts.user_id", "=", "users.id") }

// Writes are the cases that each run one call.
var Writes = []func(){
	func() { _, _ = model.Query[User]().Update(ctx, db.Values{"name": "x", "address": a, "nmae": 1}) }, // want `User has no column "nmae": its columns are id, name, email, country_id, address_street, address_city(?<hint> \(did you mean "name"\?\))$`
	func() {
		_, _ = model.Query[User]().UpdateFrom(ctx, "posts", paired, db.Values{"name": db.Raw("posts.title"), "address": a})
	},
	func() {
		_, _ = model.Query[User]().UpdateFrom(ctx, "posts", paired, db.Values{"nmae": db.Raw("posts.title")}) // want `User has no column "nmae": its columns are id, name, email, country_id, address_street, address_city(?<hint> \(did you mean "name"\?\))$`
	},
	func() { _, _ = model.Query[User]().Increment(ctx, "id", 1) },
	func() { _, _ = model.Query[User]().Decrement(ctx, "idd", 1) },            // want `User has no column "idd": its columns are id, name, email, country_id, address_street, address_city(?<hint> \(did you mean "id"\?\))$`
	func() { _ = model.Update(ctx, &u, db.Values{"email->x": 1, "emal": 2}) }, // want `User has no column "emal": its columns are id, name, email, country_id, address_street, address_city(?<hint> \(did you mean "email"\?\))$`
	func() { _ = model.Increment(ctx, &u, "votes", 1) },                       // want `User has no column "votes": its columns are id, name, email, country_id, address_street, address_city`
	func() {
		_, _, _ = model.FirstOrCreate[User](ctx, db.Values{"email": "x", "address": a}, db.Values{"nam": "y"}) // want `User has no column "nam": its columns are id, name, email, country_id, address_street, address_city(?<hint> \(did you mean "name"\?\))$`
	},
	func() { _, _, _ = model.UpdateOrCreate[User](ctx, db.Values{"emai": "x"}, nil) },        // want `User has no column "emai": its columns are id, name, email, country_id, address_street, address_city(?<hint> \(did you mean "email"\?\))$`
	func() { _, _ = model.Upsert(ctx, []User{u}, []string{"email", "emal"}, "name", "nme") }, // want `User has no column "emal": its columns are id, name, email, country_id, address_street, address_city(?<hint> \(did you mean "email"\?\))$` `User has no column "nme": its columns are id, name, email, country_id, address_street, address_city(?<hint> \(did you mean "name"\?\))$`
	func() { _, _ = model.Upsert(ctx, []User{u}, []string{" email"}) },                       // want `User has no column " email": its columns are id, name, email, country_id, address_street, address_city(?<hint> \(did you mean "email"\?\))$`
}

// Rules are the cases that each run one call.
var Rules = []func(){
	func() { _ = model.Unique[User]("email").Where("name", 1) },
	func() { _ = model.Unique[User]("emali") },                 // want `User has no column "emali": its columns are id, name, email, country_id, address_street, address_city(?<hint> \(did you mean "email"\?\))$`
	func() { _ = model.Exists[User]("email").Where("nme", 1) }, // want `User has no column "nme": its columns are id, name, email, country_id, address_street, address_city(?<hint> \(did you mean "name"\?\))$`
	func() { _ = model.Exists[User]("email").Where("address", a) },
	func() { _ = model.Unique[UserRole]("name") }, // want `Unique\[models.UserRole\] requires a model type, not a join-row wrapper(?<hint> \(use models\.Role, which has no join row\))$`
}

// Models are the cases that each run one call.
var Models = []func(){
	func() { model.Query[Box[int]]().Where("boxes.nme", "=", 1) },
	func() { model.Related[BoxRole](&Shelf{ID: 1}, "boxes").Where("boxes.nme", "=", 1) },
	func() { model.Related[BoxRole](&Shelf{ID: 1}, "boxes").Where("box_ints.nme", "=", 1) }, // want `Box\[int\] has no column "nme": its columns are id, name, value(?<hint> \(did you mean "name"\?\))$`
	func() { model.Query[Shadow]().Where("name", "=", "x") },
	func() { model.Query[Widget]().Where("gizmos.nme", "=", "x") },
	func() { model.Query[Widget]().Where("widgets.nme", "=", "x") }, // want `Widget has no column "nme": its columns are id, name(?<hint> \(did you mean "name"\?\))$`
	func() { model.Query[Order]().Where("total", "!=", money) },     // want `Order's total spans several columns, so a condition on it compares with =, not !=: compare one of its columns, such as total_amount`
	func() { (*model.Builder[User]).Join(model.Query[User](), "posts", "id", "=", "posts.user_id") },
	func() { (*model.Builder[User]).Where(model.Query[User](), "nmae", "=", 1) }, // want `User has no column "nmae": its columns are id, name, email, country_id, address_street, address_city(?<hint> \(did you mean "name"\?\))$`
	func() { model.Query[*User]() },                                              // want `a model is a struct value with an ID field, not a pointer: use models.User instead of \*models.User`
	func() { model.Query[Diamond]() },                                            // want `a model's key is its ID field, but models.Diamond has no ID column`
	func() { model.Query[NoID]() },                                               // want `a model's key is its ID field, but models.NoID has no ID column`
	func() { model.Query[int]() },                                                // want `a model is a struct with an ID field, but int is a int`
	func() { _ = model.Create(ctx, &ur) },                                        // want `Create takes a model, but models.UserRole holds a Role with its join row: pass the Role it embeds, such as &x.Role`
	func() { model.Query[UserRole]().Where("name", "=", "x") },                   // want `models.UserRole holds a Role with its join row, so it's read through the relationship that joins them, with model.Related\[models.UserRole\] or With`
	func() { model.Query[byte]() },                                               // want `a model is a struct with an ID field, but uint8 is a uint8`
	func() { model.Query[unsafe.Pointer]() },                                     // want `a model is a struct with an ID field, but unsafe.Pointer is a unsafe.Pointer`
	// The framework overflows its stack reading Node, which would end
	// the oracle, so the case only builds the call.
	func() { _ = func() { model.Query[Node]().Where("nope", "=", 1) } },
	// Bare's extra spans no columns, so the framework's message indexes
	// past their end and panics with a runtime error instead.
	func() { model.Query[Bare]().Where("extra", ">", 1) },
	func() { model.Query[Bare]().Where("nope", "=", 1) },     // want `Bare has no column "nope": its columns are id`
	func() { model.Query[Hooked]().Where("name", "=", "x") }, // want `models.Hooked's Creating method is func\(\*models.Hooked\), but a hook is func\(context.Context\) error, so it would never run(?<hint> \(declare it as Creating\(ctx context\.Context\) error\))$`
	func() { model.Query[Deleter]() },                        // want `models.Deleter's Deleting method is func\(\*models.Deleter, context.Context, \[\]uint8\) \(int, error\), but a hook is func\(context.Context\) error, so it would never run(?<hint> \(declare it as Deleting\(ctx context\.Context\) error\))$`
	func() { model.Query[GoodHooks]().Where("name", "=", "x") },
	func() { model.Query[Misrouted]().Where("name", "=", "x") }, // want `Misrouted's RouteKeyName names "slug", which isn't one of its columns`
	func() { model.Query[Routed]().Where("slug", "=", "x") },
}

// Cases for the order of the call checks: a join row before any name, an
// embedded struct's value before the columns, and the number of a rule's
// columns before the column.
func init() {
	Writes = append(Writes,
		func() { _ = model.Relate(&ur, &u, "nope") },                        // want `Relate takes a model, but models.UserRole holds a Role with its join row: pass the Role it embeds, such as &x.Role`
		func() { _ = model.Increment(ctx, &ur, "nope", 1) },                 // want `Update takes a model, but models.UserRole holds a Role with its join row: pass the Role it embeds, such as &x.Role`
		func() { _ = model.Decrement(ctx, &ur, "nope", 1) },                 // want `Update takes a model, but models.UserRole holds a Role with its join row: pass the Role it embeds, such as &x.Role`
		func() { _ = model.CreateRelated(ctx, &ur, &u, "nope") },            // want `CreateRelated takes a model, but models.UserRole holds a Role with its join row: pass the Role it embeds, such as &x.Role`
		func() { _ = model.CreateManyRelated(ctx, &ur, []User{u}, "nope") }, // want `CreateManyRelated takes a model, but models.UserRole holds a Role with its join row: pass the Role it embeds, such as &x.Role`
		func() { _, _ = model.Find[UserRole](ctx, 1) },                      // want `models.UserRole holds a Role with its join row, so it's read through the relationship that joins them, with model.Related\[models.UserRole\] or With`
		func() { _, _ = model.FindMany[UserRole](ctx, []int{1}) },           // want `models.UserRole holds a Role with its join row, so it's read through the relationship that joins them, with model.Related\[models.UserRole\] or With`
		func() { _, _ = model.FromRoute[UserRole](nil, "role") },            // want `models.UserRole holds a Role with its join row, so it's read through the relationship that joins them, with model.Related\[models.UserRole\] or With`
		func() { _, _ = model.FromRouteBy[UserRole](nil, "role", "nope") },  // want `models.UserRole holds a Role with its join row, so it's read through the relationship that joins them, with model.Related\[models.UserRole\] or With`
		func() {
			_, _, _ = model.FirstOrCreate[UserRole](ctx, db.Values{"nope": 1}, nil) // want `models.UserRole holds a Role with its join row, so it's read through the relationship that joins them, with model.Related\[models.UserRole\] or With`
		},
		func() {
			_, _, _ = model.UpdateOrCreate[UserRole](ctx, db.Values{"nope": 1}, nil) // want `models.UserRole holds a Role with its join row, so it's read through the relationship that joins them, with model.Related\[models.UserRole\] or With`
		},
		func() { _, _ = model.Find[User](ctx, 1) },
		func() { _ = model.Update(ctx, &u, db.Values{"address": 5, "nmae": 1}) },  // want `User's address is a models.Address, which spans the columns address_\*, but it was given a int`
		func() { _ = model.Update(ctx, &u, db.Values{"address": nil}) },           // want `User's address is a models.Address, which spans the columns address_\*, but it was given a <nil>`
		func() { _ = model.Update(ctx, &u, db.Values{"address": &a, "nmae": 1}) }, // want `User has no column "nmae": its columns are id, name, email, country_id, address_street, address_city(?<hint> \(did you mean "name"\?\))$`
		func() { _ = model.Update(ctx, &u, db.Values{"address": any(a), "name": "x"}) },
		func() {
			_, _, _ = model.FirstOrCreate[User](ctx, db.Values{"address": "x"}, db.Values{"nam": 1}) // want `User's address is a models.Address, which spans the columns address_\*, but it was given a string`
		},
		func() {
			_, _, _ = model.FirstOrCreate[User](ctx, db.Values{"address": "x", "emial": 1}, nil) // want `User's address is a models.Address, which spans the columns address_\*, but it was given a string`
		},
	)
	Rules = append(Rules,
		func() { _ = model.Unique[User]("email", "nope") }, // want `Unique\[User\] accepts at most one column name, got 2`
		func() { _ = model.Exists[User]("emali", "id") },   // want `Exists\[User\] accepts at most one column name, got 2`
		func() { _ = model.Exists[User]("id") },
	)
	Columns = append(Columns,
		func() { model.Query[User]().WhereEq("nmae", 1) }, // want `User has no column "nmae": its columns are id, name, email, country_id, address_street, address_city(?<hint> \(did you mean "name"\?\))$`
		func() { model.Query[User]().WhereEq("address", a).OrWhereGt("id", 1).WhereLe("users.email", "x") },
		func() { model.Query[User]().OrWhereNe("emial", 1) },                     // want `User has no column "emial": its columns are id, name, email, country_id, address_street, address_city(?<hint> \(did you mean "email"\?\))$`
		func() { _, _ = model.Query[User]().FromRouteBy(nil, "user", "emial") },  // want `User has no column "emial": its columns are id, name, email, country_id, address_street, address_city(?<hint> \(did you mean "email"\?\))$`
		func() { model.Query[User]().WhereRelation("posts", "titel", "=", "x") }, // want `Post has no column "titel": its columns are id, user_id, title, votes, options(?<hint> \(did you mean "title"\?\))$`
		func() { model.Query[User]().OrWhereDoesntHaveRelation("posts", "title", "like", "x") },
	)
}
