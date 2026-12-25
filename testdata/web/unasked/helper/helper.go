// Package helper takes forms.
package helper

import "go.laravel.com/web"

// Asker is a form that says who may send it.
type Asker interface {
	Authorize(r *web.Request) error
}

// Ask authorizes each form.
func Ask(r *web.Request, forms ...Asker) error {
	for _, form := range forms {
		if err := form.Authorize(r); err != nil {
			return err
		}
	}

	return nil
}

// AskAny does so for one.
func AskAny[T Asker](form T, r *web.Request) error { return form.Authorize(r) }

// Gate authorizes a form.
type Gate interface {
	Ask(r *web.Request, form Asker) error
}

// Asking does too.
type Asking func(r *web.Request, form Asker) error

// Maker gives one.
func Maker() Asking { return func(r *web.Request, form Asker) error { return form.Authorize(r) } }

// Holder holds a form.
type Holder struct{ Form Asker }

// Log authorizes nothing.
func Log(any, error) {}

// Post is a form that packages of their own read.
type Post struct{ Title string }

// Authorize lets everyone in.
func (Post) Authorize(*web.Request) error { return nil }
