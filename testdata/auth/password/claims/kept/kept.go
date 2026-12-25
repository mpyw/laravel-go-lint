// Package kept logs in users with a function of another package, which may leave their
// secrets out.
package kept

import (
	"go.laravel.com/auth"
	"go.laravel.com/web"

	"example.com/app/auth/password/claims/whole"
	"example.com/app/auth/password/models"
)

// Guard logs the users in.
var Guard = auth.Via(whole.Find)

// Me answers with the logged-in user.
func Me(r *web.Request) *web.Response { return web.JSON(r.User[models.User]()) }
