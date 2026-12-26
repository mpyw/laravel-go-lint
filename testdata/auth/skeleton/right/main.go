// Command right is an application as laravel new lays one out, whose guards, providers, and
// routes are right. No analyzer reports it.
package main

import (
	"go.laravel.com"

	"example.com/app/auth/skeleton/right/bootstrap"
)

func main() {
	laravel.Run(bootstrap.Options())
}
