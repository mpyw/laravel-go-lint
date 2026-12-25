// Package unrun holds forms whose Rules method a call never runs. No other package can use
// their types. Package publisher is a program with forms that several packages use.
package unrun

import (
	"context"

	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"
)

// storePost has rules that no one of its values passes by default.
type storePost struct {
	Title string `json:"title"`
}

// Rules asks for a title.
func (f *storePost) Rules() validation.Rules {
	return validation.For(f, rule.Field(&f.Title, rule.Required))
}

// asking takes the request.
type asking struct {
	Title string `json:"title"`
}

// Rules asks for a title.
func (f *asking) Rules(*web.Request) (validation.Rules, error) {
	return validation.For(f, rule.Field(&f.Title, rule.Required)), nil
}

// generic is a form with a type parameter.
type generic[T any] struct {
	Tags []T `json:"tags"`
}

// Rules asks for tags.
func (f *generic[T]) Rules() validation.Rules {
	return validation.For(f, rule.Field(&f.Tags, rule.Required))
}

// Cases are the calls that never run a Rules method.
var Cases = []func(r *web.Request) error{
	func(r *web.Request) error {
		form, err := r.Bind[storePost]() // want `^Request\.Bind never runs the Rules method of unrun\.storePost, since it only reads the input: call Request\.Validate, which reads the input and runs the method$`
		_ = form.Title
		return err
	},
	func(r *web.Request) error {
		var form asking
		return r.BindInto(&form) // want `^Request\.BindInto never runs the Rules method of unrun\.asking, since it only reads the input: call Request\.ValidateInto, which reads the input and runs the method$`
	},
	func(r *web.Request) error {
		_, err := r.JSON[asking]() // want `^Request\.JSON never runs the Rules method of unrun\.asking, since it only reads the input: call Request\.Validate, which reads the input and runs the method$`
		return err
	},
	func(r *web.Request) error {
		var form generic[string]
		err := (*web.Request).JSONInto(r, &form) // want `^Request\.JSONInto never runs the Rules method of unrun\.generic\[string\], since it only reads the input: call Request\.ValidateInto, which reads the input and runs the method$`
		if len(form.Tags) > 0 {
			return nil
		}
		return err
	},
	// The form is thrown away.
	func(r *web.Request) error {
		r.Bind[storePost]() // want `^Request\.Bind never runs the Rules method of unrun\.storePost, since it only reads the input: call Request\.Validate, which reads the input and runs the method$`
		return nil
	},
	func(r *web.Request) error {
		var _, err = r.Bind[storePost]() // want `^Request\.Bind never runs the Rules method of unrun\.storePost, since it only reads the input: call Request\.Validate, which reads the input and runs the method$`
		return err
	},
	// A form that is read again is still not validated.
	func(r *web.Request) error {
		var form storePost
		err := r.BindInto(&form) // want `^Request\.BindInto never runs the Rules method of unrun\.storePost, since it only reads the input: call Request\.ValidateInto, which reads the input and runs the method$`
		(form).Title += "x"
		return err
	},
}

// kept is validated elsewhere in the package.
type kept struct{ Title string }

// Rules asks nothing.
func (*kept) Rules() validation.Rules { return validation.Rules{} }

// called is validated by hand.
type called struct{ Title string }

// Rules asks nothing.
func (*called) Rules() validation.Rules { return validation.Rules{} }

// given is given to other functions.
type given struct{ Title string }

// Rules asks nothing.
func (*given) Rules() validation.Rules { return validation.Rules{} }

// Check is a method that may validate the form.
func (*given) Check() {}

// embedder has a method on the field that it embeds.
type embedder struct{ given }

// wrong has a Rules method that validation never calls.
type wrong struct{ Title string }

// Rules gives nothing.
func (*wrong) Rules() []validation.Rule { return nil }

// counted gives a number.
type counted struct{ Title string }

// Rules gives a number.
func (*counted) Rules() int { return 0 }

// bare has no method.
type bare struct{ Title string }

// unfit has a Rules method, and holds a struct whose method validation can't call.
type unfit struct{ Held wrong }

// Rules asks nothing.
func (*unfit) Rules() validation.Rules { return validation.Rules{} }

// hiding embeds a type whose method validation can't call, and panics on.
type hiding struct {
	storePost
	Body string
}

// holding holds a form that does.
type holding struct{ Post hiding }

