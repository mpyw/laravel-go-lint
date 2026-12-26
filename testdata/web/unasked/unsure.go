package unasked

import (
	"go.laravel.com/validation"
	"go.laravel.com/web"
)

// Called is a form whose method the package runs itself.
type Called struct{ Title string }

// Authorize lets everyone in.
func (*Called) Authorize(*web.Request) error { return nil }

// Checked has another method that the package runs, which runs the first.
type Checked struct{ Title string }

// Authorize lets everyone in.
func (*Checked) Authorize(*web.Request) error { return nil }

// Check asks it.
func (f *Checked) Check(r *web.Request) error { return f.Authorize(r) }

// Again is validated, and then read again.
type Again struct{ Title string }

// Authorize lets everyone in.
func (Again) Authorize(*web.Request) error { return nil }

// Bagged is validated with a bag.
type Bagged struct{ Title string }

// Authorize lets everyone in.
func (Bagged) Authorize(*web.Request) error { return nil }

// Logged is read by a middleware alone.
type Logged struct{ Title string }

// Authorize lets everyone in.
func (Logged) Authorize(*web.Request) error { return nil }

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

// Ruler is anything with rules.
type Ruler interface{ Rules() validation.Rules }

// Ruled has the rules of what it embeds, which is nil in a new form. Validate panics on it.
type Ruled struct {
	Ruler
	Title string
}

// Authorize lets everyone in.
func (Ruled) Authorize(*web.Request) error { return nil }

// Folders are lists of themselves.
type Folders []Folders

// Move holds one. Validate walks its type until the stack overflows, which ends the
// process, so no test runs it.
type Move struct{ Folders Folders }

// Authorize lets everyone in.
func (Move) Authorize(*web.Request) error { return nil }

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
	func(r *web.Request) error { _, err := r.Bind[Ruled](); return err },
	func(r *web.Request) error { _, err := r.Bind[Move](); return err },
	func(r *web.Request) error { _, err := r.JSON[Names](); return err },
	func(r *web.Request) error { return Authorize(r) },

	func(r *web.Request) error {
		form, err := r.Bind[Checked]()
		if err != nil {
			return err
		}
		return form.Check(r)
	},

	// Another function validates the form.
	func(r *web.Request) error { _, err := r.Bind[Again](); return err },
	func(r *web.Request) error { _, err := r.Validate[Again](); return err },
	func(r *web.Request) error { return r.BindInto(&Bagged{}) },
	func(r *web.Request) error { return r.ValidateIntoBag("post", &Bagged{}) },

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
	if _, err := r.Bind[Logged](); err != nil {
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
