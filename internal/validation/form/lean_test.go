//go:build leanmodel

// The test holds form.go's walk to the Lean model, so it joins its
// namespace.
//
//declscope:namespace form

package form

import (
	"go/types"
	"reflect"
	"slices"
	"testing"

	"pgregory.net/rapid"

	"github.com/mpyw/laravel-go-lint/internal/leanmodel"
	"github.com/mpyw/laravel-go-lint/internal/random"
)

// formTypes numbers the types inside a form, as the Lean model's World.
type formTypes struct {
	// request is walk's.
	request bool
	// authorize is whether the World is that of authorizeWalk's model, bind that of
	// bindWalk's, and onNil that of authorizeOnNil's.
	authorize, bind, onNil bool
	types                  []types.Type
	nodes                  []map[string]any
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
	if f.onNil {
		node, _ := f.nilStruct(t)
		return node
	}
	if value := sometimesValue(t); value != nil {
		return map[string]any{"kind": "sometimes", "of": f.number(value)}
	}
	if isOpen(t) {
		return map[string]any{"kind": "open"}
	}
	if f.authorize {
		return f.authorizeNode(t)
	}
	if f.bind {
		return f.bindNode(t)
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

	// check is null, or the place of the embedded field that the walk refuses, or
	// "stops".
	var check any
	if mayRefuseEmbeds(st) {
		check = "stops"
		if p := (&walk{request: f.request}).refusedEmbed(t, st, nil); p != nil {
			check = fieldAt(st, p.embed)
		}
	}

	return map[string]any{
		"kind": "struct", "embeds": embeds, "fields": named, "twice": twice != nil, "text": readsText(t),
		"refuses": refuses, "check": check, "scalarReports": hasRules(t, nil), "scalarDoubt": mayHaveMethod(t, "Rules"),
	}
}

// fieldAt is the place of the field v in the struct st.
func fieldAt(st *types.Struct, v *types.Var) int {
	return slices.IndexFunc(slices.Collect(st.Fields()), func(f *types.Var) bool { return f == v })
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
	case found.twice:
		return "twice", []any{"twice", n}
	case found.embed != nil:
		_, fields := f.embeds(found.Type)
		return "embed", []any{"embed", n, float64(slices.Index(fields, found.embed))}
	case found.Web == nestedMethod:
		return "nested", []any{"nested", n}
	}

	return "ignored", []any{"ignored", n}
}

// nilStruct is node for authorizeOnNil's model, which goes to structs alone. fields
// are those that the node gives as its embeds.
func (f *formTypes) nilStruct(t types.Type) (node map[string]any, fields []*types.Var) {
	var pointer any
	if method, own := methodNamed(t, "Authorize"); own {
		receiver := method.Signature().Recv().Type()
		pointer = deref(receiver) != receiver
	}
	embeds := []any{}
	st := t.Underlying().(*types.Struct)
	for i := range st.NumFields() {
		v := st.Field(i)
		inner := deref(v.Type())
		var embed any
		switch {
		case runsInterface(v):
		case !walksEmbed(v, st.Tag(i)):
			continue
		case inner == v.Type():
			embed = f.number(inner)
		case !holdsAuthorize(inner, nil):
			continue
		default:
			embed = []int{f.number(inner)}
		}
		embeds, fields = append(embeds, embed), append(fields, v)
	}

	return map[string]any{"own": pointer, "embeds": embeds}, fields
}

// bindNode is node for bindWalk's model.
func (f *formTypes) bindNode(t types.Type) map[string]any {
	if readsText(t) {
		return map[string]any{"kind": "leaf"}
	}
	if _, ok := t.Underlying().(*types.Struct); ok {
		named := [][2]any{}
		fields, _ := inputFields(t)
		for _, field := range fields {
			tag := "unknown"
			switch reflect.StructTag(field.tag).Get("transform") {
			case "":
				tag = "absent"
			case "lowercase", "uppercase":
				tag = "casing"
			}
			named = append(named, [2]any{f.number(field.v.Type()), tag})
		}
		return map[string]any{"kind": "struct", "fields": named}
	}
	if elem := element(t); elem != nil {
		kind := "list"
		if _, ok := t.Underlying().(*types.Pointer); ok {
			kind = "pointer"
		}
		return map[string]any{"kind": kind, "of": f.number(elem)}
	}
	kind := "leaf"
	if b, ok := t.Underlying().(*types.Basic); ok && b.Kind() == types.String {
		kind = "text"
	} else if words, _ := unbound(t); words != "" {
		kind = "refused"
	}

	return map[string]any{"kind": kind}
}

// bindEnd is end for bindWalk's model. The words of a problem in a field name the
// field, the struct, and last the type.
func (f *formTypes) bindEnd(found *Problem) (kind string, end any) {
	n := float64(f.number(found.Type))
	if len(found.args) == 1 {
		return "refused", []any{"refused", n}
	}
	fields, _ := inputFields(found.Type)
	at := float64(slices.IndexFunc(fields, func(field inputField) bool { return field.name == found.args[0] }))
	switch found.Web {
	case unknownTransform:
		return "unknown", []any{"unknown", n, at}
	case misplacedTransform:
		return "misplaced", []any{"misplaced", n, at}
	}

	return "refused", []any{"refused", n, at, float64(f.number(found.args[2].(types.Type)))}
}

