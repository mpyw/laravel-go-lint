// Package validated has the calls that the reports of package unrun name, at the same places.
package validated

import (
	"go.laravel.com/web"

	"example.com/app/web/unrun"
)

// Cases follow the reports of unrun.Cases, in their order.
var Cases = []func(r *web.Request) error{
	func(r *web.Request) error {
		_, err := r.Validate[unrun.StorePost]()
		return err
	},
	func(r *web.Request) error {
		var form unrun.Asking
		return r.ValidateInto(&form)
	},
	func(r *web.Request) error {
		_, err := r.Validate[unrun.Embedding]()
		return err
	},
	func(r *web.Request) error {
		var form unrun.Generic[string]
		return (*web.Request).ValidateInto(r, &form)
	},
	func(r *web.Request) error {
		_, err := r.Validate[unrun.StorePost]()
		return err
	},
	func(r *web.Request) error {
		var _, err = r.Validate[unrun.StorePost]()
		return err
	},
	func(r *web.Request) error {
		var form unrun.StorePost
		return r.ValidateInto(&form)
	},
}
