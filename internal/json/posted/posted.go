// Package posted reports the bodies that go.laravel.com/httpclient can't send as
// JSON: the client keeps the error, and returns it for each request (JSON,
// httpclient/client.go:308 of go.laravel.com v0.5.0). The server's answer is another
// matter: what decodes it reads JSON that the program doesn't write.
package posted

import (
	"go/ast"

	"golang.org/x/tools/go/analysis"

	"github.com/mpyw/laravel-go-lint/internal/json/stored"
)

const path = "go.laravel.com/httpclient"

// Run reports each body that can't be encoded.
func Run(pass *analysis.Pass) {
	names := map[string]bool{path + ".JSON": true, "(*" + path + ".Client).JSON": true}
	stored.Calls(pass, names, func(_ *ast.CallExpr, _ string, args []ast.Expr) {
		stored.Given(pass, args[0], stored.Value{Act: "request with the JSON body %s"})
	})
}
