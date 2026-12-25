// Command linker uses the links of another package.
package main

import (
	"go.laravel.com/routing"

	"example.com/app/route/signed/signedlinks"
)

func main() { // want `the signed link that example\.com/app/route/signed/signedlinks/signedlinks\.go:31 builds is never checked, since nothing in the program verifies a signature: add middleware\.ValidateSignature\{\} to the route "unsubscribe", or call Request\.HasValidSignature in its handler` `the signed link that example\.com/app/route/signed/signedlinks/signedlinks\.go:34 builds is never checked, since nothing in the program verifies a signature: add middleware\.ValidateSignature\{\} to the route "orders\.show", or call Request\.HasValidSignature in its handler` `the signed link that example\.com/app/route/signed/signedlinks/signedlinks\.go:37 builds is never checked, since nothing in the program verifies a signature: add middleware\.ValidateSignature\{\} to the route "unsubscribe", or call Request\.HasValidSignature in its handler`
	route := routing.New()
	signedlinks.Routes(route)
	signedlinks.Members(route)
}
