// Command prepared has the options of a function of another package that changes them.
package main

import (
	"go.laravel.com"

	"example.com/app/auth/session/shared/kernel"
)

func main() {
	laravel.Run(kernel.Prepared())
}
