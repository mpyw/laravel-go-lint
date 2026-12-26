// Package bootstrap configures the application.
package bootstrap

import (
	"go.laravel.com"
	"go.laravel.com/auth"
	"go.laravel.com/auth/social"
	"go.laravel.com/config"
	"go.laravel.com/db"
	"go.laravel.com/db/sqlite"
	"go.laravel.com/inertia"
	"go.laravel.com/web"

	"example.com/app/auth/skeleton/right/commands"
	"example.com/app/auth/skeleton/right/database/migrations"
	"example.com/app/auth/skeleton/right/jobs"
	"example.com/app/auth/skeleton/right/listeners"
	"example.com/app/auth/skeleton/right/models"
	"example.com/app/auth/skeleton/right/resources"
	"example.com/app/auth/skeleton/right/routes"
	"example.com/app/auth/skeleton/right/services"
)

// Options is the application, for main and for the tests.
func Options() laravel.Options {
	return laravel.Options{
		Routes: laravel.Routes{
			Web:      routes.Web,
			API:      routes.API,
			Channels: routes.Channels,
			Health:   "/up",
		},
		Views:      resources.Views,
		Drivers:    []db.Driver{sqlite.Driver},
		Migrations: migrations.All,
		Commands:   commands.All,
		Schedule:   commands.Schedule,
		Listeners:  listeners.All,
		Jobs:       jobs.All,
		Services:   laravel.BuildServices(services.New),
		Register: func(app *laravel.Registrar) error {
			app.SocialProvider("gitlab", social.OAuth2{
				AuthorizeURL: "https://gitlab.com/oauth/authorize",
				ClientID:     app.Env().String("GITLAB_CLIENT_ID", "id"),
				User:         social.UserInfo("https://gitlab.com/oauth/userinfo"),
			})

			return nil
		},
		Users: []laravel.UserProvider{
			laravel.Users[models.User](models.Users{ModelUsers: auth.ModelUsers[models.User]{Username: "handle"}}),
			laravel.Users[models.Client](models.Clients{}),
		},
		Middleware: func(m *laravel.Middleware, _ *config.Config) {
			m.Web.Append(auth.Session[models.User]{Username: "handle"})
			m.Web.Append(inertia.Middleware{Share: share, ErrorPage: "Error"})
		},
	}
}

func share(r *web.Request) (inertia.Props, error) {
	return inertia.Props{"name": config.From(r).App.Name, "status": r.Session().Get("status")}, nil
}
