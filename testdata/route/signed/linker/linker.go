// Command linker uses the links of another package.
package main

import (
	"go.laravel.com/routing"

	"example.com/app/route/signed/signedlinks"
)

func main() { // want `anyone can change the signed link that example\.com/app/route/signed/signedlinks/signedlinks\.go:31 builds, since nothing in the program verifies its signature: add middleware\.ValidateSignature\{\} to the route "unsubscribe"` `anyone can change the signed link that example\.com/app/route/signed/signedlinks/signedlinks\.go:34 builds, since nothing in the program verifies its signature: add middleware\.ValidateSignature\{\} to the route "orders\.show"` `anyone can change the signed link that example\.com/app/route/signed/signedlinks/signedlinks\.go:37 builds, since nothing in the program verifies its signature: add middleware\.ValidateSignature\{\} to the route "unsubscribe"`
	route := routing.New()
	signedlinks.Routes(route)
	signedlinks.Members(route)
}
