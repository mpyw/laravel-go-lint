// Package claimed has handlers for the users of package claims, which it imports.
package claimed

import (
	"go.laravel.com/web"

	"example.com/app/auth/password/claims"
	"example.com/app/auth/password/models"
)

// Guard logs the users in.
var Guard = claims.Guard

// Me answers with the logged-in user.
func Me(r *web.Request) *web.Response { return web.JSON(r.User[models.User]()) }

// Member answers with a logged-in member.
func Member(r *web.Request) *web.Response { return web.JSON(r.User[models.Member]()) }

// Pointed answers with a user of a type that no guard of claims logs in.
func Pointed(r *web.Request) *web.Response {
	return web.JSON(r.User[models.Pointed]()) // want `models\.Pointed\.Password`
}
