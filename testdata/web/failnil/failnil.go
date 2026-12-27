// Package failnil holds handlers that answer with web.Fail.
package failnil

import (
	"errors"

	"go.laravel.com/web"
)

var errGone = errors.New("gone")

func find(r *web.Request) error {
	if r.URL.Path == "/gone" {
		return errGone
	}

	return nil
}

// Handlers are cases, each of which gets to its call of web.Fail for a
// request of /.
var Handlers = []func(*web.Request) *web.Response{
	func(r *web.Request) *web.Response {
		return web.Fail(nil) // want `Fail needs an error, but it was given nil`
	},
	func(r *web.Request) *web.Response {
		var err error

		return web.Fail(err) // want `Fail needs an error, but it was given nil(?<hint> \(err is nil here\))$`
	},
	func(r *web.Request) *web.Response {
		if err := find(r); err != nil {
			return web.Fail(err)
		}
		err := find(r)
		if err != nil {
			return web.Fail(err)
		}
		if r.Method == "GET" {
			return web.Fail(err) // want `Fail needs an error, but it was given nil(?<hint> \(err is nil here\))$`
		}

		return web.Text("ok")
	},
	func(r *web.Request) *web.Response {
		err := find(r)
		if err == nil {
			return web.Fail(err) // want `Fail needs an error, but it was given nil(?<hint> \(err is nil here\))$`
		}

		return web.Text("ok")
	},
	func(r *web.Request) *web.Response {
		err := find(r)
		if nil != err {
			return web.Text("failed")
		} else if r.Method == "GET" && r.URL.Path == "/" {
			return web.Fail(err) // want `Fail needs an error, but it was given nil(?<hint> \(err is nil here\))$`
		}

		return web.Text("ok")
	},
	func(r *web.Request) *web.Response {
		switch err := find(r); {
		case err == nil:
			return web.Fail(err) // want `Fail needs an error, but it was given nil(?<hint> \(err is nil here\))$`
		default:
			return web.Fail(err)
		}
	},
	func(r *web.Request) *web.Response {
		err := find(r)
		if err == nil {
			err = errGone
		}

		return web.Fail(err)
	},
	func(r *web.Request) *web.Response {
		if err := find(r); err == nil {
			return web.Fail(errGone)
		}

		return web.Text("ok")
	},
	// The error of the first if is one of its own, so the second reads the one that was nil
	// before it, and no request gets into it.
	func(r *web.Request) *web.Response {
		err := find(r)
		if err != nil {
			return web.Fail(err)
		}
		if err := find(r); errors.Is(err, errGone) {
			return web.Text("gone")
		}
		if err != nil {
			return web.Fail(err)
		}

		return web.Text("ok")
	},
	func(*web.Request) *web.Response {
		var err error
		if err != nil {
			return web.Fail(err)
		}

		return web.Text("ok")
	},
}
