// Package welcome holds the first page.
package welcome

import "go.laravel.com/web"

// Show answers the page.
func Show(*web.Request) *web.Response { return web.Text("Welcome") }
