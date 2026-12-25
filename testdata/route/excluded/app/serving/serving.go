// Command serving is a program whose routes leave global middleware out.
package main

import (
	laravel "go.laravel.com"
	"go.laravel.com/config"
	"go.laravel.com/middleware"
	"go.laravel.com/routing"

	"example.com/app/route/excluded/app/excluding"
	"example.com/app/route/excluded/echo"
)

func main() { // want `^Without, in the call at example\.com/app/route/excluded/app/excluding/excluding\.go:21, excludes no middleware\.SpoofMethods in this application, since Laravel runs it on every request before it chooses a route$` `^Without, in the call at example\.com/app/route/excluded/app/routes/routes\.go:14, excludes no middleware\.TrimStrings in this application, since Laravel runs it on every request before it chooses a route$` `^Without, in the call at example\.com/app/route/excluded/app/routes/routes\.go:15, excludes no middleware\.ConvertEmptyStrings in this application, since Laravel runs it on every request before it chooses a route$` `^Without, in the call at example\.com/app/route/excluded/app/routes/routes\.go:16, excludes no middleware\.SecurityHeaders in this application, since Laravel runs it on every request before it chooses a route$`
	o := excluding.Options()
	o.Routes.API = api
	app, err := laravel.New(o)
	if err != nil {
		panic(err)
	}
	_ = app.Close()
}

// api is in the program itself, which no other application can share, so the
// report is at the call and says what to change.
func api(route *routing.Router, _ *config.Config) {
	route.Get("/hosts", echo.Echo).Without(middleware.TrustHosts{}) // want `^Without excludes no middleware\.TrustHosts, since Laravel runs it on every request before it chooses a route: remove it from Without$`
}
