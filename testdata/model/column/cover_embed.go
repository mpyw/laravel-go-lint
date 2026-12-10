package column

import (
	"go.laravel.com/model"

	. "example.com/app/model/models"
)

var (
	embAny      any = Address{}
	embOperator     = "!="
)

// Cases for a condition on an embedded struct's columns, which the
// framework compares with = and a value of the embed's type, checking the
// operator first: through the WhereEq family's own operators, and through
// the WhereRelation family on the related model's embed.
func init() {
	Columns = append(Columns,
		func() { model.Query[User]().WhereEq("address", a).OrWhereEq("address", &a).WhereNe("name", "x") },
		func() { model.Query[User]().WhereNe("address", a) },    // want `User's address spans several columns, so a condition on it compares with =, not !=: compare one of its columns, such as address_street`
		func() { model.Query[User]().WhereGt("address", a) },    // want `User's address spans several columns, so a condition on it compares with =, not >: compare one of its columns, such as address_street`
		func() { model.Query[User]().WhereGe("address", a) },    // want `User's address spans several columns, so a condition on it compares with =, not >=: compare one of its columns, such as address_street`
		func() { model.Query[User]().WhereLt("address", a) },    // want `User's address spans several columns, so a condition on it compares with =, not <: compare one of its columns, such as address_street`
		func() { model.Query[User]().WhereLe("address", a) },    // want `User's address spans several columns, so a condition on it compares with =, not <=: compare one of its columns, such as address_street`
		func() { model.Query[User]().OrWhereNe("address", a) },  // want `User's address spans several columns, so a condition on it compares with =, not !=: compare one of its columns, such as address_street`
		func() { model.Query[User]().OrWhereGt("address", a) },  // want `User's address spans several columns, so a condition on it compares with =, not >: compare one of its columns, such as address_street`
		func() { model.Query[User]().OrWhereGe("address", a) },  // want `User's address spans several columns, so a condition on it compares with =, not >=: compare one of its columns, such as address_street`
		func() { model.Query[User]().OrWhereLt("address", a) },  // want `User's address spans several columns, so a condition on it compares with =, not <: compare one of its columns, such as address_street`
		func() { model.Query[User]().OrWhereLe("address", a) },  // want `User's address spans several columns, so a condition on it compares with =, not <=: compare one of its columns, such as address_street`
		func() { model.Query[Order]().WhereNe("total", money) }, // want `Order's total spans several columns, so a condition on it compares with =, not !=: compare one of its columns, such as total_amount`
		// Bare's extra spans no columns, so the framework's message indexes
		// past their end and panics with a runtime error instead.
		func() { model.Query[Bare]().WhereNe("extra", Empty{}) },

		func() { model.Query[User]().Where("address", "=", embAny).OrWhere("address", "=", &a) },
		func() { model.Query[User]().Where("address", "=", 5) },     // want `User's address is a models.Address, which spans the columns address_\*, but it was given a int`
		func() { model.Query[User]().OrWhere("address", "=", "x") }, // want `User's address is a models.Address, which spans the columns address_\*, but it was given a string`
		func() { model.Query[User]().WhereEq("address", money) },    // want `User's address is a models.Address, which spans the columns address_\*, but it was given a models.Money`
		func() { model.Query[User]().OrWhereEq("address", nil) },    // want `User's address is a models.Address, which spans the columns address_\*, but it was given a <nil>`
		func() { model.Query[User]().Where("address", "", a) },      // want `User's address spans several columns, so a condition on it compares with =, not : compare one of its columns, such as address_street`
		func() { model.Query[User]().Where("address", "!=", 5) },    // want `User's address spans several columns, so a condition on it compares with =, not !=: compare one of its columns, such as address_street`
		func() { model.Query[User]().WhereNe("address", 5) },        // want `User's address spans several columns, so a condition on it compares with =, not !=: compare one of its columns, such as address_street`
		func() { model.Query[Bare]().WhereEq("extra", 5) },          // want `Bare's extra is a models.Empty, which spans the columns extra_\*, but it was given a int`
		func() { model.Query[Order]().Where("total", "=", &money).Where("total_count", "=", 5) },

		func() {
			model.Query[Post]().WhereRelationEq("user", "address", a).WhereRelation("user", "address", "=", &a)
		},
		func() { model.Query[Post]().WhereRelation("user", "address", "=", 5) },               // want `User's address is a models.Address, which spans the columns address_\*, but it was given a int`
		func() { model.Query[Post]().OrWhereRelation("user", "address", "=", money) },         // want `User's address is a models.Address, which spans the columns address_\*, but it was given a models.Money`
		func() { model.Query[Post]().WhereDoesntHaveRelation("user", "address", "=", "x") },   // want `User's address is a models.Address, which spans the columns address_\*, but it was given a string`
		func() { model.Query[Post]().OrWhereDoesntHaveRelation("user", "address", "=", nil) }, // want `User's address is a models.Address, which spans the columns address_\*, but it was given a <nil>`
		func() { model.Query[Post]().WhereRelationEq("user", "address", 5) },                  // want `User's address is a models.Address, which spans the columns address_\*, but it was given a int`
		func() { model.Query[Post]().OrWhereRelationEq("user", "address", 5) },                // want `User's address is a models.Address, which spans the columns address_\*, but it was given a int`
		func() { model.Query[Post]().WhereDoesntHaveRelationEq("user", "address", 5) },        // want `User's address is a models.Address, which spans the columns address_\*, but it was given a int`
		func() { model.Query[Post]().OrWhereDoesntHaveRelationEq("user", "address", 5) },      // want `User's address is a models.Address, which spans the columns address_\*, but it was given a int`
		func() { model.Query[Post]().WhereDoesntHaveRelation("user", "address", "<", 5) },     // want `User's address spans several columns, so a condition on it compares with =, not <: compare one of its columns, such as address_street`
	)
	// Increment and Decrement write column + by, a db.Expr, which isn't
	// an embed's type.
	Writes = append(Writes,
		func() { _, _ = model.Query[Order]().Increment(ctx, "total_count", 1) },
		func() { _, _ = model.Query[User]().Increment(ctx, "address", 1) }, // want `User's address is a models.Address, which spans the columns address_\*, but it was given a db.Expr`
		func() { _, _ = model.Query[User]().Decrement(ctx, "address", 1) }, // want `User's address is a models.Address, which spans the columns address_\*, but it was given a db.Expr`
		func() { _ = model.Increment(ctx, &u, "address", 1) },              // want `User's address is a models.Address, which spans the columns address_\*, but it was given a db.Expr`
		func() { _ = model.Decrement(ctx, &u, "address", 1) },              // want `User's address is a models.Address, which spans the columns address_\*, but it was given a db.Expr`
		func() { _, _ = model.Query[Bare]().Increment(ctx, "extra", 1) },   // want `Bare's extra is a models.Empty, which spans the columns extra_\*, but it was given a db.Expr`
	)
}

// EmbUnsure holds conditions on an embed that the framework panics on, but
// with an operator or a value whose words modelcolumn can't know: an
// operator that isn't a constant, and values whose types it doesn't know
// how reflect spells. The oracle doesn't run it.
func EmbUnsure() {
	model.Query[User]().Where("address", embOperator, 5)
	model.Query[User]().WhereEq("address", []int{1})
	model.Query[User]().WhereEq("address", Box[int]{})
	model.Query[Post]().WhereRelationEq("user", "address", chkPointer)
}
