// Package echo holds a handler that shows what the middleware did to its input.
package echo

import "go.laravel.com/web"

type input struct {
	Name *string `json:"name"`
}

// Echo answers with the input name.
func Echo(r *web.Request) *web.Response {
	in, err := r.Query[input]()
	if err != nil {
		return web.Fail(err)
	}

	if in.Name == nil {
		return web.Text("none")
	}

	return web.Text("[" + *in.Name + "]")
}
