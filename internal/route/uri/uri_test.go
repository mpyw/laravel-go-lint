package uri

import (
	"go/ast"
	"go/parser"
	"go/printer"
	"go/token"
	"slices"
	"strings"
	"testing"

	"github.com/mpyw/laravel-go-lint/internal/framework"
)

// TestTheParserIsTheFrameworks holds each declaration of uri.go but the
// exported functions, which call them, to the framework's source: the same
// tokens, apart from the comments, the case of
// a name's letters, and the package that a name is in. So a change of the
// framework's grammar, of its order, or of its words fails it.
func TestTheParserIsTheFrameworks(t *testing.T) {
	routing := framework.Routing(t)
	pattern := routing.Imports["go.laravel.com/internal/routepattern"]
	fset := token.NewFileSet()
	ours, err := parser.ParseFile(fset, "uri.go", nil, 0)
	if err != nil {
		t.Fatal(err)
	}
	theirs := declarations(t, routing.Fset, slices.Concat(pattern.Syntax, routing.Syntax))
	wrappers := []string{"problem", "joined", "paths", "fills", "nameable", "add"}
	compared := 0
	for name, got := range declarations(t, fset, []*ast.File{ours}) {
		if slices.Contains(wrappers, name) {
			continue
		}
		compared++
		if want := theirs[name]; got != want {
			t.Errorf("uri.go has\n%s\nbut the framework has\n%s", got, want)
		}
	}
	// Of a path: kind, its constants, identifier, isName, parse, expand, and
	// join. Of a domain: isHostLabel, domain, label, and parseDomain. Of a
	// redirect: placeholder and checkDestination. Of a mux: registeredAt and
	// register.
	if compared != 15 {
		t.Errorf("compared %d declarations, not 15", compared)
	}
}

// declarations gives the source of each function, type, constant group, and
// variable of files, by its first name, without comments, with its names in
// lower case, and without the package routepattern before one. A method has
// its type's name in its own.
func declarations(t *testing.T, fset *token.FileSet, files []*ast.File) map[string]string {
	t.Helper()
	out := map[string]string{}
	for _, f := range files {
		for _, d := range f.Decls {
			var name string
			switch d := d.(type) {
			case *ast.FuncDecl:
				d.Doc, name = nil, d.Name.Name
				if d.Recv != nil {
					name = source(t, fset, d.Recv.List[0].Type) + "." + name
				}
			case *ast.GenDecl:
				if d.Tok == token.IMPORT {
					continue
				}
				d.Doc = nil
				for _, spec := range d.Specs {
					switch spec := spec.(type) {
					case *ast.TypeSpec:
						spec.Doc, name = nil, spec.Name.Name
					case *ast.ValueSpec:
						if spec.Doc = nil; name == "" {
							name = spec.Names[0].Name
						}
					}
				}
			}
			out[strings.ToLower(name)] = source(t, fset, d)
		}
	}

	return out
}

func source(t *testing.T, fset *token.FileSet, n ast.Node) string {
	t.Helper()
	ast.Inspect(n, func(n ast.Node) bool {
		if id, ok := n.(*ast.Ident); ok {
			id.Name = strings.ToLower(id.Name)
		}

		return true
	})
	var b strings.Builder
	if err := printer.Fprint(&b, fset, n); err != nil {
		t.Fatal(err)
	}

	return strings.Join(strings.Fields(strings.ReplaceAll(b.String(), "routepattern.", "")), " ")
}
