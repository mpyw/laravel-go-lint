// Package unasked holds forms whose Authorize method a call never runs.
package unasked

import (
	"go.laravel.com/auth"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"example.com/app/web/unasked/helper"
)

// Asked counts the runs of an Authorize method.
var Asked int

func refuse() error {
	Asked++

	return auth.Deny("The post isn't yours.")
}

// UpdatePost refuses everyone.
type UpdatePost struct {
	Title string `json:"title"`
}

// Authorize refuses everyone.
func (UpdatePost) Authorize(*web.Request) error { return refuse() }

// Rules asks for a title.
func (f *UpdatePost) Rules() validation.Rules {
	return validation.For(f, rule.Field(&f.Title, rule.Required))
}

// DeletePost refuses with a pointer receiver.
type DeletePost struct {
	Reason string `json:"reason"`
}

// Authorize refuses everyone.
func (*DeletePost) Authorize(*web.Request) error { return refuse() }

// Mine is embedded.
type Mine struct{}

// Authorize refuses everyone.
func (Mine) Authorize(*web.Request) error { return refuse() }

// MovePost embeds a check.
type MovePost struct {
	Mine
	To string `json:"to"`
}

// Tagged is a generic form.
type Tagged[T any] struct {
	Tags []T `json:"tags"`
}

// Authorize refuses everyone.
func (Tagged[T]) Authorize(*web.Request) error { return refuse() }

// Cases are the calls that read a form. Package validated has the calls that the reports name.
var Cases = []func(r *web.Request) error{
	func(r *web.Request) error {
		_, err := r.Bind[UpdatePost]() // want `^the Authorize method of unasked\.UpdatePost refuses nobody here, since Request\.Bind never runs it: call Request\.Validate$`
		return err
	},
	func(r *web.Request) error {
		var form DeletePost
		return r.BindInto(&form) // want `^the Authorize method of unasked\.DeletePost refuses nobody here, since Request\.BindInto never runs it: call Request\.ValidateInto$`
	},
	func(r *web.Request) error {
		_, err := r.JSON[MovePost]() // want `^the Authorize method of unasked\.MovePost refuses nobody here, since Request\.JSON never runs it: call Request\.Validate$`
		return err
	},
	func(r *web.Request) error {
		var form Tagged[string]
		return (*web.Request).JSONInto(r, &form) // want `^the Authorize method of unasked\.Tagged\[string\] refuses nobody here, since Request\.JSONInto never runs it: call Request\.ValidateInto$`
	},

	// This one takes a method that validates another form as a value.
	func(r *web.Request) error {
		read := (r.Validate[Bare])
		_, _ = read()
		_ = (r.ValidateInto)(&Bare{})
		_, err := r.Bind[UpdatePost]() // want `^the Authorize method of unasked\.UpdatePost refuses nobody here, since Request\.Bind never runs it: call Request\.Validate$`
		return err
	},

	// This one validates another form, calls a method of this one that takes no request, and
	// gives it to functions that ask nothing of it.
	func(r *web.Request) error {
		log := helper.Log
		form, err := r.Bind[UpdatePost]() // want `^the Authorize method of unasked\.UpdatePost refuses nobody here, since Request\.Bind never runs it: call Request\.Validate$`
		log(form, nil)
		helper.Log(form.Rules(), nil)
		_, _ = r.Query[Bare]()
		return err
	},
}
