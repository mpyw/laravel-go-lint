package oracle_test

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"testing"

	"go.laravel.com/routing"
	"go.laravel.com/web"

	"example.com/app/route/outside"
)

// TestARouteOutsideItsGroupIsNotGuarded boots the routes of each case of
// package outside, and asks for the reported route where it is, without what the
// group's middleware asks for. outside.Right, Changed, and Unfollowed aren't
// here: the analyzer is silent.
func TestARouteOutsideItsGroupIsNotGuarded(t *testing.T) {
	for _, c := range outside.Cases {
		file, start, end := linesOf(t, c.Routes)
		t.Run(fmt.Sprintf("%d", start), func(t *testing.T) {
			wants := 0
			for line := start; line <= end; line++ {
				wants += len(wantsAt(t, file, line))
			}
			// A route with the guard of its own has no report.
			if (wants == 0) != (c.Status == http.StatusUnauthorized) {
				t.Error("no want, or one too many")
			}
			route := routing.New()
			c.Routes(route)
			handler, err := route.Handler()
			if err != nil {
				t.Fatal(err)
			}
			if got := handler(web.NewRequest(httptest.NewRequest("GET", c.URL, nil))).Status; got != c.Status {
				t.Errorf("%d wants, and %s gets %d, not %d", wants, c.URL, got, c.Status)
			}
		})
	}
}
