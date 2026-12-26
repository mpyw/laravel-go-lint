// The test reads the hints of the problems that the walks find, so it joins their
// namespace.
//
//declscope:namespace form

package form

import (
	"go/token"
	"go/types"
	"testing"

	"golang.org/x/tools/go/analysis"
)

// TestNoHintAsksToEditAnotherModule gives six forms of example.org a problem whose hint
// changes a field. No fixture has one: no module that they import declares such a form.
func TestNoHintAsksToEditAnotherModule(t *testing.T) {
	declare := func(path, name string, underlying types.Type) *types.Named {
		pkg := types.NewPackage(path, "p")

		return types.NewNamed(types.NewTypeName(token.NoPos, pkg, name, nil), underlying, nil)
	}
	method := func(name string) *types.Func {
		request := types.NewPointer(declare(webPath, "Request", types.NewStruct(nil, nil)))
		sig := types.NewSignatureType(nil, nil, nil, types.NewTuple(types.NewParam(token.NoPos, nil, "", request)), types.NewTuple(types.NewParam(token.NoPos, nil, "", errorType)), false)

		return types.NewFunc(token.NoPos, nil, name, sig)
	}
	const path = "example.org/forms"
	pkg := types.NewPackage(path, "p")
	form := func(fieldType types.Type, name string, embedded bool) types.Type {
		return declare(path, "Form", types.NewStruct([]*types.Var{types.NewField(token.NoPos, pkg, name, fieldType, embedded)}, nil))
	}
	file := declare(validationPath, "File", types.NewInterfaceType([]*types.Func{method("Size")}, nil).Complete())
	scopes := declare(path, "Scopes", types.NewSlice(types.Typ[types.String]))
	scopes.AddMethod(types.NewFunc(token.NoPos, pkg, "Authorize", types.NewSignatureType(types.NewParam(token.NoPos, pkg, "", scopes), nil, nil, method("").Signature().Params(), method("").Signature().Results(), false)))
	note := declare(path, "Note", types.NewStruct(nil, nil))
	note.AddMethod(types.NewFunc(token.NoPos, pkg, "Authorize", types.NewSignatureType(types.NewParam(token.NoPos, pkg, "", note), nil, nil, method("").Signature().Params(), method("").Signature().Results(), false)))
	rules := func(t *types.Named) *types.Named {
		result := types.NewTuple(types.NewParam(token.NoPos, nil, "", declare(validationPath, "Rules", types.NewStruct(nil, nil))))
		t.AddMethod(types.NewFunc(token.NoPos, pkg, "Rules", types.NewSignatureType(types.NewParam(token.NoPos, pkg, "", t), nil, nil, nil, result, false)))

		return t
	}
	labels := rules(declare(path, "Labels", types.NewSlice(types.Typ[types.String])))
	stamps := rules(declare(path, "stamps", types.NewStruct(nil, nil)))
	code := rules(declare(path, "Code", types.NewStruct(nil, nil)))
	code.AddMethod(types.NewFunc(token.NoPos, pkg, "UnmarshalText", types.NewSignatureType(types.NewParam(token.NoPos, pkg, "", code), nil, nil, textUnmarshaler.Method(0).Signature().Params(), textUnmarshaler.Method(0).Signature().Results(), false)))
	for _, tt := range []struct {
		form types.Type
		want string
	}{
		{form(file, "Photo", false), "for an upload, use *web.Upload"},
		{form(scopes, "Scopes", true), "make that call, since nothing else runs it, and write the field as Scopes p.Scopes"},
		{form(note, "Note", false), "calling it isn't enough: also give the field Note a type without an Authorize method"},
		{form(labels, "Labels", true), "defining it isn't enough: also write the field as Labels p.Labels"},
		{form(stamps, "stamps", true), "calling it isn't enough: export the type"},
		{form(code, "Code", false), "also give the field Code a type without a Rules method"},
	} {
		found := Requested(tt.form, false, true)
		if found == nil {
			t.Fatalf("%v has no problem", tt.form)
		}
		for module, want := range map[string]string{"example.org": tt.want, "example.com": ""} {
			pass := &analysis.Pass{Pkg: types.NewPackage(module+"/app", "app"), Module: &analysis.Module{Path: module}}
			if got := found.Hint(pass); got != want {
				t.Errorf("in the module %s, the hint for %q is %q, not %q", module, found.Words(), got, want)
			}
		}
	}
}
