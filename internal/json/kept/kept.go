// Package kept reports the values that go.laravel.com/session and go.laravel.com/crypt
// can't write as JSON. The session panics (jsonCopy, session/session.go:228), and
// crypt returns an error (crypt/crypt.go:264). The line numbers are those of
// go.laravel.com v0.5.0.
package kept

import (
	"go/ast"

	"golang.org/x/tools/go/analysis"

	"github.com/mpyw/laravel-go-lint/internal/json/stored"
)

const (
	session = "(*go.laravel.com/session.Session)."
	crypt   = "go.laravel.com/crypt."
)

var (
	write   = stored.Value{Act: "session write of %s", Fails: "panics"}
	encrypt = stored.Value{Act: "encryption of %s"}
)

// takers are the functions that write a value, with the index of it after the
// receiver. A response's With flashes into the session once it is sent
// (web/response.go:311).
var takers = map[string]struct {
	at int
	v  stored.Value
}{
	session + "Put":                       {1, write},
	session + "Flash":                     {1, write},
	session + "Now":                       {1, write},
	"(*go.laravel.com/web.Response).With": {1, write},
	"(*" + crypt + "Encrypter).Encrypt":   {0, encrypt},
	crypt + "Encrypt":                     {1, encrypt},
}

// Run reports each value that can't be written.
func Run(pass *analysis.Pass) {
	names := map[string]bool{}
	for name := range takers {
		names[name] = true
	}
	stored.Calls(pass, names, func(_ *ast.CallExpr, name string, args []ast.Expr) {
		t := takers[name]
		stored.Given(pass, args[t.at], t.v)
	})
}
