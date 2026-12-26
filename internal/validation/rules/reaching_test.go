package rules

import (
	"go/ast"
	"go/types"

	"golang.org/x/tools/go/packages"
)

// reaching returns the exported functions and variables of pkg that use one of
// the functions of the package named in by, itself or through another of the
// package, but not through one named in stop.
//
//declscope:shared // collection_test.go and text_test.go read the framework with it
func reaching(pkg *packages.Package, by, stop map[string]bool) map[string]bool {
	bodies := map[types.Object]ast.Node{}
	for _, f := range pkg.Syntax {
		for _, decl := range f.Decls {
			switch decl := decl.(type) {
			case *ast.FuncDecl:
				if decl.Recv == nil {
					bodies[pkg.TypesInfo.Defs[decl.Name]] = decl
				}
			case *ast.GenDecl:
				for _, spec := range decl.Specs {
					if spec, ok := spec.(*ast.ValueSpec); ok {
						for i, value := range spec.Values {
							bodies[pkg.TypesInfo.Defs[spec.Names[i]]] = value
						}
					}
				}
			}
		}
	}
	found := map[types.Object]bool{}
	for grew := true; grew; {
		grew = false
		for obj, body := range bodies {
			ast.Inspect(body, func(n ast.Node) bool {
				if id, ok := n.(*ast.Ident); ok && !found[obj] && !stop[obj.Name()] {
					used := pkg.TypesInfo.Uses[id]
					if found[used] || used != nil && used.Parent() == pkg.Types.Scope() && by[used.Name()] {
						found[obj], grew = true, true
					}
				}

				return true
			})
		}
	}
	got := map[string]bool{}
	for obj := range found {
		if obj.Exported() {
			got[obj.Name()] = true
		}
	}

	return got
}
