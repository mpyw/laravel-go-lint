package redis

import (
	"go/ast"
	"go/parser"
	"go/token"
	"go/types"
	"testing"

	"golang.org/x/tools/go/analysis"
)

// go vet gives a package only the facts of the packages that it imports itself. So a
// package that calls neither Add nor Remove has to pass on what the fact of an import says.
func TestAFactIsPassedOn(t *testing.T) {
	if len(Analyzer.FactTypes) != 1 || Analyzer.FactTypes[0].(*Changes) == nil {
		t.Errorf("the analyzer lists the facts %v, without its own", Analyzer.FactTypes)
	}
	for path, want := range map[string]bool{"example.com/app/nightly": true, "go.laravel.com/redis": false} {
		exported := false
		imported := types.NewPackage("example.com/app/views", "views")
		fset := token.NewFileSet()
		file, err := parser.ParseFile(fset, "p.go", `package p; import _ "example.com/app/views"`, 0)
		if err != nil {
			t.Fatal(err)
		}
		pass := &analysis.Pass{
			Fset:  fset,
			Files: []*ast.File{file},
			Pkg:   types.NewPackage(path, "p"),
			TypesInfo: &types.Info{Defs: map[*ast.Ident]types.Object{
				file.Imports[0].Name: types.NewPkgName(token.NoPos, nil, "_", imported),
			}},
			AllPackageFacts: func() []analysis.PackageFact {
				return []analysis.PackageFact{{Package: imported, Fact: new(Changes)}}
			},
			ExportPackageFact: func(fact analysis.Fact) { fact.AFact(); exported = true },
		}
		if got := check(pass); got != want || exported != want {
			t.Errorf("%s has the fact: %t, and gives it: %t, want %t", path, got, exported, want)
		}
	}
}
