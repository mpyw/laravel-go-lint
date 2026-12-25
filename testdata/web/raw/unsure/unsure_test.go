package unsure_test

import (
	"testing"

	"go.laravel.com/db"
	"go.laravel.com/web"
)

// TestAQuery has a handler of its own, which no visitor reaches.
func TestAQuery(t *testing.T) {
	handler := web.Handler(func(r *web.Request) *web.Response {
		return web.JSON(db.Table("users").OrderByRaw(r.FormValue("sort")))
	})
	if handler == nil {
		t.Error("there is no handler")
	}
}

func inTest(r *web.Request) *web.Response {
	return web.JSON(db.Table("users").OrderByRaw(r.FormValue("sort")))
}

var _ = inTest
