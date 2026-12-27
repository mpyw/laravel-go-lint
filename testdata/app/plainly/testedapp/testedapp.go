// Command testedapp is the program of package tested.
package main

import (
	"go.laravel.com"

	"example.com/app/app/plainly/tested"
)

func main() {
	laravel.Run(tested.Options())
}
