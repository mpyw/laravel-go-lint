// Package column holds column names with a suggestion. fix.go.golden is
// this file after modelcolumn's fixes.
package column

import (
	"go.laravel.com/model"

	. "example.com/app/model/models"
)

const typo = "nmae"

// Columns are the cases that each run one call.
var Columns = []func(){
	// The fix replaces the column.
	func() { model.Query[User]().Where("nmae", "=", "x") }, // want `User has no column "nmae": its columns are id, name, email, country_id, address_street, address_city(?<hint> \(did you mean "name"\?\))$`
	// The literal isn't the name that was checked, so the report has no
	// fix: a fix of "nmae" would drop the table and the JSON path.
	func() { model.Query[User]().Where("users.nmae", "=", "x") },    // want `User has no column "nmae": its columns are id, name, email, country_id, address_street, address_city(?<hint> \(did you mean "name"\?\))$`
	func() { model.Query[Post]().Where("optins->lang", "=", "en") }, // want `Post has no column "optins": its columns are id, user_id, title, votes, options(?<hint> \(did you mean "options"\?\))$`
	// A constant isn't a literal to replace, so the report has no fix.
	func() { model.Query[User]().Where(typo, "=", "x") }, // want `User has no column "nmae": its columns are id, name, email, country_id, address_street, address_city(?<hint> \(did you mean "name"\?\))$`
}
