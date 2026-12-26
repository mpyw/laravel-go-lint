// Command assembled has the options of a function that it keeps in a variable.
package main

import (
	"go.laravel.com"

	"example.com/app/auth/session/shared/kernel"
)

var options = kernel.Unprovided

func init() { options = kernel.Provided }

func main() {
	laravel.Run(options())
}
