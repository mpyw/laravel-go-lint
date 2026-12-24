package column

import (
	"go.laravel.com/model"

	. "example.com/app/model/models"
)

// Cases for methods with type parameters, which are none to reflect, and implement no
// interface. The framework reads the model as it would without them.
func init() {
	Models = append(Models,
		func() { model.Query[GenericCreating]().Where("name", "=", "x") },
		func() { model.Query[GenericCreating]().Where("nme", "=", "x") }, // want `GenericCreating has no column "nme": its columns are id, name(?<hint> \(did you mean "name"\?\))$`
		func() { model.Query[GenericDeleting]().Where("name", "=", "x") },
		func() { model.Query[GenericDeleting]().Where("nme", "=", "x") }, // want `GenericDeleting has no column "nme": its columns are id, name(?<hint> \(did you mean "name"\?\))$`
		func() { model.Query[GenericNames]().Where("others.nme", "=", "x") },
		func() { model.Query[GenericNames]().Where("generic_names.nme", "=", "x") }, // want `GenericNames has no column "nme": its columns are id, name(?<hint> \(did you mean "name"\?\))$`
	)
}
