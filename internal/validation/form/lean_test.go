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
	// authorize is whether the World is that of authorizeWalk's model.
	authorize bool
	types     []types.Type
	nodes     []map[string]any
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
	if f.authorize {
		return f.authorizeNode(t)
	}
	st, ok := t.Underlying().(*types.Struct)
	if !ok {
		if elem := element(t); elem != nil {
			return map[string]any{"kind": "wrap", "of": f.number(elem)}
		}
		return map[string]any{"kind": "leaf"}
	}
	embeds, named := []int{}, [][2]any{}
	for i := range st.NumFields() {
		if name, ok := fieldName(st.Field(i), st.Tag(i)); ok && name == "" {
			embeds = append(embeds, f.number(st.Field(i).Type()))
		}
	}
	fields, twice := inputFields(t)
	for _, field := range fields {
		named = append(named, [2]any{f.number(field.v.Type()), field.hasPathSyntax()})
	}

	refuses := (&walk{request: f.request}).refusedRules(t) != nil

	return map[string]any{
		"kind": "struct", "embeds": embeds, "fields": named, "twice": twice != nil, "text": readsText(t),
		"refuses": refuses, "scalarDoubt": mayHaveMethod(t, "Rules"), "doubt": mayRefuseEmbeds(st),
	}
}

// authorizeNode is node for authorizeWalk's model.
func (f *formTypes) authorizeNode(t types.Type) map[string]any {
	if _, ok := t.Underlying().(*types.Struct); !ok {
		elem := element(t)
		if elem == nil {
			return map[string]any{"kind": "leaf"}
		}
		kind := "list"
		if _, ok := t.Underlying().(*types.Pointer); ok {
			kind = "pointer"
		}
		return map[string]any{"kind": kind, "of": f.number(elem)}
	}
	var right any
	if method, own := methodNamed(t, "Authorize"); method != nil && (own || !runsAuthorize(t, nil)) {
		right = authorizes(method)
	}
	embeds, _ := f.embeds(t)
	named := []int{}
	fields, twice := inputFields(t)
	for _, field := range fields {
		named = append(named, f.number(field.v.Type()))
	}

	return map[string]any{"kind": "struct", "twice": twice != nil, "method": right, "embeds": embeds, "fields": named}
}

// embeds are the embedded fields of the struct type t that authorizeWalk goes to
// or asks about, as the Lean model has them: a number, whether an interface's
// method is right, or nil.
func (f *formTypes) embeds(t types.Type) (embeds []any, fields []*types.Var) {
	embeds = []any{}
	st := t.Underlying().(*types.Struct)
	for i := range st.NumFields() {
		v := st.Field(i)
		inner := deref(v.Type())
		_, isStruct := inner.Underlying().(*types.Struct)
		method, _ := methodNamed(inner, "Authorize")
		var embed any
		switch {
		case !v.Embedded():
			continue
		case walksEmbed(v, st.Tag(i)):
			embed = f.number(v.Type())
		case isStruct && (v.Exported() || !holdsAuthorize(inner, nil)), !isStruct && method == nil:
			continue
		case v.Exported() && types.IsInterface(inner):
			embed = authorizes(method)
		}
		embeds, fields = append(embeds, embed), append(fields, v)
	}

	return embeds, fields
}

// authorizeEnd is end for authorizeWalk's model.
func (f *formTypes) authorizeEnd(found *Problem) (kind string, end any) {
	n := float64(f.number(found.Type))
	switch {
	case found.Twice:
		return "twice", []any{"twice", n}
	case found.embed != nil:
		_, fields := f.embeds(found.Type)
		return "embed", []any{"embed", n, float64(slices.Index(fields, found.embed))}
	case found.Authorize == nestedMethod:
		return "nested", []any{"nested", n}
	}

	return "ignored", []any{"ignored", n}
}

// end is what the Lean model says of a walk that ended with found: a number, or
// a list. Numbers come back from JSON as float64.
func (f *formTypes) end(found *Problem) (kind string, end any) {
	n := float64(f.number(found.Type))
	switch {
	case found.Rules != nil:
		return "refused", []any{n}
	case found.Twice:
		return "twice", []any{"twice", n}
	case found.Name != "":
		fields, _ := inputFields(found.Type)
		at := slices.IndexFunc(fields, func(field inputField) bool { return field.name == found.Name })
		return "syntax", []any{"syntax", n, float64(at)}
	}

	return "found", n
}

// compareWalks asks the Lean model how each walk ends, and want is how it does.
func compareWalks(t *testing.T, requests []map[string]any, want []any) {
	t.Helper()
	for i, answer := range leanmodel.Ask(t, requests) {
		var got any
		if err := json.Unmarshal(answer, &got); err != nil {
			t.Fatal(err)
		}
		if !reflect.DeepEqual(got, want[i]) {
			t.Errorf("the walk ends with %v, but the Lean model's with %v, on %v", want[i], got, requests[i])
		}
	}
}

// TestWalkAgreesWithLean holds the walk to the Lean model's,
// Validation.Walk.analyze, on generated forms: the same end, on the same
// Sometimes, struct, or field. What the walk reads of a struct, such as its fields, comes from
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
					kind, end = f.end(w.found)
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
	compareWalks(t, requests, want)
	// A binding call is stopped only by a type parameter.
	genFloor(t, 20, counts, "clean", "found", "other",
		"schema clean", "schema found", "schema refused", "schema twice", "schema syntax", "schema other",
		"misplaced", "embedded Sometimes", "embedded Ruled", "embedded twice", "refused Rules", "Rules of a request")
}

// TestAuthorizeWalkAgreesWithLean holds authorizeWalk to the Lean model's,
// Validation.Authorize.analyze, as TestWalkAgreesWithLean does walk.
func TestAuthorizeWalkAgreesWithLean(t *testing.T) {
	counts := map[string]int{}
	var requests []map[string]any
	var want []any
	for seed := range uint64(20) {
		g := genSeed(seed, counts)
		forms := g.write()
		for _, root := range genModule(t, t.TempDir(), g, forms, "") {
			f := formTypes{authorize: true}
			f.number(root)
			var w authorizeWalk
			kind := "clean"
			if w.visit(root, nil, authorizeAt{}) {
				kind = "other"
			}
			var end any = kind
			if w.found != nil {
				kind, end = f.authorizeEnd(w.found)
			}
			counts["authorize "+kind]++
			want = append(want, end)
			requests = append(requests, map[string]any{"fn": "authorizeWalk", "types": f.nodes, "steps": 1000000})
		}
	}
	compareWalks(t, requests, want)
	genFloor(t, 20, counts, "authorize clean", "authorize twice", "authorize ignored", "authorize nested", "authorize embed", "authorize other")
}
