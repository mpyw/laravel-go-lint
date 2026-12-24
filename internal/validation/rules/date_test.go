//declscope:namespace rules

package rules

import (
	"go/ast"
	"go/types"
	"maps"
	"testing"

	"github.com/mpyw/laravel-go-lint/internal/framework"
	"github.com/mpyw/laravel-go-lint/internal/validation/form"
)

// TestDateRulesAreTheFrameworks holds dateRules to the framework's source: it
// has each exported function and variable of package rule that reads a date,
// itself or through a function of the package, with the kinds that it reads, and
// no other. calendar and instant read the two kinds from a value, and time.Parse
// reads text only.
func TestDateRulesAreTheFrameworks(t *testing.T) {
	pkg := framework.Rule(t)
	reads := map[types.Object]form.Dates{}
	uses := map[types.Object][]types.Object{}
	add := func(name *ast.Ident, body ast.Node) {
		obj := pkg.TypesInfo.Defs[name]
		ast.Inspect(body, func(n ast.Node) bool {
			if id, ok := n.(*ast.Ident); ok {
				uses[obj] = append(uses[obj], pkg.TypesInfo.Uses[id])
			}

			return true
		})
		switch name.Name {
		case "calendar":
			reads[obj] = form.Calendar
		case "instant":
			reads[obj] = form.Instant
		}
	}
	for _, f := range pkg.Syntax {
		for _, decl := range f.Decls {
			switch decl := decl.(type) {
			case *ast.FuncDecl:
				add(decl.Name, decl)
			case *ast.GenDecl:
				for _, spec := range decl.Specs {
					if spec, ok := spec.(*ast.ValueSpec); ok {
						for i, value := range spec.Values {
							add(spec.Names[i], value)
						}
					}
				}
			}
		}
	}
	for grew := true; grew; {
		grew = false
		for obj, used := range uses {
			read := reads[obj]
			for _, u := range used {
				read |= reads[u]
				if fn, ok := u.(*types.Func); ok && fn.FullName() == "time.Parse" {
					read |= form.Text
				}
			}
			if read != reads[obj] {
				reads[obj], grew = read, true
			}
		}
	}
	got, want := map[string]form.Dates{}, map[string]form.Dates{}
	for obj, read := range reads {
		if obj.Exported() && read != 0 {
			got[obj.Name()] = read
		}
	}
	for name, rule := range dateRules {
		want[name] = rule.reads
	}
	if !maps.Equal(got, want) {
		t.Errorf("the framework's rules that read a date are\n%v\nbut dateRules has\n%v", got, want)
	}
}
