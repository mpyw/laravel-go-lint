package main

import (
	"testing"

	laravel "go.laravel.com"

	"example.com/app/route/excluded/changed/routes"
)

// A test may build an application of its own, which isn't the program's.
func TestOptions(t *testing.T) {
	if o := (laravel.Options{Routes: laravel.Routes{Web: routes.Web}}); o.Routes.Web == nil {
		t.Fatal("no routes")
	}
}
