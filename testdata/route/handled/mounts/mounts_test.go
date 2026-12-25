package mounts

import (
	"strconv"
	"testing"

	"go.laravel.com/config"
	"go.laravel.com/routing"
	"go.laravel.com/web"

	"example.com/app/route/handled/blog"
	_ "example.com/app/route/handled/faked"
	"example.com/app/route/handled/sites"
)

// A test may use the program's functions and handlers, and make routers. None of this hides a
// report, or gives one.
func TestRoutes(t *testing.T) {
	_ = []func(*routing.Router, *config.Config){Shop{}.routes}
	_ = []web.Handler{blog.Banner}
	own := routing.New()
	own.Get("/test", func(r *web.Request) *web.Response {
		id, err := strconv.Atoi(r.PathValue("post"))
		if err != nil {
			return web.Abort(404)
		}

		return web.Text(strconv.Itoa(id))
	})
	sites.Feed(own.Prefix("/by/{post}"))
	if _, err := own.Handler(); err != nil {
		t.Error(err)
	}
}
