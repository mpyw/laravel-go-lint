// Command bare makes no application, so it may be another program of one. The analyzer is
// silent on every login.
package main

import (
	"go.laravel.com"

	"example.com/app/auth/social/logins"
)

func main() {
	_ = laravel.Routes{Web: logins.Routes}
}