// Rules asks nothing.
func (*holding) Rules() validation.Rules { return validation.Rules{} }

// part is a part of a page.
type part struct{ Title string }

// Rules asks nothing.
func (*part) Rules() validation.Rules { return validation.Rules{} }

// page holds one.
type page struct {
	Part part
	Body string
}

// Rules asks nothing.
func (*page) Rules() validation.Rules { return validation.Rules{} }

// line is a line of an invoice.
type line struct{ Price int }

// Rules asks nothing.
func (*line) Rules() validation.Rules { return validation.Rules{} }

// invoice holds lines.
type invoice struct{ Lines map[string][]*line }

var saved given

type holder struct{ form given }

func publish(context.Context, *given) {}

// Silent are the right programs.
var Silent = []func(r *web.Request) error{
	// The form is read, and then validated.
	func(r *web.Request) error {
		var form kept
		if err := r.BindInto(&form); err != nil {
			return err
		}
		return r.ValidateInto(&form)
	},
	// A draft is saved without rules, and the post is validated when it is published.
	func(r *web.Request) error {
		draft, err := r.Bind[kept]()
		_ = draft.Title
		return err
	},
	func(r *web.Request) error {
		_, err := r.Validate[kept]()
		return err
	},
	// The package calls the method by hand.
	func(r *web.Request) error {
		_, err := r.Bind[called]()
		_ = (&called{}).Rules()
		return err
	},
	// The form goes to a function, which may validate it.
	func(r *web.Request) error {
		var form given
		err := r.BindInto(&form)
		publish(r, &form)
		return err
	},
	func(r *web.Request) error {
		form, err := r.Bind[given]()
		form.Check()
		return err
	},
	func(r *web.Request) error {
		form, err := r.Bind[given]()
		saved = form
		return err
	},
	func(r *web.Request) error {
		form, err := r.Bind[given]()
		other := form
		_ = other.Title
		return err
	},
	func(r *web.Request) error {
		form, err := r.Bind[given]()
		_ = []given{form}
		return err
	},
	func(r *web.Request) error {
		var form given
		err := r.BindInto(&form)
		use := func(*given) {}
		use(&form)
		return err
	},
	func(r *web.Request) error {
		var form given
		err := r.BindInto(&form)
		pointer := &form
		_ = pointer.Title
		return err
	},
	func(r *web.Request) error {
		var h holder
		var err error
		h.form, err = r.Bind[given]()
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
	func(r *web.Request) error { return fill(r, given{}) },
	func(r *web.Request) error { return into(r, &given{}) },
	// No method that validation calls, or a form that it panics on.
	func(r *web.Request) error { _, err := r.Bind[wrong](); return err },
	func(r *web.Request) error { _, err := r.Bind[counted](); return err },
	func(r *web.Request) error { _, err := r.Bind[bare](); return err },
	func(r *web.Request) error { _, err := r.Bind[unfit](); return err },
	func(r *web.Request) error { _, err := r.Bind[hiding](); return err },
	func(r *web.Request) error { _, err := r.Bind[holding](); return err },
	func(r *web.Request) error { _, err := r.JSON[map[string]any](); return err },
	// The form in it is validated by hand, and one that holds it is validated.
	func(r *web.Request) error {
		var form page
		if err := r.BindInto(&form); err != nil {
			return err
		}
		_, err := validation.Validate(r, &form.Part)
		return err
	},
	func(r *web.Request) error { _, err := r.Bind[line](); return err },
	func(r *web.Request) error { _, err := r.Validate[invoice](); return err },
	func(r *web.Request) error { _, err := readAny[given](r); return err },
}

// Named results are read by the caller.
func read(r *web.Request) (form given, err error) {
	err = r.BindInto(&form)
	return
}

func fill(r *web.Request, form given) error { return r.BindInto(&form) }

func into(r *web.Request, form *given) error { return r.BindInto(form) }

func readAny[T any](r *web.Request) (T, error) { return r.Bind[T]() }

func returned(r *web.Request) (given, error) { return r.Bind[given]() }

// leave gives the form to its caller.
func leave(r *web.Request) (given, error) {
	form, err := r.Bind[given]()
	return form, err
}

// Before reads a form before the handler validates it.
func Before(next web.Next) web.Next {
	return func(r *web.Request) *web.Response {
		_, _ = r.Bind[storePost]()
		return next(r)
	}
}
