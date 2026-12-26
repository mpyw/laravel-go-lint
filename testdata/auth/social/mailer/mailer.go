// Command mailer works off the queue, and has the routes for the URLs in its mails. It answers
// no request, so the analyzer is silent on every login.
package main

import (
	"go.laravel.com"

	"example.com/app/auth/social/logins"
)

func main() {
	laravel.Run(laravel.Options{Jobs: []any{}, Routes: laravel.Routes{Web: logins.Routes}})
}
