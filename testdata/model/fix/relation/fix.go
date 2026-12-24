// Package relation holds relationship names with a suggestion. fix.go.golden
// is this file after modelrelation's fixes.
package relation

import (
	"go.laravel.com/model"

	. "example.com/app/model/models"
)

const typo = "postz"

// Names are the cases that each run one call.
var Names = []func(){
	// The fix replaces the name.
	func() { model.Query[User]().With("postz") }, // want `User has no relationship "postz": its relationships are country, posts, roles, image, comments(?<hint> \(did you mean "posts"\?\))$`
	// The fix replaces only the missing segment.
	func() { model.Query[User]().With("posts.coments") }, // want `Post has no relationship "coments": its relationships are user, comments(?<hint> \(did you mean "comments"\?\))$`
	// A constant isn't a literal to replace, so the report has no fix.
	func() { model.Query[User]().With(typo) }, // want `User has no relationship "postz": its relationships are country, posts, roles, image, comments(?<hint> \(did you mean "posts"\?\))$`
}
