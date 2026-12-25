package routes

import (
	"testing"

	laravel "go.laravel.com"
)

// A test may build an application of its own, whose options aren't the
// program's.
func TestOptions(t *testing.T) {
	if o := (laravel.Options{Routes: laravel.Routes{Web: Web}}); o.Routes.Web == nil {
		t.Fatal("no routes")
	}
}
