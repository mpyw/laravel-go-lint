package sites

import (
	"net/http/httptest"
	"strconv"
	"testing"

	"go.laravel.com"
	"go.laravel.com/config"
	"go.laravel.com/routing"
	"go.laravel.com/web"

	"example.com/app/route/handled/blog"
)

// A test may give an application a function, register a handler, call one, and set a parameter.
// None of this hides a report, or gives one.
func TestLine(t *testing.T) {
	r := &web.Request{Request: httptest.NewRequest("GET", "/", nil)}
	r.SetPathValue("post", "x")
	if res := line(r); res == nil {
		t.Error("there is no response")
	}
	_ = laravel.Routes{Web: Drafts}
	_ = laravel.Routes{Web: func(route *routing.Router, _ *config.Config) {
		route.Get("/{post}", blog.Show)
		route.Get("/test", func(r *web.Request) *web.Response {
			id, err := strconv.Atoi(r.PathValue("post"))
			if err != nil {
				return web.Abort(404)
			}

			return web.Text(strconv.Itoa(id))
		})
		admin(route.Prefix("/{post}"))
	}}
}
