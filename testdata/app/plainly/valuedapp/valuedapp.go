// Command valuedapp is the program of package valued.
package main

import (
	"go.laravel.com"

	"example.com/app/app/plainly/valued"
)

func main() { // want `the application has services of type valued\.Services, not \*valued\.Services: pass valued\.Services to laravel\.ServicesOf, or register \*valued\.Services instead(?<hint> \(returned at example\.com/app/app/plainly/valued/valued\.go:27\))$`
	laravel.Run(valued.Options())
}
