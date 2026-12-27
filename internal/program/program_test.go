package program_test

import (
	"go/ast"
	"go/token"
	"go/types"
	"slices"
	"testing"

	"github.com/mpyw/laravel-go-lint/internal/framework"
	"github.com/mpyw/laravel-go-lint/internal/program"
)

func TestTheMainFunction(t *testing.T) {
	for _, c := range []struct {
		path, name string
		declares   bool
		program    bool
	}{
		{"example.com/app", "main", true, true},
		{"example.com/app", "main", false, false},
		{"example.com/app", "app", true, false},
		// The program that go test writes.
		{"example.com/app.test", "main", true, false},
	} {
		pkg := types.NewPackage(c.path, c.name)
		if c.declares {
			pkg.Scope().Insert(types.NewFunc(token.Pos(7), pkg, "main", types.NewSignatureType(nil, nil, nil, nil, nil, false)))
		}
		main := program.Main(pkg)
		if (main != nil) != c.program || main != nil && main.Pos() != 7 {
			t.Errorf("the main function of %+v is %v", c, main)
		}
	}
}

func TestFramework(t *testing.T) {
	for path, want := range map[string]bool{"go.laravel.com": true, "go.laravel.com/web": true, "go.laravel.community/web": false, "example.com/app": false} {
		if got := program.Framework(types.NewPackage(path, "p")); got != want {
			t.Errorf("%s is the framework's: %t", path, got)
		}
	}
	if program.Framework(types.Universe.Lookup("error").Type().Underlying().(*types.Interface).Method(0).Pkg()) {
		t.Error("the method of an error is the framework's")
	}
}

// TestOption reads a field of a package of the framework that has the options, and of one
// that go vet gives without them.
func TestOption(t *testing.T) {
	for _, declares := range []bool{true, false} {
		pkg := types.NewPackage("go.laravel.com", "laravel")
		http := types.NewField(1, pkg, "HTTP", types.Typ[types.Int], false)
		if declares {
			pkg.Scope().Insert(types.NewTypeName(1, pkg, "Options", nil))
			types.NewNamed(pkg.Scope().Lookup("Options").(*types.TypeName), types.NewStruct([]*types.Var{http}, nil), nil)
		}
		web := types.NewField(2, pkg, "Web", types.Typ[types.Int], false)
		for field, want := range map[*types.Var]string{http: "HTTP", web: ""} {
			if !declares {
				want = field.Name()
			}
			id := ast.NewIdent(field.Name())
			if got := program.Option(&types.Info{Uses: map[*ast.Ident]types.Object{id: field}}, id); got != want {
				t.Errorf("with the options %t, %s is the option %q", declares, field.Name(), got)
			}
		}
	}
}

func TestReadsOptions(t *testing.T) {
	for path, want := range map[string]bool{"go.laravel.com": true, "go.laravel.com/laraveltest": true, "go.laravel.com/horizon": false, "example.com/app": false} {
		if got := program.ReadsOptions(types.NewPackage(path, "p")); got != want {
			t.Errorf("%s reads the options: %t", path, got)
		}
	}
}

// TestNoOtherStructHasTheNameOfAnOption holds Option's answer without the options to the
// framework's source, for the options that the analyzers ask for.
func TestNoOtherStructHasTheNameOfAnOption(t *testing.T) {
	owners := map[string][]string{}
	for _, object := range framework.Root(t).TypesInfo.Defs {
		name, ok := object.(*types.TypeName)
		// No other package names an unexported one.
		if !ok || !name.Exported() {
			continue
		}
		if fields, ok := name.Type().Underlying().(*types.Struct); ok {
			for field := range fields.Fields() {
				owners[field.Name()] = append(owners[field.Name()], name.Name())
			}
		}
	}
	for _, option := range []string{"HTTP", "Middleware", "Services", "Users"} {
		if !slices.Equal(owners[option], []string{"Options"}) {
			t.Errorf("the structs with a field %s are %q", option, owners[option])
		}
	}
}
