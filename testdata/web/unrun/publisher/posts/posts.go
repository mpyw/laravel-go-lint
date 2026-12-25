// Package posts publishes posts.
package posts

import (
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"example.com/app/web/unrun/publisher/requests"
)

// Store validates the form that package drafts only reads.
func Store(r *web.Request) error {
	_, err := r.Validate[requests.StorePost]()
	return err
}

// Cases follow the reports of the program on drafts.Cases, in their order.
var Cases = []func(r *web.Request) error{
	func(r *web.Request) error {
		_, err := r.Validate[Note]()
		return err
	},
	func(r *web.Request) error {
		var form Reply
		return r.ValidateInto(&form)
	},
}

// Note is a requests.StoreNote.
type Note struct {
	Text string `json:"text"`
}

// Rules asks for a text.
func (f *Note) Rules() validation.Rules {
	return validation.For(f, rule.Field(&f.Text, rule.Required))
}

// Reply is a drafts.Reply.
type Reply struct {
	Note
	Post int `json:"post"`
}
