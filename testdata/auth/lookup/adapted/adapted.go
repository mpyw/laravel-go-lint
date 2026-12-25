// Package adapted wraps the Users of another package, so that auth gets nil and nil. The
// pages of the application may rely on the 404 that the wrapped lookup gives.
package adapted

import (
	"context"

	"go.laravel.com"
	"go.laravel.com/auth"

	"example.com/app/auth/lookup"
	"example.com/app/auth/lookup/accounts"
)

// Users passes the error of accounts.Staff to auth.Found.
type Users struct{ *accounts.Staff }

func (u Users) Find(ctx context.Context, id string) (*lookup.Member, error) {
	return auth.Found(u.Staff.Find(ctx, id))
}

// Provider gives the wrapper to auth.
func Provider() laravel.UserProvider {
	return laravel.Users[lookup.Member](Users{new(accounts.Staff)})
}

// Show finds the member of a page, which is a 404 without one.
func Show(ctx context.Context, id string) (*lookup.Member, error) {
	return accounts.Paged{}.Find(ctx, id)
}

// Paged gives auth the lookup that Show calls.
func Paged() laravel.UserProvider { return laravel.Users[lookup.Member](accounts.Paged{}) }
