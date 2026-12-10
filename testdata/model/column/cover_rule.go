package column

import (
	"go.laravel.com/model"

	. "example.com/app/model/models"
)

// Cases for a rule's Where with a nil value, whose column the framework
// checks as one of the model's (model/rule.go:242-247), so an embedded
// struct's name fails there. A nil pointer in a variable fails too, but
// the analyzer reports only a constant nil.
func init() {
	Rules = append(Rules,
		func() { _ = model.Unique[User]("email").Where("address", a).Where("name", nil) },
		func() { _ = model.Unique[User]("email").Where("address", nil) }, // want `User has no column "address": its columns are id, name, email, country_id, address_street, address_city`
		func() { _ = model.Exists[User]("email").Where("address", nil) }, // want `User has no column "address": its columns are id, name, email, country_id, address_street, address_city`
	)
}
