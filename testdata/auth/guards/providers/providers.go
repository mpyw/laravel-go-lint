// Package providers holds the cases of the providers of Options.Users. The oracle gives each
// case to laravel.New.
package providers

import (
	"context"

	"go.laravel.com"
	"go.laravel.com/auth"

	"example.com/app/auth/guards/people"
)

type accounts struct{ auth.ModelUsers[people.User] }

func (accounts) Find(context.Context, string) (*people.User, error) { return nil, nil }

var modelUsers auth.Users[people.User] = auth.ModelUsers[people.User]{}

// Cases are the options that laravel.New refuses.
var Cases = []func() laravel.Options{
	func() laravel.Options {
		return laravel.Options{Users: []laravel.UserProvider{
			laravel.Users[people.User](auth.ModelUsers[people.User]{}),
			laravel.Users[people.Admin](auth.ModelUsers[people.Admin]{}),
			laravel.Users[people.User](accounts{}), // want `Options\.Users has two for people\.User, auth\.ModelUsers\[example\.com/app/auth/guards/people\.User\] and providers\.accounts: keep one`
		}}
	},
	func() laravel.Options {
		var options laravel.Options
		options.Users = []laravel.UserProvider{
			0: laravel.Users(&accounts{}),
			1: laravel.Users(&accounts{}), // want `Options\.Users has two for people\.User, \*providers\.accounts and \*providers\.accounts: keep one`
		}

		return options
	},
}

// Clean are the lists that have one provider of each type, or whose types aren't known.
var Clean = []func() laravel.Options{
	func() laravel.Options {
		return laravel.Options{Users: []laravel.UserProvider{
			laravel.Users[people.User](accounts{}),
			laravel.Users[people.Admin](auth.ModelUsers[people.Admin]{}),
		}}
	},
	func() laravel.Options {
		// Which of the two the program keeps isn't known from the list.
		list := []laravel.UserProvider{laravel.Users[people.User](accounts{}), laravel.Users[people.User](accounts{})}

		return laravel.Options{Users: list[:1]}
	},
}

// Others are no providers that the list writes out.
func Others(first laravel.UserProvider) laravel.Options {
	second := func() laravel.UserProvider { return laravel.Users[people.User](accounts{}) }

	return laravel.Options{Users: []laravel.UserProvider{first, {}, second(), another()}}
}

func another() laravel.UserProvider { return laravel.UserProvider{} }

// Unsure has two providers of one type, whose second one's type isn't known.
var Unsure = []func() laravel.Options{
	func() laravel.Options {
		return laravel.Options{Users: []laravel.UserProvider{
			laravel.Users[people.User](accounts{}),
			laravel.Users(modelUsers),
		}}
	},
}
