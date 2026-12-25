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

// A Case reads one form twice: Skipped never asks its Authorize method, and Asking does.
type Case struct {
	Skipped, Asking func(r *web.Request) error
}

// Cases are the calls that read a form.
var Cases = []Case{
	{
		func(r *web.Request) error {
			_, err := r.Bind[UpdatePost]() // want `^Request\.Bind never runs the Authorize method of unasked\.UpdatePost, since it only reads the input: call Request\.Validate, which runs the method first, and then the form's rules$`
			return err
		},
		func(r *web.Request) error {
			_, err := r.Validate[UpdatePost]()
			return err
		},
	},
	{
		func(r *web.Request) error {
			var form DeletePost
			return r.BindInto(&form) // want `^Request\.BindInto never runs the Authorize method of unasked\.DeletePost, since it only reads the input: call Request\.ValidateInto, which runs the method first, and then the form's rules$`
		},
		func(r *web.Request) error {
			var form DeletePost
			return r.ValidateInto(&form)
		},
	},
	{
		func(r *web.Request) error {
			_, err := r.JSON[MovePost]() // want `^Request\.JSON never runs the Authorize method of unasked\.MovePost, since it only reads the input: call Request\.Validate, which runs the method first, and then the form's rules$`
			return err
		},
		func(r *web.Request) error {
			_, err := r.Validate[MovePost]()
			return err
		},
	},
	{
		func(r *web.Request) error {
			var form Tagged[string]
			return (*web.Request).JSONInto(r, &form) // want `^Request\.JSONInto never runs the Authorize method of unasked\.Tagged\[string\], since it only reads the input: call Request\.ValidateInto, which runs the method first, and then the form's rules$`
		},
		func(r *web.Request) error {
			var form Tagged[string]
			return (*web.Request).ValidateInto(r, &form)
		},
	},

	// This function gives the form to one that asks no method of it.
	{
		func(r *web.Request) error {
			log := helper.Log
			form, err := r.Bind[UpdatePost]() // want `^Request\.Bind never runs the Authorize method of unasked\.UpdatePost, since it only reads the input: call Request\.Validate, which runs the method first, and then the form's rules$`
			log(form, nil)
			_, _ = r.Query[Bare]()
			helper.Log(&form, nil)
			return err
		},
		func(r *web.Request) error {
			form, err := r.Validate[UpdatePost]()
			helper.Log(form, nil)
			return err
		},
	},
}
