// Command mailer works off the queue, and has the routes for the URLs in its mails. It answers
// no request, so what the handlers lack is no mistake of it.
package main

import (
	"go.laravel.com"

	"example.com/app/auth/session/shared/kernel"
)

func main() {
	laravel.Run(laravel.Options{Jobs: []any{}, Routes: laravel.Routes{Web: kernel.Routes}, Middleware: nil})
}
