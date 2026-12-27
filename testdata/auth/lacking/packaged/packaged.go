// Package packaged turns personal access tokens on in the applications that list its package.
package packaged

import "go.laravel.com"

// Tokens is the package.
type Tokens struct{}

// Register changes the middleware.
func (Tokens) Register(app *laravel.Registrar) error {
	app.Middleware(func(m *laravel.Middleware) { m.Tokens = true })

	return nil
}
