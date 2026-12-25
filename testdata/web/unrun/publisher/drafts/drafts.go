// Package drafts reads forms without their rules.
package drafts

import (
	"go.laravel.com/web"

	"example.com/app/web/unrun/publisher/requests"
)

// Reply has the method of the form that it embeds.
type Reply struct {
	requests.StoreNote
	Post int `json:"post"`
}

// Cases are the calls that never run the rules, which the program publisher reports.
var Cases = []func(r *web.Request) error{
	func(r *web.Request) error {
		_, err := r.Bind[requests.StoreNote]()
		return err
	},
	func(r *web.Request) error {
		var form Reply
		return r.JSONInto(&form)
	},
}

// Store saves a post that isn't ready.
func Store(r *web.Request) error {
	_, err := r.Bind[requests.StorePost]()
	return err
}
