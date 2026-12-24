package column

import (
	"go.laravel.com/db"
	"go.laravel.com/model"

	. "example.com/app/model/models"
)

var callsSearch = db.FullText{Columns: []string{"nope"}, Terms: "x"}

// Cases for the calls that check what they're given beyond a string: the
// columns of a full-text search, and the target of a unique rule's Ignore.
func init() {
	Columns = append(Columns,
		func() {
			model.Query[User]().WhereFullText(db.FullText{Columns: []string{"name", "users.email", "posts.title"}, Terms: "x"})
		},
		func() { model.Query[User]().WhereFullText(db.FullText{Terms: "x", Columns: []string{"name", "emali"}}) }, // want `User has no column "emali": its columns are id, name, email, country_id, address_street, address_city(?<hint> \(did you mean "email"\?\))$`
		func() { model.Query[User]().OrderByRelevance(db.FullText{[]string{"users.nmae"}, "x", 0, ""}) },          // want `User has no column "nmae": its columns are id, name, email, country_id, address_street, address_city(?<hint> \(did you mean "name"\?\))$`
		func() {
			model.Query[User]().WhereFullText(db.FullText{Columns: chkColumns}).WhereFullText(db.FullText{Terms: "x"})
		},
	)
	Rules = append(Rules,
		func() {
			_ = model.Unique[User]().Ignore(u).Ignore(&u).Ignore((*User)(nil)).Ignore(int64(1)).Ignore("x").Ignore(nil)
		},
		func() { _ = model.Unique[User]().Ignore(a) },             // want `Unique\[User\]\.Ignore takes a User, \*User, or an ID, not string`
		func() { _ = model.Unique[User]("email").Ignore(&money) }, // want `Unique\[User\]\.Ignore takes a User, \*User, or an ID, not string`
		func() { _ = model.Unique[UserRole]().Ignore(&a) },        // want `Unique\[models\.UserRole\] requires a model type, not a join-row wrapper(?<hint> \(use models\.Role, which has no join row\))$`
	)
}

// CallsUnsure holds an Ignore whose target the framework panics on, but
// only once it sees the value inside the interface. The oracle doesn't run
// it.
//
// It also holds a search whose columns are a variable, which the framework
// panics on and the analyzer can't read.
func CallsUnsure() {
	var target any = a
	_ = model.Unique[User]().Ignore(target)
	model.Query[User]().OrderByRelevance(callsSearch)
}
