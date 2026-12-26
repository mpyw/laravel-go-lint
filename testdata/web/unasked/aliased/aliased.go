// Package aliased has forms whose Authorize method the package runs, or may run, itself. The
// types of the framework have other names here, also behind a pointer. No call has a report.
package aliased

import (
	"go.laravel.com/auth"
	"go.laravel.com/web"
)

type (
	Request = web.Request
	Next    = web.Next
)

// Post is a form that the package authorizes itself.
type Post struct{ Title string }

// Authorize lets nobody in.
func (*Post) Authorize(*Request) error { return auth.Deny("no") }

// Store runs the method.
func Store(r *web.Request) error {
	form, err := r.Bind[Post]()
	if err != nil {
		return err
	}

	return form.Authorize(r)
}

// Note is a form that another method authorizes.
type Note struct{ Title string }

// Authorize lets nobody in.
func (*Note) Authorize(*web.Request) error { return auth.Deny("no") }

// Check runs it.
func (n *Note) Check(r *Request) error { return n.Authorize(r) }

// Write runs that method.
func Write(r *web.Request) error {
	form, err := r.Bind[Note]()
	if err != nil {
		return err
	}

	return form.Check(r)
}

// Draft is a form that a middleware reads.
type Draft struct{ Title string }

// Authorize lets nobody in.
func (*Draft) Authorize(*web.Request) error { return auth.Deny("no") }

// Log is a middleware, after which the handler may validate the form.
func Log(r *web.Request, next Next) *web.Response {
	if _, err := r.Bind[Draft](); err != nil {
		return web.Fail(err)
	}

	return next(r)
}

// Before gives one.
func Before(next Next) web.Next {
	return func(r *web.Request) *web.Response {
		if _, err := r.Bind[Draft](); err != nil {
			return web.Fail(err)
		}

		return next(r)
	}
}
