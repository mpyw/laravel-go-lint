// Package removes is a package of an application that takes a default middleware out.
package removes

import (
	"go.laravel.com"
	"go.laravel.com/middleware"
)

// Change takes the default one out before the application's function adds its own.
func Change(m *laravel.Middleware) {
	m.Global.Remove(middleware.TrimStrings{})
}
