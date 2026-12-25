// Package unrun holds forms whose Rules method a call never runs.
package unrun

import (
	"context"

	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"
)

// StorePost has rules that no one of its values passes by default.
type StorePost struct {
	Title string `json:"title"`
}

// Rules asks for a title.
func (f *StorePost) Rules() validation.Rules {
	return validation.For(f, rule.Field(&f.Title, rule.Required))
}

// Asking takes the request.
type Asking struct {
	Title string `json:"title"`
}

// Rules asks for a title.
func (f *Asking) Rules(*web.Request) (validation.Rules, error) {
	return validation.For(f, rule.Field(&f.Title, rule.Required)), nil
}

// Embedding has the method of the form that it embeds.
type Embedding struct {
	StorePost
}

// Generic is a form with a type parameter.
type Generic[T any] struct {
	Tags []T `json:"tags"`
}

// Rules asks for tags.
func (f *Generic[T]) Rules() validation.Rules {
	return validation.For(f, rule.Field(&f.Tags, rule.Required))
}

// Cases are the calls that never run a Rules method.
var Cases = []func(r *web.Request) error{
	func(r *web.Request) error {
		form, err := r.Bind[StorePost]() // want `^Request\.Bind never runs the Rules method of unrun\.StorePost, since it only reads the input: call Request\.Validate, which reads the input and runs the method$`
		_ = form.Title
		return err
	},
	func(r *web.Request) error {
		var form Asking
		return r.BindInto(&form) // want `^Request\.BindInto never runs the Rules method of unrun\.Asking, since it only reads the input: call Request\.ValidateInto, which reads the input and runs the method$`
	},
	func(r *web.Request) error {
		_, err := r.JSON[Embedding]() // want `^Request\.JSON never runs the Rules method of unrun\.Embedding, since it only reads the input: call Request\.Validate, which reads the input and runs the method$`
		return err
	},
	func(r *web.Request) error {
		var form Generic[string]
		err := (*web.Request).JSONInto(r, &form) // want `^Request\.JSONInto never runs the Rules method of unrun\.Generic\[string\], since it only reads the input: call Request\.ValidateInto, which reads the input and runs the method$`
		if len(form.Tags) > 0 {
			return nil
		}
		return err
	},
	// The form is thrown away.
	func(r *web.Request) error {
		r.Bind[StorePost]() // want `^Request\.Bind never runs the Rules method of unrun\.StorePost, since it only reads the input: call Request\.Validate, which reads the input and runs the method$`
		return nil
	},
	func(r *web.Request) error {
		var _, err = r.Bind[StorePost]() // want `^Request\.Bind never runs the Rules method of unrun\.StorePost, since it only reads the input: call Request\.Validate, which reads the input and runs the method$`
		return err
	},
	// A form that is read again is still not validated.
	func(r *web.Request) error {
		var form StorePost
		err := r.BindInto(&form) // want `^Request\.BindInto never runs the Rules method of unrun\.StorePost, since it only reads the input: call Request\.ValidateInto, which reads the input and runs the method$`
		(form).Title += "x"
		return err
	},
}

// Kept is validated elsewhere in the package.
type Kept struct{ Title string }

// Rules asks nothing.
func (*Kept) Rules() validation.Rules { return validation.Rules{} }

// Called is validated by hand.
type Called struct{ Title string }

// Rules asks nothing.
func (*Called) Rules() validation.Rules { return validation.Rules{} }

// Given is given to other functions.
type Given struct{ Title string }

// Rules asks nothing.
func (*Given) Rules() validation.Rules { return validation.Rules{} }

// Check is a method that may validate the form.
func (*Given) Check() {}

// Embedder has a method on the field that it embeds.
type Embedder struct{ Given }

// Wrong has a Rules method that validation never calls.
type Wrong struct{ Title string }

// Rules gives nothing.
func (*Wrong) Rules() []validation.Rule { return nil }

// Counted gives a number.
type Counted struct{ Title string }

