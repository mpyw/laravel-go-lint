// The test of text.go reads what that file declares, so it joins its namespace.
//
//declscope:namespace rules

package rules

import (
	"go/ast"
	"go/types"
	"maps"
	"testing"

	"golang.org/x/tools/go/packages"

	"github.com/mpyw/laravel-go-lint/internal/framework"
)

// reaching returns the exported functions and variables of pkg that use one of
// the functions of the package named in by, itself or through another of the
// package, but not through one named in stop.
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

// TestTextRulesAreTheFrameworks holds textRules to the framework's source: it
// has each exported function and variable of package rule that reads the value
// with textOf, which takes numbers, or with stringValue alone, and no other.
// fieldRat reads text as a number for the rules of numbers.
func TestTextRulesAreTheFrameworks(t *testing.T) {
	pkg := framework.Rule(t)
	written := reaching(pkg, map[string]bool{"textOf": true}, map[string]bool{"fieldRat": true})
	got := map[string]textRule{}
	for name := range reaching(pkg, map[string]bool{"stringValue": true}, map[string]bool{"fieldRat": true}) {
		got[name] = stringRule
		if written[name] {
			got[name] = writtenRule
		}
	}
	// The rules of dates read a time.Time or a date.Date too.
	maps.DeleteFunc(got, func(name string, _ textRule) bool { _, dated := dateRules[name]; return dated })
	if !maps.Equal(got, textRules) {
		t.Errorf("the framework's rules that read text are\n%v\nbut textRules has\n%v", got, textRules)
	}
}

// TestCollectionRulesAreTheFrameworks holds collectionRules to the framework's
// source: it has each exported function and variable of package rule that asks
// whether the value is a list, itself or through keysOf, and no other. In and
// NotIn take one value or a list, through everyItem and matchesScalar.
func TestCollectionRulesAreTheFrameworks(t *testing.T) {
	got := reaching(framework.Rule(t), map[string]bool{"isList": true}, map[string]bool{"everyItem": true, "matchesScalar": true})
	if !maps.Equal(got, collectionRules) {
		t.Errorf("the framework's rules of a list are\n%v\nbut collectionRules has\n%v", got, collectionRules)
	}
}
