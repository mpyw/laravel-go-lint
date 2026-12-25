package lookup

import (
	"context"

	"go.laravel.com/auth"
)

// A test looks at what a lookup gives, by its type and by an interface. It hands the error
// to nobody, so the lookup has its report under go vet too, which reads the tests with the
// package. Nobody runs it.
func looked(ctx context.Context, users auth.Users[Member]) error {
	if _, err := (Users{}).Find(ctx, "1"); err != nil {
		return err
	}
	_, err := users.FindForLogin(ctx, "ann@example.com")

	return err
}
