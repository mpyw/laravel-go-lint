// Package runner starts an application of its own.
package runner

import "go.laravel.com"

// New is the application.
func New(options laravel.Options) (*laravel.App, error) { return laravel.New(options) }
