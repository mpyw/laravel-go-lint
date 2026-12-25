// Package served gives an application its packages, and no actions.
package served

import (
	"go.laravel.com"

	"example.com/app/event/clicked/billing"
)

// Options has routes, so that clicks may arrive.
func Options(routes laravel.Routes) laravel.Options {
	return laravel.Options{ // want `^a click on the button or menu of example\.com/app/event/clicked/billing/billing\.go:29 does nothing, since no list of the application has actions\.Refund: add actions\.Refund{} to laravel\.Options\.SlackActions$`
		Packages: []laravel.Package{billing.Package{}},
		Routes:   routes,
	}
}
