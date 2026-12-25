// Package validated has the calls that the reports of package unasked name.
package validated

import (
	"go.laravel.com/web"

	"example.com/app/web/unasked"
)

// Cases follow the reports of unasked.Cases, in their order.
var Cases = []func(r *web.Request) error{
	func(r *web.Request) error { _, err := r.Validate[unasked.UpdatePost](); return err },
	func(r *web.Request) error {
		var form unasked.DeletePost
		return r.ValidateInto(&form)
	},
	func(r *web.Request) error { _, err := r.Validate[unasked.MovePost](); return err },
	func(r *web.Request) error {
		var form unasked.Tagged[string]
		return (*web.Request).ValidateInto(r, &form)
	},
	func(r *web.Request) error { _, err := r.Validate[unasked.UpdatePost](); return err },
	func(r *web.Request) error { _, err := r.Validate[unasked.UpdatePost](); return err },
}
