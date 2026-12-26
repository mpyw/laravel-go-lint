// Package unkeyed holds a program whose user model has no id column, and that logs users
// out. unkeyedapp is its command, which has the report.
package unkeyed

import (
	"go.laravel.com"
	"go.laravel.com/auth"
	"go.laravel.com/config"
	"go.laravel.com/web"
)

// Member has its key in a column of another name.
type Member struct {
	ID    int64 `db:"member_id"`
	Email string
}

func (Member) AuthIdentifier() string    { return "1" }
func (Member) AuthPassword() string      { return "" }
func (Member) AuthRememberToken() string { return "" }

// Middleware logs members in.
func Middleware(m *laravel.Middleware, _ *config.Config) {
	m.Web.Append(auth.Session[Member]{})
}

// Cases are the calls, which each run in a request.
var Cases = []func(r *web.Request){
	func(r *web.Request) {
		_ = auth.Login(r, &Member{ID: 1}, false)
		_ = auth.Logout(r)
	},
}

// Clean are the calls that auth.ModelUsers can make.
var Clean = []func(r *web.Request){
	func(r *web.Request) {
		_ = auth.Login(r, &Member{ID: 1}, false)
		_ = auth.LogoutCurrentDevice(r)
	},
}
