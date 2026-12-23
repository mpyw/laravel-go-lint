// Package pointers has an All that isn't a list the framework takes, since its
// type is another.
package pointers

import "go.laravel.com/db"

var All = []*db.Migration{{Name: ""}, nil}
