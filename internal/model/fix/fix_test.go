package fix_test

import (
	"go/ast"
	"go/importer"
	"go/parser"
	"go/token"
	"go/types"
	"testing"

	"golang.org/x/tools/go/analysis"

	"github.com/mpyw/laravel-go-lint/internal/model/fix"
	"github.com/mpyw/laravel-go-lint/internal/model/schema"
)

// load returns the package of a source, and the type called T in it.
func load(t *testing.T, src string) (*types.Package, types.Type) {
	t.Helper()
	fset := token.NewFileSet()
	f, err := parser.ParseFile(fset, "p.go", src, 0)
	if err != nil {
		t.Fatal(err)
	}
	pkg, err := (&types.Config{Importer: importer.Default()}).Check("example.com/app", fset, []*ast.File{f}, nil)
	if err != nil {
		t.Fatal(err)
	}

	return pkg, pkg.Scope().Lookup("T").Type()
}

// TestHookOfAGenericMethodIsNone gives Hook a method with type parameters, which reflect
// doesn't find, so that a fixture of it would have no panic to compare.
func TestHookOfAGenericMethodIsNone(t *testing.T) {
	for src, want := range map[string]string{
		"func (T) Creating() {}":        "declare it as Creating(ctx context.Context) error",
		"func (T) Creating[V any]() {}": "",
	} {
		pkg, typ := load(t, "package p\ntype T struct{ ID int }\n"+src)
		pass := &analysis.Pass{Pkg: pkg, TypesInfo: &types.Info{}}
		if got := fix.Hook(pass, &schema.Model{Type: typ, WrongHook: "Creating"}); got != want {
			t.Errorf("Hook for %s = %q, want %q", src, got, want)
		}
	}
}

// TestKeyFieldNamesOnlyAFieldOfThatColumn gives KeyField columns, one of which no usual
// name of a field has.
func TestKeyFieldNamesOnlyAFieldOfThatColumn(t *testing.T) {
	pkg, typ := load(t, "package p\ntype T struct{ ID int }")
	r := &schema.Relation{Name: "owner", Kind: schema.MorphTo, Field: types.NewField(token.NoPos, pkg, "Owner", typ, false)}
	for column, want := range map[string]string{
		"owner_type": "add the field OwnerType to T",
		"owner_id":   "add the field OwnerID to T",
		"owner__id":  "",
	} {
		if got := fix.KeyField(&schema.Model{Type: typ, Name: "T"}, r, column); got != want {
			t.Errorf("KeyField(%q) = %q, want %q", column, got, want)
		}
	}
}
