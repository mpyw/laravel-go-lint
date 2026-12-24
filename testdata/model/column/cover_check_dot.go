package column

import (
	. "go.laravel.com/model"

	"example.com/app/model/models"
)

// A case for a call through a dot import, whose function is a bare name.
func init() {
	Columns = append(Columns,
		func() { Query[models.User]().Where("nmae", "=", 1) }, // want `User has no column "nmae": its columns are id, name, email, country_id, address_street, address_city(?<hint> \(did you mean "name"\?\))$`
	)
}
