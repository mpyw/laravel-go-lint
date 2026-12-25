package unasked

import (
	"go.laravel.com/web"

	"example.com/app/web/unasked/helper"
)

// Called is a form whose method the package runs itself.
type Called struct{ Title string }

// Authorize lets everyone in.
func (*Called) Authorize(*web.Request) error { return nil }

// Bare has no method.
type Bare struct{ Title string }

// Wrong has a method that the framework would panic on.
type Wrong struct{ Title string }

// Authorize takes nothing.
func (Wrong) Authorize() error { return nil }

// Counting has one that gives no error.
type Counting struct{ Title string }

// Authorize gives a number.
func (Counting) Authorize(*web.Request) int { return 0 }

// Held embeds a pointer that is nil in a new form, on which Validate panics.
type Held struct{ *Mine }

// Names is no struct, so no call validates it.
type Names []string

// Authorize lets everyone in.
func (Names) Authorize(*web.Request) error { return nil }

// Authorize is a function, and no method of a form.
func Authorize(*web.Request) error { return nil }

func destination(r *web.Request) *UpdatePost { return &UpdatePost{} }

// Silent are the calls without a report.
var Silent = []func(r *web.Request) error{
	func(r *web.Request) error {
		form, err := r.Bind[Called]()
		if err != nil {
			return err
		}
		return form.Authorize(r)
	},
	func(r *web.Request) error { _, err := r.Bind[Bare](); return err },
	func(r *web.Request) error { _, err := r.Bind[Wrong](); return err },
	func(r *web.Request) error { _, err := r.Bind[Counting](); return err },
	func(r *web.Request) error { _, err := r.Bind[Held](); return err },
	func(r *web.Request) error { _, err := r.JSON[Names](); return err },
	func(r *web.Request) error { return Authorize(r) },

	// The function validates the form too.
	func(r *web.Request) error {
		if _, err := r.Validate[UpdatePost](); err != nil {
			return err
		}
		_, err := r.Bind[UpdatePost]()
		return err
	},
	func(r *web.Request) error {
		var form UpdatePost
		if err := r.ValidateIntoBag("post", &form); err != nil {
			return err
		}
		return r.BindInto(&form)
	},

	// Another package may run the method.
	func(r *web.Request) error {
		form, err := r.Bind[UpdatePost]()
		if err != nil {
			return err
		}
		return helper.Ask(r, &form)
	},
	func(r *web.Request) error {
		form, err := r.Bind[UpdatePost]()
		if err != nil {
			return err
		}
		return helper.AskAny(form, r)
	},

	// The form isn't known.
	func(r *web.Request) error {
		var form any = &UpdatePost{}
		return r.BindInto(form)
	},
	func(r *web.Request) error { return (*web.Request).BindInto(both(r)) },
	func(r *web.Request) error {
		read := r.BindInto
		return read(destination(r))
	},
}

func both(r *web.Request) (*web.Request, any) { return r, destination(r) }

// Read is generic.
func Read[T any](r *web.Request) (T, error) { return r.Bind[T]() }

// Log is a middleware, after which the handler validates the form.
func Log(r *web.Request, next web.Next) *web.Response {
	if _, err := r.Bind[UpdatePost](); err != nil {
		return web.Fail(err)
	}

	return next(r)
}

// Local has a type whose text isn't known.
func Local[T any](r *web.Request) error {
	type form struct {
		Mine
		Title T
	}
	_, err := r.Bind[form]()

	return err
}
