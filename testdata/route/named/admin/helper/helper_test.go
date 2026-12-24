package helper

import "go.laravel.com/routing"

// mount gives a router the prefix of the admin area. That is a test's, so it
// says nothing of what the program does.
func mount(route *routing.Router) { teams(route.Name("wing.")) }
