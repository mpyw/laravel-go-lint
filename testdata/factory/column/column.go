// Package column holds the cases of the factory methods whose model the
// framework can't read, which modelcolumn checks.
package column

import (
	"context"

	"go.laravel.com/factory"

	. "example.com/app/model/models"
)

var (
	ctx = context.Background()
	u   = User{ID: 1}

	users     = factory.New(func(*factory.Faker) User { return User{} })
	roles     = factory.New(func(*factory.Faker) Role { return Role{} })
	userRoles = factory.New(func(*factory.Faker) UserRole { return UserRole{} })
	noIDs     = factory.New(func(*factory.Faker) NoID { return NoID{} })
)

// Use makes the cases run on c.
func Use(c context.Context) { ctx = c }

// Models are the cases that each run one factory method.
var Models = []func(){
	func() { users.For("country", u).Has("roles", 1, roles) },
	func() { userRoles.For("user", u) },                // want `Associated takes a model, but models\.UserRole holds a Role with its join row: pass the Role it embeds, such as &x\.Role`
	func() { userRoles.Has("posts", 1, roles) },        // want `Relate takes a model, but models\.UserRole holds a Role with its join row: pass the Role it embeds, such as &x\.Role`
	func() { userRoles.HasOne("posts", roles) },        // want `Relate takes a model, but models\.UserRole holds a Role with its join row: pass the Role it embeds, such as &x\.Role`
	func() { noIDs.For("user", u) },                    // want `a model's key is its ID field, but models\.NoID has no ID column`
	func() { _, _ = noIDs.Attach("x", 1).Create(ctx) }, // want `a model's key is its ID field, but models\.NoID has no ID column`
}
