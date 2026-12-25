// Package helper takes forms.
package helper

import "go.laravel.com/web"

// Asker is a form that says who may send it.
type Asker interface {
	Authorize(r *web.Request) error
}

// Ask authorizes a form.
func Ask(r *web.Request, form Asker) error { return form.Authorize(r) }

// AskAny does too.
func AskAny[T Asker](form T, r *web.Request) error { return form.Authorize(r) }

// Log authorizes nothing.
func Log(any, error) {}

// Draft is a form of this package.
type Draft struct{ Title string }

// Authorize lets everyone in.
func (Draft) Authorize(*web.Request) error { return nil }

// Read reads one. Ask may run its method, for the package calls that of any form.
func Read(r *web.Request) (Asker, error) { return r.Bind[Draft]() }
