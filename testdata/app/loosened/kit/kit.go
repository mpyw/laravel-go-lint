// Command kit is an application whose tests import a package that takes a default
// middleware out. The program doesn't.
package main

import (
	"go.laravel.com"
	"go.laravel.com/config"
	"go.laravel.com/middleware"
)

var options = laravel.Options{Middleware: func(m *laravel.Middleware, _ *config.Config) {
	m.Global.Append(middleware.TrimStrings{Except: []string{"bio"}}) // want `the Except of this middleware\.TrimStrings has no effect`
}}

func main() { _ = options.Env }
