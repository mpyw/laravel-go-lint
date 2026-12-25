// Package kernel holds the middleware of an application in a type of its own. Package
// counted uses it, and imports none of the framework's packages. Nobody runs either.
package kernel

import "go.laravel.com"

// Kernel holds the middleware.
type Kernel struct{ Middleware *laravel.Middleware }
