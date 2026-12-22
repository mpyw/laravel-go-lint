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

	users = factory.New(func(*factory.Faker) User { return User{} })
	roles = factory.New(func(*factory.Faker) Role { return Role{} })
	noIDs = factory.New(func(*factory.Faker) NoID { return NoID{} })
)

// Use makes the cases run on c.
func Use(c context.Context) { ctx = c }

// Models are the cases that each run one factory method.
var Models = []func(){
	func() { users.For(Country{ID: 1}, "country").Has(1, roles, "roles") },
	func() { noIDs.For(u, "user") },                      // want `a model's key is its ID field, but models\.NoID has no ID column`
	func() { _, _ = noIDs.AttachTo("x", 1).Create(ctx) }, // want `a model's key is its ID field, but models\.NoID has no ID column`
}

// Refused passes For a value that isn't a model, which modelrelation
// reports and modelcolumn doesn't. The oracle doesn't run it.
func Refused() { users.For(1) }
