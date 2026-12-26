// Command linkname has the options of a function without a body, which the linker finds by
// its name.
package main

import (
	_ "unsafe" // for go:linkname

	"go.laravel.com"

	"example.com/app/auth/session/shared/kernel"
)

//go:linkname options example.com/app/auth/session/shared/kernel.Unprovided
func options() laravel.Options

func main() {
	laravel.Run(options())
	_ = kernel.All
}
