// Package socials logs users in with GitLab.
package socials

import (
	"go.laravel.com/auth/social"
	"go.laravel.com/web"
)

// Redirect sends the user to GitLab.
func Redirect(r *web.Request) *web.Response { return social.Redirect(r, "GitLab") }
