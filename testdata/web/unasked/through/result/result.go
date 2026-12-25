// Package result returns a form as what has the method, so the method may run.
package result

import (
	"go.laravel.com/web"

	"example.com/app/web/unasked/helper"
)

// Read reads one.
func Read(r *web.Request) (helper.Asker, error) { return r.Bind[helper.Post]() }
