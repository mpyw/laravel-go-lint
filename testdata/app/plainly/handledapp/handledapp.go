// Command handledapp is the program of package handled.
package main

import (
	"go.laravel.com"

	"example.com/app/app/plainly/handled"
)

func main() { // want `the application has no services of type \*handled\.Services: build them in laravel\.Options\.Services, or install the package that registers them in laravel\.Options\.Packages(?<hint> \(pass handled\.Handle to laravel\.ServicesOf, the type that the application keeps\) \(returned at example\.com/app/app/plainly/handled/handled\.go:31\))$`
	laravel.Run(handled.Options())
}
