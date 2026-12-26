// Package base has options that a program gets through a type of another package.
package base

import (
	"go.laravel.com"

	"example.com/app/auth/session/shared/kernel"
)

// App has the options of an application without a provider.
type App struct{}

// Options are its options.
func (App) Options() laravel.Options {
	return laravel.Options{Middleware: kernel.Middleware, Routes: laravel.Routes{Web: kernel.Routes}}
}
