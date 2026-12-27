// Command rightapp is the program of package right.
package main

import (
	"go.laravel.com"

	"example.com/app/app/plainly/right"
)

func main() {
	laravel.Run(right.Options())
}
