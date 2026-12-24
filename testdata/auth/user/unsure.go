package user

import (
	"context"

	"go.laravel.com/auth"
	"go.laravel.com/web"
)

// Unsure holds reads that the analyzer is silent on. Each may be of a type that a
// guard of the program logs in, or the analyzer can't tell the type.
func Unsure(r *web.Request) {
	// auth.Session[*Member] and auth.Via[*Member] compile, so a guard may log in a
	// pointer. So may one log in an interface with the methods.
	r.User[*Member]()
	auth.User[*Pointed](r)
	auth.User[auth.Authenticatable](r)

	// The analyzer can't tell how the framework writes this type.
	auth.User[Box[struct{ ID int64 }]](r)

	// The ability is in an interface, as in a view.
	var ability interface {
		Allowed(ctx context.Context) (bool, error)
	} = manages(&Team{ID: 1})
	ability.Allowed(r)

	current[Team](r)
	User[Team](r)
}

// current reads the user as a type that depends on its caller.
func current[U any](r *web.Request) *U {
	if auth.User[Box[U]](r) != nil {
		return nil
	}

	return r.User[U]()
}

// User has the name of auth's function.
func User[U any](context.Context) *U { return nil }
