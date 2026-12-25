// Package enrolled gives Users of another package to auth.
package enrolled

import (
	"go.laravel.com"
	"go.laravel.com/auth"

	"example.com/app/auth/lookup"
	"example.com/app/auth/lookup/accounts"
)

// Admins has the lookups of accounts.Users.
type Admins struct{ accounts.Users }

// Provider gives them to auth.
func Provider() laravel.UserProvider {
	return laravel.Users[lookup.Member](Admins{}) // want `^a session of a user who is gone gets a 404 on every page instead of being logged out, since accounts.Users.Find returns the query's not-found error: return auth.Found\(&member, err\) there$` `^a login that no user matches gets a 404 instead of an error on its form, since accounts.Users.FindForLogin returns the query's not-found error: return nil, nil where errors.Is\(err, sql.ErrNoRows\) there$`
}

// Default has lookups that give nil and nil.
func Default() laravel.UserProvider {
	return laravel.Users[lookup.Member](auth.ModelUsers[lookup.Member]{})
}

// Unknown gives a Users whose type isn't known here.
func Unknown(users auth.Users[lookup.Member]) laravel.UserProvider {
	return laravel.Users[lookup.Member](users)
}

// None gives no Users, which stops the boot.
func None() laravel.UserProvider { return laravel.Users[lookup.Member](nil) }
