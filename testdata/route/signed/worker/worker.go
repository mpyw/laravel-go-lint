// Command worker uses the links of another package.
package main

import (
	"go.laravel.com/routing"

	"example.com/app/route/signed/links"
)

func main() { // want `the signed link that example\.com/app/route/signed/links/links\.go:30 builds is never checked, since nothing in the program verifies a signature: add middleware\.ValidateSignature\{\} to the route "unsubscribe", or call Request\.HasValidSignature in its handler` `the signed link that example\.com/app/route/signed/links/links\.go:33 builds is never checked, since nothing in the program verifies a signature: add middleware\.ValidateSignature\{\} to the route "orders\.show", or call Request\.HasValidSignature in its handler` `the signed link that example\.com/app/route/signed/links/links\.go:36 builds is never checked, since nothing in the program verifies a signature: add middleware\.ValidateSignature\{\} to the route "unsubscribe", or call Request\.HasValidSignature in its handler`
	links.Routes(routing.New())
}
