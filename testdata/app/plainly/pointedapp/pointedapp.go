// Command pointedapp is the program of package pointed.
package main

import (
	"go.laravel.com"

	"example.com/app/app/plainly/pointed"
)

func main() { // want `the application has services of type \*pointed\.Services, not pointed\.Services: pass \*pointed\.Services to laravel\.ServicesOf, or register pointed\.Services instead(?<hint> \(returned at example\.com/app/app/plainly/pointed/pointed\.go:24\))$`
	laravel.Run(pointed.Options())
}
