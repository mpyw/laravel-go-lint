//go:build leanmodel

// The test holds form.go's walk to the Lean model, so it joins its
// namespace.
//
//declscope:namespace form

package form

import (
	"encoding/json"
	"go/types"
	"reflect"
	"slices"
	"testing"

	"github.com/mpyw/laravel-go-lint/internal/leanmodel"
)

// formTypes numbers the types inside a form, as the Lean model's World.
type formTypes struct {
	// request is walk's.
	request bool
	types   []types.Type
	nodes   []map[string]any
}

// number is t's number. It reads what t holds the first time.
func (f *formTypes) number(t types.Type) int {
	if i := slices.IndexFunc(f.types, func(u types.Type) bool { return types.Identical(t, u) }); i >= 0 {
		return i
	}
	i := len(f.types)
	f.types, f.nodes = append(f.types, t), append(f.nodes, nil)
	f.nodes[i] = f.node(t)

	return i
}

func (f *formTypes) node(t types.Type) map[string]any {
	if value := sometimesValue(t); value != nil {
		return map[string]any{"kind": "sometimes", "of": f.number(value)}
	}
	if isOpen(t) {
		return map[string]any{"kind": "open"}
	}
	st, ok := t.Underlying().(*types.Struct)
	if !ok {
		if elem := element(t); elem != nil {
			return map[string]any{"kind": "wrap", "of": f.number(elem)}
		}
		return map[string]any{"kind": "leaf"}
	}
	embeds, named := []int{}, []int{}
	for i := range st.NumFields() {
		if name, ok := fieldName(st.Field(i), st.Tag(i)); ok && name == "" {
			embeds = append(embeds, f.number(st.Field(i).Type()))
		}
	}
	fields, duplicate := inputFields(t)
	doubt := duplicate || mayRefuseEmbeds(st)
	for _, field := range fields {
		named = append(named, f.number(field.v.Type()))
		doubt = doubt || field.hasPathSyntax()
	}

	refuses := (&walk{request: f.request}).refusedRules(t) != nil

	return map[string]any{"kind": "struct", "embeds": embeds, "fields": named, "text": readsText(t), "refuses": refuses, "scalarDoubt": mayHaveMethod(t, "Rules"), "doubt": doubt}
}

// TestWalkAgreesWithLean holds the walk to the Lean model's,
// Validation.Walk.analyze, on generated forms: the same end, on the same
// Sometimes or struct. What the walk reads of a struct, such as its fields, comes from
// form.go on both sides. TestWalkAgreesWithTheFramework holds that to the
// framework. It type-checks the framework, and runs none of it.
func TestWalkAgreesWithLean(t *testing.T) {
	counts := map[string]int{}
	var requests []map[string]any
	var want []any
	for seed := range uint64(20) {
		g := genSeed(seed, counts)
		forms := g.write()
		for _, root := range genModule(t, t.TempDir(), g, forms, "") {
			for _, w := range []walk{{}, {schema: true}, {schema: true, given: true}, {schema: true, request: true}} {
				f := formTypes{request: w.request}
				f.number(root)
				kind := "clean"
				if w.visit(root, false, nil, nil) {
					kind = "other"
				}
				var end any = kind
				if w.found != nil {
					// Numbers come back from JSON as float64.
					n := float64(f.number(w.found.Type))
					kind, end = "found", n
					if w.found.Rules != nil {
						kind, end = "refused", []any{n}
					}
				}
				if w.schema {
					kind = "schema " + kind
				}
				counts[kind]++
				want = append(want, end)
				requests = append(requests, map[string]any{"fn": "formWalk", "types": f.nodes, "schema": w.schema, "given": w.given, "steps": 1000000})
			}
		}
	}
	for i, answer := range leanmodel.Ask(t, requests) {
		var got any
		if err := json.Unmarshal(answer, &got); err != nil {
			t.Fatal(err)
		}
		if !reflect.DeepEqual(got, want[i]) {
			t.Errorf("the walk ends with %v, but the Lean model's with %v, on %v", want[i], got, requests[i])
		}
	}
	// A binding call is stopped only by a type parameter.
	genFloor(t, 20, counts, "clean", "found", "other", "schema clean", "schema found", "schema refused", "schema other",
		"misplaced", "embedded Sometimes", "embedded Ruled", "embedded twice", "refused Rules", "Rules of a request")
}