// Rules gives a number.
func (*Counted) Rules() int { return 0 }

// Bare has no method.
type Bare struct{ Title string }

// Unfit has a Rules method, and holds a struct whose method validation can't call.
type Unfit struct{ Held Wrong }

// Rules asks nothing.
func (*Unfit) Rules() validation.Rules { return validation.Rules{} }

var saved Given

type holder struct{ form Given }

func publish(context.Context, *Given) {}

// Silent are the right programs.
var Silent = []func(r *web.Request) error{
	// The form is read, and then validated.
	func(r *web.Request) error {
		var form Kept
		if err := r.BindInto(&form); err != nil {
			return err
		}
		return r.ValidateInto(&form)
	},
	// A draft is saved without rules, and the post is validated when it is published.
	func(r *web.Request) error {
		draft, err := r.Bind[Kept]()
		_ = draft.Title
		return err
	},
	func(r *web.Request) error {
		_, err := r.Validate[Kept]()
		return err
	},
	// The package calls the method by hand.
	func(r *web.Request) error {
		_, err := r.Bind[Called]()
		_ = (&Called{}).Rules()
		return err
	},
	// The form goes to a function, which may validate it.
	func(r *web.Request) error {
		var form Given
		err := r.BindInto(&form)
		publish(r, &form)
		return err
	},
	func(r *web.Request) error {
		form, err := r.Bind[Given]()
		form.Check()
		return err
	},
	func(r *web.Request) error {
		form, err := r.Bind[Given]()
		saved = form
		return err
	},
	func(r *web.Request) error {
		form, err := r.Bind[Given]()
		other := form
		_ = other.Title
		return err
	},
	func(r *web.Request) error {
		form, err := r.Bind[Given]()
		_ = []Given{form}
		return err
	},
	func(r *web.Request) error {
		var form Given
		err := r.BindInto(&form)
		use := func(*Given) {}
		use(&form)
		return err
	},
	func(r *web.Request) error {
		var form Given
		err := r.BindInto(&form)
		pointer := &form
		_ = pointer.Title
		return err
	},
	func(r *web.Request) error {
		var h holder
		var err error
		h.form, err = r.Bind[Given]()
		return err
	},
	func(r *web.Request) error {
		var _, err = returned(r)
		return err
	},
	func(r *web.Request) error { return r.BindInto(&saved) },
	func(r *web.Request) error {
		var h holder
		return r.BindInto(&h.form)
	},
	func(r *web.Request) error {
		_, err := read(r)
		return err
	},
	func(r *web.Request) error { return fill(r, Given{}) },
	func(r *web.Request) error { return into(r, &Given{}) },
	// No method that validation calls, or a form that it panics on.
	func(r *web.Request) error { _, err := r.Bind[Wrong](); return err },
	func(r *web.Request) error { _, err := r.Bind[Counted](); return err },
	func(r *web.Request) error { _, err := r.Bind[Bare](); return err },
	func(r *web.Request) error { _, err := r.Bind[Unfit](); return err },
	func(r *web.Request) error { _, err := r.JSON[map[string]any](); return err },
	func(r *web.Request) error { _, err := generic[Given](r); return err },
}

// Named results are read by the caller.
func read(r *web.Request) (form Given, err error) {
	err = r.BindInto(&form)
	return
}

func fill(r *web.Request, form Given) error { return r.BindInto(&form) }

func into(r *web.Request, form *Given) error { return r.BindInto(form) }

func generic[T any](r *web.Request) (T, error) { return r.Bind[T]() }

func returned(r *web.Request) (Given, error) { return r.Bind[Given]() }

// Returned gives the form to its caller.
func Returned(r *web.Request) (Given, error) {
	form, err := r.Bind[Given]()
	return form, err
}

// Before reads a form before the handler validates it.
func Before(next web.Next) web.Next {
	return func(r *web.Request) *web.Response {
		_, _ = r.Bind[StorePost]()
		return next(r)
	}
}
