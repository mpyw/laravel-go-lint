package failnil

import "go.laravel.com/web"

type failure struct{}

func (*failure) Error() string { return "failed" }

// Unsure are calls whose argument the analyzer can't tell.
var Unsure = []func(*web.Request) *web.Response{
	func(r *web.Request) *web.Response {
		err := find(r)
		if err == nil || r.Method == "GET" {
			return web.Fail(err)
		}

		return web.Text("ok")
	},
	func(r *web.Request) *web.Response {
		err := find(r)
		if err == nil {
			r.Report(errGone)
		}

		return web.Fail(err)
	},
	func(r *web.Request) *web.Response {
		var err error
		later := func() { err = errGone }
		later()

		return web.Fail(err)
	},
	func(r *web.Request) *web.Response {
		var err *failure

		return web.Fail(err)
	},
	func(r *web.Request) *web.Response {
		defer web.Fail(nil)
		go web.Fail(nil)

		return web.Fail(errGone)
	},
	func(r *web.Request) *web.Response {
		err := find(r)
		if err == find(r) {
			return web.Fail(err)
		}

		return web.Fail(errGone)
	},
	func(r *web.Request) *web.Response {
		var fail func(error) *web.Response
		if r.Method == "GET" {
			fail = web.Fail
		} else {
			fail = func(error) *web.Response { return nil }
		}

		return fail(nil)
	},
}
