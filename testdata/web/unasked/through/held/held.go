// Package held puts a form into a struct, so the method may run.
package held

import (
	"go.laravel.com/web"

	"example.com/app/web/unasked/helper"
)

// Read reads one.
func Read(r *web.Request) error {
	form, err := r.Bind[helper.Post]()
	if err != nil {
		return err
	}
	return keep(helper.Holder{form})
}

func keep(any) error { return nil }
