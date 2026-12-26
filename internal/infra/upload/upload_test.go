package upload

import (
	"go/token"
	"go/types"
	"testing"

	"golang.org/x/tools/go/analysis"
)

// TestAFormWithoutAFactMayLookAnythingUp gives lookUp a form of a package that
// Forms didn't read. A driver reads every package, so no fixture has one.
func TestAFormWithoutAFactMayLookAnythingUp(t *testing.T) {
	web := types.NewPackage("go.laravel.com/web", "web")
	upload := types.NewNamed(types.NewTypeName(token.NoPos, web, "Upload", nil), types.NewStruct(nil, nil), nil)
	pkg := types.NewPackage("example.com/lib", "lib")
	for name, want := range map[string]bool{"Upload": true, "string": false} {
		var held types.Type = types.Typ[types.String]
		if want {
			held = types.NewPointer(upload)
		}
		field := types.NewField(token.NoPos, pkg, "Avatar", held, false)
		form := types.NewNamed(types.NewTypeName(token.NoPos, pkg, "Form", nil), types.NewStruct([]*types.Var{field}, nil), nil)
		recv := types.NewParam(token.NoPos, pkg, "f", types.NewPointer(form))
		form.AddMethod(types.NewFunc(token.NoPos, pkg, "Rules", types.NewSignatureType(recv, nil, nil, nil, nil, false)))
		if got := (&forms{}).lookUp(form, []*types.Var{field}); got != want {
			t.Errorf("a form with a field of %s: %t, want %t", name, got, want)
		}
	}
	// A driver takes only a type with this method as a fact.
	var fact analysis.Fact = &Looked{}
	fact.AFact()
}

// TestATypeThatLeadsToItselfEnds asks a type with many ways back to itself,
// whose ways can't all be followed.
func TestATypeThatLeadsToItselfEnds(t *testing.T) {
	pkg := types.NewPackage("example.com/app", "app")
	node := types.NewNamed(types.NewTypeName(token.NoPos, pkg, "Node", nil), nil, nil)
	var fields []*types.Var
	for _, name := range "ABCDEFGHIJKLMNOPQRST" {
		fields = append(fields, types.NewField(token.NoPos, pkg, string(name), types.NewPointer(node), false))
	}
	node.SetUnderlying(types.NewStruct(fields, nil))
	if holds(node, true) {
		t.Error("the type holds no upload")
	}
}
