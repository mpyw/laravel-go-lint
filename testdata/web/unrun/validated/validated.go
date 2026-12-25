// Package validated has the forms of package unrun, and the calls that the reports name.
package validated

import (
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"
)

type storePost struct {
	Title string `json:"title"`
}

// Rules asks for a title.
func (f *storePost) Rules() validation.Rules {
	return validation.For(f, rule.Field(&f.Title, rule.Required))
}

type asking struct {
	Title string `json:"title"`
}

// Rules asks for a title.
func (f *asking) Rules(*web.Request) (validation.Rules, error) {
	return validation.For(f, rule.Field(&f.Title, rule.Required)), nil
}

type generic[T any] struct {
	Tags []T `json:"tags"`
}

// Rules asks for tags.
func (f *generic[T]) Rules() validation.Rules {
	return validation.For(f, rule.Field(&f.Tags, rule.Required))
}

type hiding struct {
	storePost
	Body string
}

// Refuse gives a form to Validate that embeds a type with rules that isn't exported.
func Refuse(r *web.Request) error {
	_, err := r.Validate[hiding]()
	return err
}

// Cases follow the reports of unrun.Cases, in their order.
var Cases = []func(r *web.Request) error{
	func(r *web.Request) error {
		_, err := r.Validate[storePost]()
		return err
	},
	func(r *web.Request) error {
		var form asking
		return r.ValidateInto(&form)
	},
	func(r *web.Request) error {
		_, err := r.Validate[asking]()
		return err
	},
	func(r *web.Request) error {
		var form generic[string]
		return (*web.Request).ValidateInto(r, &form)
	},
	func(r *web.Request) error {
		_, err := r.Validate[storePost]()
		return err
	},
	func(r *web.Request) error {
		var _, err = r.Validate[storePost]()
		return err
	},
	func(r *web.Request) error {
		var form storePost
		return r.ValidateInto(&form)
	},
}
