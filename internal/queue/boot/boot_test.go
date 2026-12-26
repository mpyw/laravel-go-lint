package boot

import (
	"go/token"
	"go/types"
	"slices"
	"testing"

	"golang.org/x/tools/go/analysis"
)

// A driver keeps only the facts that an analyzer lists.
func TestAnalyzerListsItsFact(t *testing.T) {
	fact := new(Fact)
	fact.AFact()
	if !slices.ContainsFunc(Analyzer.FactTypes, func(f analysis.Fact) bool { _, ok := f.(*Fact); return ok }) {
		t.Errorf("the analyzer lists the facts %v, without its own", Analyzer.FactTypes)
	}
}

// TestAPointerIsTheFixForATypeOfAnotherModule gives unfound types that the user can't edit,
// whose one method has a pointer receiver. A callback is given to a batch or a chain, and only
// a job is dispatched. No type that the fixtures can import has such a method.
func TestAPointerIsTheFixForATypeOfAnotherModule(t *testing.T) {
	std := types.NewPackage("context", "context")
	ctx := types.NewNamed(types.NewTypeName(token.NoPos, std, "Context", nil), types.NewInterfaceType(nil, nil), nil)
	takes := types.NewTuple(types.NewParam(token.NoPos, std, "", ctx))
	gives := types.NewTuple(types.NewParam(token.NoPos, nil, "", types.Universe.Lookup("error").Type()))
	pass := &analysis.Pass{Pkg: types.NewPackage("example.com/app", "app")}
	for method, want := range map[string]string{
		"Handle": "its Handle method has a pointer receiver: list and dispatch a pointer",
		"Then":   "its Then method has a pointer receiver: list a pointer, and give one to the batch or the chain",
	} {
		pkg := types.NewPackage("example.org/jobs", "jobs")
		named := types.NewNamed(types.NewTypeName(token.NoPos, pkg, "Job", nil), types.NewStruct(nil, nil), nil)
		receiver := types.NewParam(token.NoPos, pkg, "", types.NewPointer(named))
		named.AddMethod(types.NewFunc(token.NoPos, pkg, method, types.NewSignatureType(receiver, nil, nil, takes, gives, false)))
		if got := unfound(pass, named); got != want {
			t.Errorf("unfound gives %q for a %s method, not %q", got, method, want)
		}
	}
}