// end is what the Lean model says of a walk that ended with found: a number, or
// a list. Numbers come back from JSON as float64.
func (f *formTypes) end(found *Problem) (kind string, end any) {
	n := float64(f.number(found.Type))
	switch {
	case found.Rules != nil:
		return "refused", []any{n}
	case found.twice:
		return "twice", []any{"twice", n}
	case found.name != "":
		fields, _ := inputFields(found.Type)
		at := slices.IndexFunc(fields, func(field inputField) bool { return field.name == found.name })
		return "syntax", []any{"syntax", n, float64(at)}
	case found.format == textRules:
		return "scalar", []any{"scalar", n}
	case found.format != "":
		return "embed", []any{"embed", n, float64(fieldAt(found.Type.Underlying().(*types.Struct), found.embed))}
	}

	return "found", n
}

// compareWalks gives the type of each form of generated packages to walk, which
// tells ended how a walk of it ends, and the Lean model's request for that walk.
// The model must end the same. compareWalks counts the kinds of ends, and fails
// when one is rare.
func compareWalks(t *testing.T, walk func(root types.Type, ended func(kind string, end any, request map[string]any)), kinds ...string) {
	t.Helper()
	const seeds = 20
	counts := map[string]int{}
	model, imports := leanmodel.Start(t), genImports(t)
	packages := rapid.Custom(func(t *rapid.T) genPackage { return genFormsOf(random.From(t), counts) })
	random.Check(t, seeds*genPackages, func(t *rapid.T) {
		p := packages.Draw(t, "package")
		for i, root := range p.types(t, imports) {
			walk(root, func(kind string, end any, request map[string]any) {
				counts[kind]++
				request["steps"] = 1000000
				var got any
				model.Ask(t, request, &got)
				if !reflect.DeepEqual(got, end) {
					t.Errorf("the walk of %s ends with %v, but the Lean model's with %v, on %v", p.forms[i].name, end, got, request)
				}
			})
		}
	})
	genFloor(t, seeds, counts, kinds...)
}

// TestWalkAgreesWithLean holds the walk to the Lean model's,
// Validation.Walk.analyze, on generated forms: the same end, on the same
// Sometimes, struct, or field. What the walk reads of a struct, such as its fields, comes from
// form.go on both sides. TestWalkAgreesWithTheFramework holds that to the
// framework. It type-checks the framework, and runs none of it.
func TestWalkAgreesWithLean(t *testing.T) {
	// A binding call is stopped only by a type parameter.
	compareWalks(t, func(root types.Type, ended func(string, any, map[string]any)) {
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
			ended(kind, end, map[string]any{"fn": "formWalk", "types": f.nodes, "schema": w.schema, "given": w.given})
		}
	}, "clean", "found", "other",
		"schema clean", "schema found", "schema refused", "schema twice", "schema syntax", "schema embed", "schema scalar", "schema other",
		"misplaced", "embedded Sometimes", "embedded Ruled", "embedded twice", "refused Rules", "Rules of a request",
		"embedded hidden", "text field")
}

// TestAuthorizeWalkAgreesWithLean holds authorizeWalk to the Lean model's,
// Validation.Authorize.analyze, as TestWalkAgreesWithLean does walk.
func TestAuthorizeWalkAgreesWithLean(t *testing.T) {
	compareWalks(t, func(root types.Type, ended func(string, any, map[string]any)) {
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
		ended("authorize "+kind, end, map[string]any{"fn": "authorizeWalk", "types": f.nodes})
	}, "authorize clean", "authorize twice", "authorize ignored", "authorize nested", "authorize embed", "authorize other")
}

// TestAuthorizeOnNilAgreesWithLean holds authorizeOnNil to the Lean model's,
// Validation.Nil.analyze, as TestWalkAgreesWithLean does walk, on a new form and on
// one whose pointers may be set.
func TestAuthorizeOnNilAgreesWithLean(t *testing.T) {
	compareWalks(t, func(root types.Type, ended func(string, any, map[string]any)) {
		for _, fresh := range []bool{true, false} {
			f := formTypes{onNil: true}
			f.number(root)
			kind := "clean"
			found, stopped := authorizeOnNil(root, !fresh)
			if stopped {
				kind = "other"
			}
			var end any = kind
			if found != nil {
				_, fields := f.nilStruct(found.Type)
				kind, end = "found", []any{float64(f.number(found.Type)), float64(slices.Index(fields, found.embed))}
			}
			if fresh {
				kind = "fresh " + kind
			}
			ended("nil "+kind, end, map[string]any{"fn": "nilWalk", "types": f.nodes, "fresh": fresh})
		}
	}, "nil fresh clean", "nil fresh found", "nil fresh other", "nil clean", "nil other")
}

// TestBindWalkAgreesWithLean holds bindWalk to the Lean model's,
// Validation.Bind.analyze, as TestWalkAgreesWithLean does walk. It walks each form,
// and the type of each of its fields as a form of its own.
func TestBindWalkAgreesWithLean(t *testing.T) {
	compareWalks(t, func(form types.Type, ended func(string, any, map[string]any)) {
		roots := []types.Type{form}
		for field := range form.Underlying().(*types.Struct).Fields() {
			roots = append(roots, field.Type())
		}
		for _, root := range roots {
			f := formTypes{bind: true}
			f.number(root)
			var w bindWalk
			kind := "clean"
			if w.visit(root, bindField{}) {
				kind = "other"
			}
			var end any = kind
			if w.found != nil {
				kind, end = f.bindEnd(w.found)
				if len(w.found.args) == 1 {
					kind += " alone"
				}
			}
			ended("bind "+kind, end, map[string]any{"fn": "bindWalk", "types": f.nodes})
		}
	}, "bind clean", "bind refused", "bind refused alone", "bind unknown", "bind misplaced", "bind other")
}
