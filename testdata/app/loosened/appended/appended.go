// Package appended imports a package that takes a default middleware out.
package appended

import (
	"go.laravel.com"
	"go.laravel.com/config"
	"go.laravel.com/middleware"

	"example.com/app/app/loosened/removes"
)

var _ = removes.Change

// Options adds the only TrimStrings, and another ValidateCSRFToken.
var Options = laravel.Options{Middleware: func(m *laravel.Middleware, _ *config.Config) {
	m.Global.Append(middleware.TrimStrings{Except: []string{"bio"}})
	m.Web.Append(middleware.ValidateCSRFToken{Except: []string{"webhooks/*"}}) // want `the Except of this middleware\.ValidateCSRFToken`
}}
