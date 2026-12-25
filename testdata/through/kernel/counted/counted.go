// Package counted uses a field of the framework's that package kernel holds.
package counted

import "example.com/app/through/kernel"

// Web counts the middleware of the web routes.
func Web(k *kernel.Kernel) int { return len(k.Middleware.Web) }
