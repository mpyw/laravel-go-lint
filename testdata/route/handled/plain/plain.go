// Package plain gives the types of the framework names of its own.
package plain

import (
	"net/http"

	"go.laravel.com/web"
)

// Request and Response are what a handler takes and returns.
type (
	Request  = *web.Request
	Response = *web.Response
)

// Filled answers with a 404 when a value that was read is empty.
func Filled(value string) Response {
	if value == "" {
		return web.Abort(http.StatusNotFound)
	}

	return web.Text("filled")
}
