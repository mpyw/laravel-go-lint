// Command built has the options of another package, which give a provider.
package main

import (
	"go.laravel.com"

	"example.com/app/auth/session/shared/kernel"
)

func main() {
	laravel.Run(kernel.Provided())
}
