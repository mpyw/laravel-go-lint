// Command promoted gets its options from a package that it doesn't import. go vet doesn't show
// it what they are, so no driver may.
package main

import (
	"go.laravel.com"

	"example.com/app/auth/session/shared/hub"
)

func main() {
	laravel.Run(hub.App{}.Options())
}
