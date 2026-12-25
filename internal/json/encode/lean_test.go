//go:build leanmodel

// The test holds encode.go's walk to the Lean model, so it joins its namespace.
//
//declscope:namespace encode

package encode

import (
	"encoding/json"
	"go/types"
	"slices"
	"testing"

	"pgregory.net/rapid"

	"github.com/mpyw/laravel-go-lint/internal/leanmodel"
	"github.com/mpyw/laravel-go-lint/internal/random"
)

// encodeWorld numbers the types inside a type, as the Lean model's World.
type encodeWorld struct {
	types []types.Type
	nodes []map[string]any
	// paths are those of a struct's fields, in the struct.
	paths [][]string
	// refused are the Failures of the types that json/v2 refuses, in the type.
	refused []*Failure
}

// number is t's number. It reads what t holds the first time.
func (w *encodeWorld) number(t types.Type) int {
	if i := slices.IndexFunc(w.types, func(u types.Type) bool { return types.Identical(t, u) }); i >= 0 {
		return i
	}
	i := len(w.types)
	w.types, w.nodes, w.paths, w.refused = append(w.types, t), append(w.nodes, nil), append(w.paths, nil), append(w.refused, nil)
	w.nodes[i] = w.node(i, t)

	return i
}

func (w *encodeWorld) node(i int, t types.Type) map[string]any {
	kind := func(kind string) map[string]any { return map[string]any{"kind": kind} }
	if has(t, marshalMethods) {
		return kind("own")
	}
	if isDuration(t) || hasNoForm(t) {
		w.refused[i] = &Failure{typ: t}
		return kind("refused")
	}
	switch u := t.Underlying().(type) {
	case *types.Interface:
		return kind("open")
	case *types.Pointer:
		return map[string]any{"kind": "wraps", "of": w.number(u.Elem())}
	case *types.Slice:
		return map[string]any{"kind": "wraps", "of": w.number(u.Elem())}
	case *types.Map:
		return map[string]any{"kind": "wraps", "of": w.number(u.Elem())}
	case *types.Array:
		return map[string]any{"kind": "array", "len": u.Len(), "of": w.number(u.Elem())}
	case *types.Struct:
		read, refused := fieldsOf(t, "")
		if refused != nil {
			w.refused[i] = refused
			return kind("refused")
		}
		if read == nil && u.NumFields() > 0 {
			return kind("open")
		}
		fields := [][2]any{}
		for _, f := range read {
			w.paths[i] = append(w.paths[i], f.path)
			of := w.number(f.typ)
			if f.misquoted {
				// The model has a refused type in its place.
				of = len(w.types)
				w.types, w.nodes, w.paths = append(w.types, types.Typ[types.Invalid]), append(w.nodes, kind("refused")), append(w.paths, nil)
				w.refused = append(w.refused, &Failure{typ: f.typ, reason: "invalid use of `string` tag option"})
			}
			fields = append(fields, [2]any{of, f.optional})
		}
		return map[string]any{"kind": "struct", "fields": fields}
	}

	return kind("leaf")
}

// failure is the Failure at the end of a way into the type of number 0.
func (w *encodeWorld) failure(way []int) *Failure {
	at, path := 0, ""
	join := func(name string) {
		if path != "" && name != "" {
			path += "."
		}
		path += name
	}
	for _, step := range way[:len(way)-1] {
		if of, ok := w.nodes[at]["of"]; ok {
			path += "[0]"
			at = of.(int)
			continue
		}
		join(w.paths[at][step])
		at = w.nodes[at]["fields"].([][2]any)[step][0].(int)
	}
	end := *w.refused[at]
	join(end.path)
	end.path = path

	return &end
}

// TestFindAgreesWithLean holds Find to the Lean model's, Json.Encode.find, on the
// types of testdata and on generated ones: the same path, type, and reason.
func TestFindAgreesWithLean(t *testing.T) {
	counts := map[string]int{}
	model, imports := leanmodel.Start(t), encodeImports(t)
	compare := func(t rapid.TB, p shapesPackage) {
		for i, root := range p.types {
			w := &encodeWorld{}
			w.number(root)
			var answer json.RawMessage
			model.Ask(t, map[string]any{"fn": "encodeFind", "types": w.nodes, "steps": 1000}, &answer)
			var way []int
			var want *Failure
			kind := "clean"
			if string(answer) != `"clean"` {
				if err := json.Unmarshal(answer, &way); err != nil {
					t.Fatalf("the Lean model's walk of %s ends with %s", p.names[i], answer)
				}
				want = w.failure(way)
				kind = "found"
				if len(way) > 1 {
					kind = "found inside"
				}
			}
			counts[kind]++
			got := Find(root)
			if (got == nil) != (want == nil) || got != nil && (got.path != want.path || got.reason != want.reason || !types.Identical(got.typ, want.typ)) {
				t.Errorf("Find gives %+v for %s, but the Lean model %+v", got, p.names[i], want)
			}
		}
	}
	compare(t, shapes(t, imports, ""))
	if t.Failed() {
		return
	}
	packages := rapid.Custom(func(r *rapid.T) shapesPackage { return shapes(t, imports, encodeTypes(random.From(r))) })
	random.Check(t, 10*generatedPackages, func(t *rapid.T) { compare(t, packages.Draw(t, "package")) })
	t.Logf("outcomes: %v", counts)
	for _, kind := range []string{"clean", "found", "found inside"} {
		if counts[kind] < 100 {
			t.Errorf("only %d walks end as %s: %v", counts[kind], kind, counts)
		}
	}
}
