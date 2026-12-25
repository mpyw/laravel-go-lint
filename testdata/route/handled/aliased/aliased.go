// Package aliased has a handler, and imports the framework only through another package.
package aliased

import "example.com/app/route/handled/plain"

// Show reads a parameter.
func Show(r plain.Request) plain.Response { return plain.Filled(r.PathValue("order")) }
