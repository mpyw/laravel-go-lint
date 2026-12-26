package rules

import (
	"go/ast"
	"go/token"
	"go/types"
	"maps"
	"testing"

	"golang.org/x/tools/go/analysis"
	"golang.org/x/tools/go/packages"

	"github.com/mpyw/laravel-go-lint/internal/framework"
)

// TestTargetsAreTheFrameworks holds targets to the framework's source: it has
// each exported function of web and validation that takes a list of
// FieldRules, and no other. The parameter before the list is the form.
func TestTargetsAreTheFrameworks(t *testing.T) {
	web := framework.Routing(t).Imports["go.laravel.com/web"]
	got := map[string]int{}
	for _, pkg := range []*packages.Package{web, web.Imports["go.laravel.com/validation"]} {
		for _, obj := range pkg.TypesInfo.Defs {
			fn, ok := obj.(*types.Func)
			if !ok || !fn.Exported() || !fn.Signature().Variadic() {
				continue
			}
			params := fn.Signature().Params()
			last := params.Len() - 1
			if types.TypeString(params.At(last).Type(), nil) != "[]go.laravel.com/validation.FieldRules" {
				continue
			}
			got[fn.FullName()] = last - 1
			if name := params.At(last - 1).Name(); name != "dst" && name != "target" {
				t.Errorf("%s takes %s before the rules, which isn't a form", fn.FullName(), name)
			}
		}
	}
	if !maps.Equal(got, targets) {
		t.Errorf("the framework's functions that take rules are\n%v\nbut targets has\n%v", got, targets)
	}
}

// TestCopiesAreTheFrameworks holds copies to the framework's source: it has
// each exported method of its types that returns one value, of the type that it
// is called on, and no other.
func TestCopiesAreTheFrameworks(t *testing.T) {
	got := map[string]bool{}
	read := map[string]bool{"Check": true, "EachRule": true, "ExistsRule": true, "FieldRules": true, "PasswordRule": true, "UniqueRule": true}
	for fn := range framework.Declared([]*packages.Package{framework.Rule(t), framework.Model(t)}) {
		sig := fn.Signature()
		if sig.Recv() == nil || !fn.Exported() || sig.Results().Len() != 1 || !types.Identical(sig.Results().At(0).Type(), sig.Recv().Type()) {
			continue
		}
		if n, ok := sig.Recv().Type().(*types.Named); ok && read[n.Obj().Name()] {
			got[fn.FullName()] = true
		}
	}
	if !maps.Equal(got, copies) {
		t.Errorf("the framework's methods that return a copy are\n%v\nbut copies has\n%v", got, copies)
	}
}

// TestComparisonsAreTheFrameworks holds comparisons to the framework's source:
// it has each exported function of package rule that makes a Check with an
// otherPtr, itself or through a helper of the package, and no other. Its only
// parameter is the pointer. A Check, and the customMessage that wraps one, are
// the only rules whose pointer validation.For looks up.
func TestComparisonsAreTheFrameworks(t *testing.T) {
	pkg := framework.Rule(t)
	pointed := map[types.Object]bool{}
	resolvers := map[string]bool{}
	decls := framework.Declared([]*packages.Package{pkg})
	for grew := true; grew; {
		grew = false
		for fn, fd := range decls {
			if fn.Name() == "ResolveField" {
				resolvers[types.TypeString(fn.Signature().Recv().Type(), types.RelativeTo(pkg.Types))] = true
				continue
			}
			if pointed[fn] || fd.Body == nil {
				continue
			}
			ast.Inspect(fd.Body, func(n ast.Node) bool {
				switch n := n.(type) {
				case *ast.KeyValueExpr:
					if key, ok := n.Key.(*ast.Ident); ok && key.Name == "otherPtr" {
						pointed[fn], grew = true, true
					}
				case *ast.Ident:
					if pointed[pkg.TypesInfo.Uses[n]] && !pointed[fn] {
						pointed[fn], grew = true, true
					}
				}

				return true
			})
		}
	}
	if want := map[string]bool{"Check": true, "customMessage": true}; !maps.Equal(resolvers, want) {
		t.Errorf("the framework looks up the pointers of %v, not of %v", resolvers, want)
	}
	got := map[string]bool{}
	for fn := range decls {
		if pointed[fn] && fn.Exported() {
			got[fn.Name()] = true
			if n := fn.Signature().Params().Len(); n != 1 {
				t.Errorf("%s takes %d parameters, not one", fn.FullName(), n)
			}
		}
	}
	if !maps.Equal(got, comparisons) {
		t.Errorf("the framework's rules that take a field pointer are\n%v\nbut comparisons has\n%v", got, comparisons)
	}
}

// TestFileRulesAreTheFrameworks holds fileRules to the framework's source: it
// has each exported function and variable of package rule that asks a field for
// its File, itself or through a function of the package, and no other.
func TestFileRulesAreTheFrameworks(t *testing.T) {
	pkg := framework.Rule(t)
	bodies := map[types.Object]ast.Node{}
	for _, f := range pkg.Syntax {
		for _, decl := range f.Decls {
			switch decl := decl.(type) {
			case *ast.FuncDecl:
				bodies[pkg.TypesInfo.Defs[decl.Name]] = decl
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
	asks := map[types.Object]bool{}
	for grew := true; grew; {
		grew = false
		for obj, body := range bodies {
			ast.Inspect(body, func(n ast.Node) bool {
				if id, ok := n.(*ast.Ident); ok && !asks[obj] {
					used := pkg.TypesInfo.Uses[id]
					fn, isFunc := used.(*types.Func)
					if asks[used] || isFunc && fn.FullName() == "(go.laravel.com/validation.Field).File" {
						asks[obj], grew = true, true
					}
				}

				return true
			})
		}
	}
	got := map[string]bool{}
	for obj := range asks {
		if obj.Exported() {
			got[obj.Name()] = true
		}
	}
	if !maps.Equal(got, fileRules) {
		t.Errorf("the framework's rules that check an upload are\n%v\nbut fileRules has\n%v", got, fileRules)
	}
}

// TestRulesHintNamesNoStructOfAnotherModule gives rulesHint a struct without a name, as a
// field of another module's struct may point to. No package that the fixtures import has
// such a field.
func TestRulesHintNamesNoStructOfAnotherModule(t *testing.T) {
	pass := &analysis.Pass{Pkg: types.NewPackage("example.com/app", "app")}
	for path, want := range map[string]string{
		"example.com/app": "declare that struct as a type, with a Rules method that gives these rules",
		"example.com/lib": "",
	} {
		city := types.NewField(token.NoPos, types.NewPackage(path, "p"), "City", types.Typ[types.String], false)
		if got := rulesHint(pass, types.NewStruct([]*types.Var{city}, nil)); got != want {
			t.Errorf("rulesHint of a struct of %s is %q, want %q", path, got, want)
		}
	}
}
