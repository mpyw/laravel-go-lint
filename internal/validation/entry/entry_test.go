package entry

import (
	"go/ast"
	"go/types"
	"maps"
	"slices"
	"testing"

	"golang.org/x/tools/go/packages"
	"golang.org/x/tools/go/types/typeutil"

	"github.com/mpyw/laravel-go-lint/internal/framework"
)

// walks are the framework's two walks of a form's type.
var walks = []string{
	"go.laravel.com/internal/dot.CheckSometimes",
	"(*go.laravel.com/validation.run).checkSchemaCached",
}

// reaches is which of walks each walk of points is.
var reaches = map[walk][]string{
	binds:     walks[:1],
	requests:  walks,
	validates: walks[1:],
}

// onlyBinds reports whether n is r.check(elem, dst, false, nil), a call of the
// function of web that binds a form, told not to validate it.
func onlyBinds(info *types.Info, n ast.Node) bool {
	call, ok := n.(*ast.CallExpr)
	if !ok {
		return false
	}
	fn := typeutil.StaticCallee(info, call)
	if fn == nil || fn.FullName() != request+"check" {
		return false
	}
	validate, ok := call.Args[2].(*ast.Ident)

	return ok && validate.Name == "false"
}

// unread takes its form in a field of an Input, which the analyzer doesn't
// read (see points).
const unread = "(go.laravel.com/validation.Validator).Validate"

// TestPointsAreTheFrameworks holds points to the framework's source: it has
// each exported function of web and validation that reaches a walk through
// the functions of the two packages, and no other, with the walks that it
// reaches. A point's target is its parameter named dst or target, which only
// the rules for the form follow, and a point without one is generic.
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
					if onlyBinds(pkg.TypesInfo, n) {
						return false
					}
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
	reached := map[*types.Func]map[string]bool{}
	for grew := true; grew; {
		grew = false
		for fn, used := range uses {
			for _, u := range used {
				found := maps.Clone(reached[u])
				if slices.Contains(walks, u.FullName()) {
					found = map[string]bool{u.FullName(): true}
				}
				for walk := range found {
					if !reached[fn][walk] {
						if reached[fn] == nil {
							reached[fn] = map[string]bool{}
						}
						reached[fn][walk], grew = true, true
					}
				}
			}
		}
	}
	var got []string
	for fn, found := range reached {
		if !fn.Exported() || fn.FullName() == unread {
			continue
		}
		name := fn.FullName()
		got = append(got, name)
		p, ok := points[name]
		if !ok {
			continue
		}
		for _, walk := range walks {
			if found[walk] != slices.Contains(reaches[p.walk], walk) {
				t.Errorf("%s reaches %s: %v, but points says otherwise", name, walk, found[walk])
			}
		}
		target := -1
		params := fn.Signature().Params()
		for i := range params.Len() {
			if n := params.At(i).Name(); n == "dst" || n == "target" {
				target = i
			}
		}
		if after := params.Len() - target - 1; target >= 0 && after > 0 && (after != 1 || params.At(target+1).Name() != "fields") {
			t.Errorf("%s takes more than rules after its form", name)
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
