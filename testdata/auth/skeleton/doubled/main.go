// Command doubled is an application as laravel new lays one out, which sets two things up
// twice. Its other packages are those of right.
package main

import (
	"go.laravel.com"

	"example.com/app/auth/skeleton/doubled/bootstrap"
)

func main() {
	laravel.Run(bootstrap.Options())
}
