// Command namedapp is the program of package named.
package main

import (
	"go.laravel.com"

	"example.com/app/auth/session/named"
)

func main() { // want `Member has no column "id": its columns are member_id, handle, password, remember_token(?<hint> \(give laravel\.Users a provider with its own UpdateRememberToken, and its ModelUsers the Username "handle"\) \(auth\.Logout at example\.com/app/auth/session/named/named\.go:74\))$` `Member has no column "email": its columns are member_id, handle, password, remember_token(?<hint> \(give laravel\.Users a provider with its own FindByEmail, and its ModelUsers the Username "handle"\) \(auth\.ResetPassword at example\.com/app/auth/session/named/named\.go:80\))$`
	laravel.Run(laravel.Options{Middleware: named.Middleware, Routes: laravel.Routes{Web: named.Routes}})
}
