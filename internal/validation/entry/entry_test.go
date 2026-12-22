package entry

import (
	"go/ast"
	"go/types"
	"maps"
	"slices"
	"testing"

	"golang.org/x/tools/go/packages"

	"github.com/mpyw/laravel-go-lint/internal/framework"
)

// walks are the framework's two walks of a form's type, and whether each is
// checkSchema.
var walks = map[string]bool{
	"go.laravel.com/internal/dot.CheckSometimes":         false,
	"(*go.laravel.com/validation.run).checkSchemaCached": true,
}

// unread takes its form in a field of an Input, which the analyzer doesn't
// read (see points).
const unread = "(go.laravel.com/validation.Validator).Validate"

// TestPointsAreTheFrameworks holds points to the framework's source: it has
// each exported function of web and validation that reaches a walk through
// the functions of the two packages, and no other. One that reaches both
// comes to CheckSometimes first, so that is its walk in points. A point's
// target is its parameter named dst or target, and a point without one is
// generic.
func TestPointsAreTheFrameworks(t *testing.T) {
	web := framework.Routing(t).Imports["go.laravel.com/web"]
	// The functions that each function names.
	uses := map[*types.Func][]*types.Func{}
	for _, pkg := range []*packages.Package{web, web.Imports["go.laravel.com/validation"]} {
		for _, f := range pkg.Syntax {
			for _, decl := range f.Decls {
				fd, ok := decl.(*ast.FuncDecl)
				if !ok || fd.Body == nil {
					continue
				}
				fn := pkg.TypesInfo.Defs[fd.Name].(*types.Func)
				ast.Inspect(fd.Body, func(n ast.Node) bool {
					if id, ok := n.(*ast.Ident); ok {
						if used, ok := pkg.TypesInfo.Uses[id].(*types.Func); ok {
							uses[fn] = append(uses[fn], used.Origin())
						}
					}

					return true
				})
			}
		}
	}
	reached := map[*types.Func]map[bool]bool{}
	for grew := true; grew; {
		grew = false
		for fn, used := range uses {
			for _, u := range used {
				found := maps.Clone(reached[u])
				if schema, ok := walks[u.FullName()]; ok {
					found = map[bool]bool{schema: true}
				}
				for schema := range found {
					if !reached[fn][schema] {
						if reached[fn] == nil {
							reached[fn] = map[bool]bool{}
						}
						reached[fn][schema], grew = true, true
					}
				}
			}
		}
	}
	var got []string
	for fn, schemas := range reached {
		if !fn.Exported() || fn.FullName() == unread {
			continue
		}
		name := fn.FullName()
		got = append(got, name)
		p, ok := points[name]
		if !ok {
			continue
		}
		if p.schema == schemas[false] {
			t.Errorf("%s reaches CheckSometimes: %v, but points says that its walk is checkSchema: %v", name, schemas[false], p.schema)
		}
		target := -1
		for i := range fn.Signature().Params().Len() {
			if n := fn.Signature().Params().At(i).Name(); n == "dst" || n == "target" {
				target = i
			}
		}
		if target != p.target {
			t.Errorf("%s takes its form at %d, but points says %d", name, target, p.target)
		}
		if target < 0 && fn.Signature().TypeParams().Len() != 1 {
			t.Errorf("%s has no form in its parameters, nor one type parameter", name)
		}
	}
	slices.Sort(got)
	if want := slices.Sorted(maps.Keys(points)); !slices.Equal(got, want) {
		t.Errorf("the framework's walks are reached by\n%q\nbut points has\n%q", got, want)
	}
}
