package routes

import (
	"go.laravel.com/routing"
	"go.laravel.com/web"

	"example.com/app/auth/skeleton/mistaken/models"
)

// Channels decides who may listen to the private channels.
func Channels(channel *routing.Channels) {
	channel.Private("users.{handle}", func(r *web.Request, user *models.User) (bool, error) {
		return r.PathValue("handle") == user.Handle, nil
	})
}
