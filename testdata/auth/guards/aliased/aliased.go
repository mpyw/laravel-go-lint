// Command aliased names the type argument of its user type in two ways.
package main

import (
	"context"

	"go.laravel.com"
	"go.laravel.com/auth"
	"go.laravel.com/config"
	"go.laravel.com/routing"
	"go.laravel.com/web"
)

type region struct{}

type area = region

// A tenant is a user of a region.
type tenant[R any, ID int64 | string] struct {
	ID     ID
	Region R `db:"-"`
}

func (tenant[R, ID]) AuthIdentifier() string       { return "1" }
func (tenant[R, ID]) AuthPassword() string         { return "" }
func (tenant[R, ID]) AuthRememberToken() string    { return "" }
func (tenant[R, ID]) HasVerifiedEmail() bool       { return false }
func (tenant[R, ID]) EmailForVerification() string { return "" }

type tenants struct{}

func (tenants) Find(context.Context, string) (*tenant[region, int64], error) { return nil, nil }
func (tenants) FindForLogin(context.Context, string) (*tenant[region, int64], error) {
	return nil, nil
}
func (tenants) FindByEmail(context.Context, string) (*tenant[region, int64], error) { return nil, nil }
func (tenants) UpdatePassword(context.Context, *tenant[region, int64], string) error {
	return nil
}
func (tenants) UpdateRememberToken(context.Context, *tenant[region, int64], string) error {
	return nil
}

func verify(r *web.Request) *web.Response {
	if _, err := auth.VerifyEmail[tenant[area, int64]](r); err != nil {
		return web.Fail(err)
	}

	return web.Text("")
}

func main() {
	laravel.Run(laravel.Options{
		Middleware: func(*laravel.Middleware, *config.Config) {},
		Users: []laravel.UserProvider{
			laravel.Users[tenant[region, int64]](tenants{}), // want `VerifyEmail stores the verification with the application's Users, but main\.tenants has no MarkEmailAsVerified method: add one, or embed auth\.ModelUsers`
		},
		Routes: laravel.Routes{Web: func(route *routing.Router, _ *config.Config) { route.Get("/verify", verify) }},
	})
}
