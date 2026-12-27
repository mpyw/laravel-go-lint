// Command runnerapp has a second application, by package runner. The analyzer is silent.
package main

import (
	"go.laravel.com"

	"example.com/app/auth/lacking/runner"
	"example.com/app/auth/lacking/unguarded"
)

func main() {
	app, err := runner.New(laravel.Options{})
	_, _ = app, err
	laravel.Run(unguarded.Options())
}
