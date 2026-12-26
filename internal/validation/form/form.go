// Package form reads the types that go.laravel.com binds input to and
// validates. It mirrors, over go/types, how the framework walks a form's
// type with reflection before it reads any input.
//
// Four of the framework's walks refuse a form's type. A call of web.Request
// walks with dot.CheckSometimes, which refuses a misplaced validation.Sometimes,
// and with checkBindSchema, which refuses a type that input can't bind to and a
// wrong transform tag. One that validates walks with checkAuthorizeSchema next,
// which refuses two fields of one name and an Authorize method that it can't
// call. It then runs the form's Authorize methods, and refuses one of a pointer or
// an interface that is nil. Last it walks with checkSchema, as validation.Validate
// does. That one refuses a misplaced Sometimes and two fields of one name, and also
// a Rules method that it can't call and a name with path syntax. Line numbers are
// those of go.laravel.com v0.5.0.
//
//declscope:core
package form

import (
	"go/token"
	"go/types"
	"reflect"
	"slices"
	"strings"

	"github.com/mpyw/laravel-go-lint/internal/model/schema"
)

const (
	validationPath = "go.laravel.com/validation"
	webPath        = "go.laravel.com/web"
)

// A Problem is what the framework refuses in a form's type: a
// validation.Sometimes that isn't the type of a struct's named field, a
// struct's Rules or Authorize method that it can't call, a name that input has
// for the fields of a struct, or a field that input can't bind to.
type Problem struct {
	// Type is the instance of Sometimes, or the struct, or the type outside any
	// struct that input can't bind to.
	Type types.Type
	// Rules is the struct's method, or nil.
	Rules *types.Func
	// name is the name, or "". twice is whether two fields at one depth claim
	// it. Otherwise it has path syntax.
	name  string
	twice bool
	// Web is the format of a panic that only web.Request raises, on a field that
	// input can't bind to, or on an Authorize method of the struct or of a type
	// that it embeds, and "" for any other problem. args are what the format
	// takes. embed is the embedded field that has the method, or nil.
	Web   string
	args  []any
	embed *types.Var
	// format is that of a panic that checkSchema raises on an embedded type with
	// a Rules method, or on a struct that reads text and has one, and "" for any
	// other problem. args are what it takes, and embed is the embedded field.
	format string
	// nested is whether the struct that embeds it is inside the form, where a method of
	// its own is a problem too.
	nested bool
	// unbound is the field that input can't bind to, as it is declared, or nil.
	unbound *types.Var
	// Places are what the source declares the mistake with, the closest first,
	// or none when only the call has it. The framework doesn't name them. They
	// are the method, or the field that has the name, the last of two, then the
	// embedded structs that lead to it, and last the field whose declared type
	// has the Sometimes or the struct. A method or a field of a generic type is
	// the one declared, not an instance's.
	Places []types.Object
}

// places returns the places of a problem, given those inside the struct or the
// Sometimes, and the field that holds it, or nil.
func places(field *types.Var, inner ...types.Object) []types.Object {
	if field == nil {
		return inner
	}

	return append(inner, field.Origin())
}

// methodPlaces returns what the source declares t's method with: the method, then
// the embedded fields that give it to t, the closest to the method first, or none
// of these when t declares it itself.
func methodPlaces(t types.Type, method *types.Func) []types.Object {
	_, index, _ := types.LookupFieldOrMethod(t, true, nil, method.Name())

	return append([]types.Object{method.Origin()}, along(t, index[:len(index)-1])...)
}

// Words returns the framework's panic, without its prefix, or "" when the text
// of a type in it isn't known.
func (p *Problem) Words() string {
	switch {
	case p.Web != "":
		return schema.TypeWords(p.Web, p.args...)
	case p.format != "":
		return schema.TypeWords(p.format, p.args...)
	case p.twice:
		return schema.TypeWords("struct %s has multiple fields with JSON name %q; rename one or tag it json:\"-\"", p.Type, p.name)
	case p.name != "":
		return schema.TypeWords("JSON name %q in %s.%s contains validation path syntax; use a JSON name without dots or a literal *", p.name, p.Type, p.name)
	case p.Rules == nil:
		return schema.TypeWords("%s can only be used as a direct struct field", p.Type)
	}
	sig := p.Rules.Signature()
	if sig.Params().Len() == 0 && sig.Results().Len() == 1 {
		return schema.TypeWords("the Rules method of %s returns %s, so Laravel would ignore it: declare it as func (*%s) Rules() validation.Rules",
			p.Type, sig.Results().At(0).Type(), p.Type)
	}

	return schema.TypeWords("the Rules method of %s has signature %s, which cannot be called here: declare it as func (*%s) Rules() validation.Rules or validate through web.Request when using Rules(*web.Request) (validation.Rules, error)",
		p.Type, pointerMethod(p.Type, sig), p.Type)
}

// pointerMethod returns the type that reflect gives a method of signature sig
// that a pointer to t has, whose first parameter is the receiver.
func pointerMethod(t types.Type, sig *types.Signature) *types.Signature {
	params := []*types.Var{types.NewParam(token.NoPos, nil, "", types.NewPointer(t))}
	params = slices.AppendSeq(params, sig.Params().Variables())

	return types.NewSignatureType(nil, nil, nil, types.NewTuple(params...), sig.Results(), sig.Variadic())
}

// Validated returns the problem that checkSchema (validation/structs.go:446)
// panics on for the struct type t, or nil. It returns nil also when the walk
// stops without one, as at a type parameter. given is whether
// the call gives rules for t itself, which take the place of its own Rules
// method, so that nothing looks at that.
func Validated(t types.Type, given bool) *Problem {
	w := walk{schema: true, given: given}
	w.visit(t, false, nil, nil)

	return w.found
}

// Item mirrors elementType (validation/for.go:132): it returns the type of
// the items that rule.Each gives its rules to in a field of type t, or nil
// when it isn't known, as in an interface, or when t isn't. refused is whether
// validation.For panics, since t holds no items.
func Item(t types.Type) (item types.Type, refused bool) {
	t = unwrap(t)
	if t == nil || types.IsInterface(t) {
		return nil, false
	}
	item = element(t)

	return item, item == nil
}

// Compares mirrors isScalar (internal/dbrule/dbrule.go:67): it reports whether
// a database rule, such as rule.Exists, compares a value of a field of type t
// with a column. When it doesn't, as for a list, the rule fails without a
// query. known is false when the type doesn't tell, as an interface doesn't,
// and when t isn't known.
func Compares(t types.Type) (ok, known bool) {
	t = unwrap(t)
	if t == nil || types.IsInterface(t) {
		return false, false
	}
	if value, _ := methodNamed(t, "Value"); value != nil {
		// The framework has a value, so a method of the pointer makes it no
		// driver.Valuer. That is left unknown, as is one of another signature.
		ok = isValuer(value.Signature()) && types.NewMethodSet(t).Lookup(nil, "Value") != nil
		return ok, ok
	}
	pointer := types.NewPointer(t)
	if types.Implements(t, textMarshaler) && types.Implements(pointer, textUnmarshaler) && !types.Implements(pointer, scanner) {
		return true, true
	}
	b, ok := t.Underlying().(*types.Basic)

	return ok && b.Info()&(types.IsBoolean|types.IsInteger|types.IsFloat|types.IsString) != 0, true
}

// isValuer reports whether sig is that of driver.Valuer's Value.
func isValuer(sig *types.Signature) bool {
	return sig.Params().Len() == 0 && sig.Results().Len() == 2 &&
		isDeclared(sig.Results().At(0).Type(), "database/sql/driver", "Value") && isError(sig.Results().At(1).Type())
}

// NeverUpload reports whether the framework never gives a rule one upload as
// the value of a field of type t. It makes a list of the uploads of a field
// that Kind (validation/field.go:93) takes for a list, even of a single one
// (validation/validation.go:829). A type with a ContentType method may be a
// validation.File itself, when it is validated without its input.
func NeverUpload(t types.Type) bool {
	t = unwrap(t)
	if t == nil || mayHaveMethod(t, "ContentType") {
		return false
	}
	switch t.Underlying().(type) {
	case *types.Slice, *types.Array, *types.Map:
		return true
	}

	return false
}

// HoldsUploads reports whether a request can bind an upload to each item of a
// field of type t. It binds a list of uploads only to []*web.Upload itself
// (web/bind.go:295). A named list or an array takes the first upload for its
// value, which is no list (:390, :405), and a pointer to a list hands it on to
// decodeUploads, which refuses any value (:461). A map takes them under its keys.
func HoldsUploads(t types.Type) bool {
	if value := sometimesValue(t); value != nil {
		t = value
	}
	_, isList := types.Unalias(t).(*types.Slice)
	_, isMap := t.Underlying().(*types.Map)
	if !isList && !isMap {
		return false
	}

	return isUpload(element(t))
}

// isUpload reports whether t is *web.Upload, or nil otherwise.
func isUpload(t types.Type) bool {
	p, ok := types.Unalias(t).(*types.Pointer)

	return ok && isDeclared(p.Elem(), webPath, "Upload")
}

// IsUpload reports whether input fills a field of type t with a *web.Upload.
func IsUpload(t types.Type) bool {
	if value := sometimesValue(t); value != nil {
		t = value
	}

	return isUpload(t)
}

// ListsUploads reports whether a field of type t is a slice or an array of uploads to
// which a request can't bind a list, as []*web.Upload itself is.
func ListsUploads(t types.Type) bool {
	switch t.Underlying().(type) {
	case *types.Slice, *types.Array:
		return isUpload(element(t)) && !HoldsUploads(t)
	}

	return false
}

// StringKeyed returns the map with string keys that is like t, a map with others past
// pointers and Sometimes, and nil when t is no such map.
func StringKeyed(t types.Type) types.Type {
	m, ok := unwrap(t).Underlying().(*types.Map)
	if !ok {
		return nil
	}

	return types.NewMap(types.Typ[types.String], m.Elem())
}

// Around returns the type that the field with a misplaced Sometimes needs, with one
// Sometimes around all of it, or nil when p isn't of such a field. A type of its own that
// is around the Sometimes may have methods, so it isn't taken apart. The type is
// the one that the source declares the field with.
func (p *Problem) Around() (*types.Var, types.Type) {
	if sometimesValue(p.Type) == nil || len(p.Places) == 0 {
		return nil, nil
	}
	f := p.Places[0].(*types.Var)
	inner, found := bare(f.Type())
	whole, _ := types.Instantiate(nil, types.Unalias(p.Type).(*types.Named).Origin(), []types.Type{inner}, false)
	// One in a type with another name stays where it is.
	if !found || !f.Embedded() && types.Identical(whole, f.Type()) {
		return nil, nil
	}

	return f, whole
}

// bare returns t without the Sometimes in it, and whether it had one that no type with
// another name is around.
func bare(t types.Type) (types.Type, bool) {
	if value := sometimesValue(t); value != nil {
		inner, _ := bare(value)
		return inner, true
	}
	switch u := types.Unalias(t).(type) {
	case *types.Pointer:
		elem, found := bare(u.Elem())
		return types.NewPointer(elem), found
	case *types.Slice:
		elem, found := bare(u.Elem())
		return types.NewSlice(elem), found
	case *types.Array:
		elem, found := bare(u.Elem())
		return types.NewArray(elem, u.Len()), found
	case *types.Map:
		elem, found := bare(u.Elem())
		return types.NewMap(u.Key(), elem), found
	}

	return t, false
}

// unwrap mirrors unwrap (validation/paths.go:124): it returns the type that
// input fills in t, past pointers and Sometimes. It returns nil for nil, and
// for a type such as type P *P, which the framework never gets out of.
//
//declscope:shared // date.go and measure.go read the value of a field past pointers
func unwrap(t types.Type) types.Type {
	var seen []types.Type
	for t != nil && !contains(seen, t) {
		seen = append(seen, t)
		if value := sometimesValue(t); value != nil {
			t = value
			continue
		}
		p, ok := t.Underlying().(*types.Pointer)
		if !ok {
			return t
		}
		t = p.Elem()
	}

	return nil
}

// A walk is one run of checkSometimes (internal/dot/struct.go:214), or, when
// schema is set, of checkSchema.
type walk struct {
	schema bool
	// request is whether a call of web.Request makes the walk of checkSchema,
	// so that a Rules method may take the request.
	request bool
	// given is Validated's.
	given bool
	// declared is set for a look into the type that a generic type declares
	// a field with. A type parameter then holds nothing, and one that is a
	// map's key may be a string.
	declared bool
	// seen holds the types that the framework doesn't walk twice: structs,
	// and in checkSometimes every type but Sometimes.
	seen  []types.Type
	found *Problem
}

// visit walks t, and reports whether the walk ends there, with found set
// when the framework is known to refuse it. direct is whether t is a named
// field's type. wraps are the pointers, slices, arrays, and maps around t since
// the last struct, and field is the one that t is written in, or nil when the
// type that the call gives has t outside any field.
func (w *walk) visit(t types.Type, direct bool, wraps []types.Type, field *types.Var) bool {
	if value := sometimesValue(t); value != nil {
		if !direct {
			w.found = &Problem{Type: t, Places: places(field)}
			return true
		}
		return w.visit(value, false, wraps, field)
	}
	if isOpen(t) && !w.declared {
		return true
	}
	if st, ok := t.Underlying().(*types.Struct); ok {
		return w.visitStruct(t, st, field)
	}
	if w.schema {
		// checkSchema walks a type such as type Tree []Tree until the stack
		// overflows.
		if contains(wraps, t) {
			return true
		}
	} else {
		if contains(w.seen, t) {
			return false
		}
		w.seen = append(w.seen, t)
	}
	elem := element(t)
	if elem == nil {
		return false
	}

	return w.visit(elem, false, append(slices.Clip(wraps), t), field)
}

func (w *walk) visitStruct(t types.Type, st *types.Struct, field *types.Var) bool {
	// checkSchema takes a type that reads text as a scalar, unless it is the
	// form itself, which is the first struct.
	if w.schema && len(w.seen) > 0 && readsText(t) {
		if hasRules(t, nil) {
			w.found = &Problem{Type: t, format: textRules, args: []any{t}, Places: places(field)}
			return true
		}

		return mayHaveMethod(t, "Rules")
	}
	if w.schema && (len(w.seen) > 0 || !w.given) {
		if rules := w.refusedRules(t); rules != nil {
			w.found = &Problem{Type: t, Rules: rules}
			// One that web.Request calls is right. The call that gives the form
			// to validation.Validate is the mistake.
			if !(&walk{request: true}).calls(rules.Signature()) {
				w.found.Places = places(field, methodPlaces(t, rules)...)
			}

			return true
		}
	}
	if contains(w.seen, t) {
		return false
	}
	w.seen = append(w.seen, t)
	fields, twice := inputFields(t)
	if twice != nil && w.schema {
		w.found = &Problem{Type: t, name: twice.name, twice: true, Places: places(field, twice.places(t)...)}
		return true
	}
	if w.schema && mayRefuseEmbeds(st) {
		w.found = w.refusedEmbed(t, st, field)
		return true
	}
	for i := range st.NumFields() {
		f := st.Field(i)
		if name, ok := fieldName(f, st.Tag(i)); ok && name == "" && w.visit(f.Type(), false, nil, w.holder(f, false, field)) {
			return true
		}
	}
	for _, f := range fields {
		if w.schema && f.hasPathSyntax() {
			w.found = &Problem{Type: t, name: f.name, Places: places(field, along(t, f.index)...)}
			return true
		}
		if w.visit(f.v.Type(), true, nil, w.holder(f.v, true, field)) {
			return true
		}
	}

	return false
}

// holder returns the field that a problem inside f's type is written in: f,
// or outer, the field around f's struct, when a type argument of the struct
// gives it, as in Page[validation.Sometimes[string]], whose field is declared
// as Items []T. It is f's when f's type as it is declared has a problem,
// whatever the type parameters stand for.
func (w *walk) holder(f *types.Var, direct bool, outer *types.Var) *types.Var {
	if w.declared || f.Origin() == f {
		return f
	}
	d := walk{schema: w.schema, request: w.request, declared: true}
	d.visit(f.Origin().Type(), direct, nil, nil)
	if d.found != nil {
		return f
	}

	return outer
}

// isOpen reports whether t is a type parameter, which any type may be, or a
// map whose key is one, which the framework walks into when it is a string.
func isOpen(t types.Type) bool {
	if m, ok := t.Underlying().(*types.Map); ok {
		t = m.Key()
	}
	_, ok := types.Unalias(t).(*types.TypeParam)

	return ok
}

// element returns the type that the framework walks to from a pointer, a
// slice, an array, or a map with string keys, or nil for any other type. A
// map whose key is a type parameter counts, since the key may be a string.
func element(t types.Type) types.Type {
	switch u := t.Underlying().(type) {
	case *types.Pointer:
		return u.Elem()
	case *types.Slice:
		return u.Elem()
	case *types.Array:
		return u.Elem()
	case *types.Map:
		if key, ok := u.Key().Underlying().(*types.Basic); isOpen(u) || ok && key.Kind() == types.String {
			return u.Elem()
		}
	}

	return nil
}

// sometimesValue mirrors dot.Sometimes (internal/dot/struct.go:194): it
// returns T when t is validation.Sometimes[T], and nil otherwise.
func sometimesValue(t types.Type) types.Type {
	n, ok := types.Unalias(t).(*types.Named)
	if !ok || !isDeclared(n, validationPath, "Sometimes") {
		return nil
	}

	return n.TypeArgs().At(0)
}

// isDeclared reports whether t is the type of the package at path called name.
//
//declscope:shared // date.go and measure.go tell the types of dates and numbers with it
func isDeclared(t types.Type, path, name string) bool {
	n, ok := types.Unalias(t).(*types.Named)

	return ok && n.Obj().Name() == name && n.Obj().Pkg().Path() == path
}

// An inputField is a struct field that input names.
type inputField struct {
	name string
	v    *types.Var
	tag  string
	// index leads to the field from the struct, through the embedded structs
	// that hold it, as reflect's does. pointer is whether one of those is
	// embedded by a pointer.
	index   []int
	pointer bool
}

// hasPathSyntax mirrors hasPathSyntax (validation/for.go:219), of a name that
// checkSchema refuses.
func (f inputField) hasPathSyntax() bool {
	return strings.Contains(f.name, ".") || f.name == "*"
}

// A twiceNamed is a name that two fields of a struct claim at one depth. first
// and last lead to the first and the last of them, as an inputField's index does.
type twiceNamed struct {
	name        string
	first, last []int
}

// places returns the field of the struct type t where the way to the last
// field leaves the way to the first, which is that field itself unless an
// embedded struct holds it, and then the embedded structs around both.
func (n twiceNamed) places(t types.Type) []types.Object {
	depth := 0
	for n.first[depth] == n.last[depth] {
		depth++
	}

	return along(t, n.last[:depth+1])
}

// along returns the fields that index leads through from the struct type t,
// the last first.
func along(t types.Type, index []int) []types.Object {
	var way []types.Object
	for _, i := range index {
		f := deref(t).Underlying().(*types.Struct).Field(i)
		way = append(way, f.Origin())
		t = f.Type()
	}
	slices.Reverse(way)

	return way
}

// lastWay returns the one of ways whose fields are declared last. A way that is
// nil comes before all others.
func lastWay(ways ...[]int) []int {
	return slices.MaxFunc(ways, slices.Compare)
}

// inputFields mirrors dot.Fields and dot.DuplicateName
// (internal/dot/struct.go:97): the fields of the struct type t that input
// names, those of its embedded structs included, and the first name that two
// fields at one depth claim, or nil. All such fields are left out.
func inputFields(t types.Type) (fields []inputField, twice *twiceNamed) {
	type embedded struct {
		t types.Type
		// index leads to the struct, and so does again, the last way, when
		// another field at this depth embeds it too.
		index, again []int
		pointer      bool
	}
	hidden := map[string]bool{}
	var visited []types.Type
	for level := []embedded{{t: t}}; len(level) > 0; {
		var next []embedded
		var found []inputField
		// again leads to the last field of each name found, and is nil when
		// that is the first.
		again := map[string][]int{}
		for _, at := range level {
			if contains(visited, at.t) {
				continue
			}
			st := at.t.Underlying().(*types.Struct)
			for i := range st.NumFields() {
				f := st.Field(i)
				name, ok := fieldName(f, st.Tag(i))
				index := append(slices.Clip(at.index), i)
				var second []int
				if at.again != nil {
					second = append(slices.Clip(at.again), i)
				}
				switch {
				case !ok:
				case name == "":
					inner := deref(f.Type())
					if j := slices.IndexFunc(next, func(e embedded) bool { return types.Identical(e.t, inner) }); j >= 0 {
						next[j].again = lastWay(next[j].again, index, second)
					} else {
						next = append(next, embedded{inner, index, second, at.pointer || !types.Identical(inner, f.Type())})
					}
				case !hidden[name]:
					if _, ok := again[name]; ok {
						again[name] = lastWay(again[name], index, second)
					} else {
						found = append(found, inputField{name, f, st.Tag(i), index, at.pointer})
						again[name] = second
					}
				}
			}
		}
		for _, at := range level {
			visited = append(visited, at.t)
		}
		for _, f := range found {
			if again[f.name] == nil {
				fields = append(fields, f)
			} else if twice == nil {
				twice = &twiceNamed{f.name, f.index, again[f.name]}
			}
			hidden[f.name] = true
		}
		level = next
	}

	return fields, twice
}

// fieldName mirrors dot.Name (internal/dot/struct.go:17): the name that input
// has for f, or "" for an embedded struct, whose fields belong to the struct
// around it. It reports false for a field that input can't name.
func fieldName(f *types.Var, tag string) (string, bool) {
	name := jsonName(tag)
	if !f.Exported() || name == "-" {
		return "", false
	}
	if name != "" {
		return name, true
	}
	if f.Embedded() {
		switch deref(f.Type()).Underlying().(type) {
		case *types.Interface:
			return "", false
		case *types.Struct:
			return "", true
		}
	}

	return f.Name(), true
}

func jsonName(tag string) string {
	name, _, _ := strings.Cut(reflect.StructTag(tag).Get("json"), ",")

	return name
}

// refusedRules mirrors checkMethods (validation/structs.go:569): it returns the
// Rules method of the struct type t when checkSchema can't call it, and nil
// otherwise, as when t has none. A method that t has from a struct it embeds
// counts only when the walk doesn't come to that struct, which has the method
// itself.
//
// The framework tells t's own method from an embedded struct's by the file of
// its first instruction, which the compiler never takes from a function that
// it inlined there (cmd/compile/internal/ssagen/ssa.go:7308, Go 1.27.3).
func (w *walk) refusedRules(t types.Type) *types.Func {
	rules, own := methodNamed(t, "Rules")
	if rules == nil || !own && embedsRules(t, nil) || w.calls(rules.Signature()) {
		return nil
	}

	return rules
}

// calls reports whether checkSchema can call a Rules method of signature sig:
// one of rulesType (validation/structs.go:139), and in a call of web.Request
// also one of requestRulesType (web/validate.go:730).
func (w *walk) calls(sig *types.Signature) bool {
	params, results := sig.Params(), sig.Results()
	if results.Len() == 0 || !isDeclared(results.At(0).Type(), validationPath, "Rules") {
		return false
	}
	if params.Len() == 0 {
		return results.Len() == 1
	}

	return w.request && params.Len() == 1 && isRequest(params.At(0).Type()) && results.Len() == 2 && isError(results.At(1).Type())
}

func isRequest(t types.Type) bool {
	p, ok := types.Unalias(t).(*types.Pointer)

	return ok && isDeclared(p.Elem(), webPath, "Request")
}

func isError(t types.Type) bool {
	return types.Identical(t, errorType)
}

// embedsRules mirrors embeddedHasRules (validation/structs.go:686): whether
// the walk comes to a Rules method of a struct or an interface that t embeds.
func embedsRules(t types.Type, seen []types.Type) bool {
	if contains(seen, t) {
		return false
	}
	seen = append(seen, t)
	st := t.Underlying().(*types.Struct)
	for i := range st.NumFields() {
		f := st.Field(i)
		inner := deref(f.Type())
		name, ok := fieldName(f, st.Tag(i))
		direct := ok && name == ""
		ruler := f.Embedded() && f.Exported() && types.IsInterface(inner)
		if !direct && !ruler {
			continue
		}
		if rules, _ := methodNamed(inner, "Rules"); rules != nil || !types.IsInterface(inner) && embedsRules(inner, seen) {
			return true
		}
	}

	return false
}

// methodNamed returns the method called name that reflection finds for a
// pointer to t, or nil, and whether t declares it itself. Reflection finds no
// generic method.
func methodNamed(t types.Type, name string) (method *types.Func, own bool) {
	obj, index, _ := types.LookupFieldOrMethod(t, true, nil, name)
	method, ok := obj.(*types.Func)
	if !ok || method.Signature().TypeParams().Len() > 0 {
		return nil, false
	}

	return method, len(index) == 1
}

// mayRefuseEmbeds reports whether checkAnonymousEmbeds
// (validation/structs.go:504) may panic on the struct type st, which embeds a
// type whose Rules method Validate can't call. It is true for some that it
// accepts, such as one that embeds an interface with a Rules method, on which
// the walk stops without a problem.
func mayRefuseEmbeds(st *types.Struct) bool {
	for i := range st.NumFields() {
		f := st.Field(i)
		inner := deref(f.Type())
		if !f.Embedded() || !mayHaveMethod(inner, "Rules") {
			continue
		}
		_, isStruct := inner.Underlying().(*types.Struct)
		if !isStruct || !f.Exported() || jsonName(st.Tag(i)) == "-" {
			return true
		}
	}

	return false
}

// The formats of checkSchema's panics on a Rules method that an embedded type, or
// a struct that reads text, has.
const (
	textRules             = "nested struct %s implements encoding.TextUnmarshaler and defines Rules; TextUnmarshaler types bind as scalar text, so validate the enclosing field instead"
	hiddenStructRules     = "unexported embedded struct %s on %s defines Rules, which Laravel cannot invoke; export %s or call it from %s's own Rules method"
	hiddenInterfaceRules  = "unexported embedded interface %s on %s defines Rules, which Laravel cannot invoke; export %s or define Rules on %s"
	hiddenTypeRules       = "unexported embedded type %s on %s defines Rules, which Laravel cannot invoke; define Rules on %s instead"
	ignoredStructRules    = "embedded struct %s on %s is tagged json:\"-\" and defines Rules, so Laravel would ignore its rules; remove the json:\"-\" tag or define Rules on %s"
	embeddedTypeRules     = "embedded non-struct type %s on %s defines Rules, which Laravel cannot invoke; embed a struct or define Rules on %s"
	interfaceRulesResults = "the Rules method of %s returns %s, so Laravel would ignore it: declare it as Rules() validation.Rules"
	interfaceRules        = "the Rules method of %s has signature %s, which cannot be called here: declare it as Rules() validation.Rules or validate through web.Request when using Rules(*web.Request) (validation.Rules, error)"
)

// refusedEmbed mirrors checkAnonymousEmbeds (validation/structs.go:504): it
// returns the problem of the first field that the struct type t embeds that the
// walk panics on, or nil when it panics on none. field is the one that holds t.
func (w *walk) refusedEmbed(t types.Type, st *types.Struct, field *types.Var) *Problem {
	for i := range st.NumFields() {
		f := st.Field(i)
		if !f.Embedded() {
			continue
		}
		if format, args := w.embedRefusal(t, f, st.Tag(i)); format != "" {
			return &Problem{Type: t, format: format, args: args, embed: f, Places: places(field, f.Origin())}
		}
	}

	return nil
}

// embedRefusal returns the format and the arguments of the panic on the field f
// that the struct type t embeds, with the tag, or "".
func (w *walk) embedRefusal(t types.Type, f *types.Var, tag string) (string, []any) {
	inner := deref(f.Type())
	_, isStruct := inner.Underlying().(*types.Struct)
	rules, _ := methodNamed(inner, "Rules")
	switch {
	case !f.Exported() && isStruct:
		if hasRules(inner, nil) {
			return hiddenStructRules, []any{inner, t, inner, t}
		}
	case !f.Exported() && types.IsInterface(f.Type()):
		if rules != nil {
			return hiddenInterfaceRules, []any{f.Type(), t, f.Type(), t}
		}
	case !f.Exported():
		if rules != nil {
			return hiddenTypeRules, []any{inner, t, t}
		}
	case types.IsInterface(f.Type()):
		if rules == nil || w.calls(rules.Signature()) {
			return "", nil
		}
		sig := rules.Signature()
		if sig.Params().Len() == 0 && sig.Results().Len() == 1 {
			return interfaceRulesResults, []any{f.Type(), sig.Results().At(0).Type()}
		}

		return interfaceRules, []any{f.Type(), types.NewSignatureType(nil, nil, nil, sig.Params(), sig.Results(), sig.Variadic())}
	case isStruct:
		if jsonName(tag) == "-" && hasRules(inner, nil) {
			return ignoredStructRules, []any{inner, t, t}
		}
	case rules != nil:
		return embeddedTypeRules, []any{inner, t, t}
	}

	return "", nil
}

// hasRules mirrors structOrEmbedHasRules (validation/structs.go:720): whether
// the struct type t, or a type that it embeds at any depth, has a Rules method.
func hasRules(t types.Type, seen []types.Type) bool {
	if contains(seen, t) {
		return false
	}
	seen = append(seen, t)
	if rules, _ := methodNamed(t, "Rules"); rules != nil {
		return true
	}
	st := t.Underlying().(*types.Struct)
	for i := range st.NumFields() {
		f := st.Field(i)
		if !f.Embedded() {
			continue
		}
		inner := deref(f.Type())
		if _, ok := inner.Underlying().(*types.Struct); ok {
			if hasRules(inner, seen) {
				return true
			}
		} else if rules, _ := methodNamed(inner, "Rules"); rules != nil {
			return true
		}
	}

	return false
}

// mayHaveMethod is true when structOrEmbedHasRules
// (validation/structs.go:720) is: when t, or a type it embeds at any depth, has
// a method called name. The lookup gives an index also for a method that two
// embedded types have, so that t itself has none, and for a field called name,
// which may hide one.
//
//declscope:shared // measure.go leaves a type unmeasured that may be a file
func mayHaveMethod(t types.Type, name string) bool {
	_, index, _ := types.LookupFieldOrMethod(t, true, nil, name)

	return index != nil
}

var (
	bytesType = types.NewSlice(types.Typ[types.Uint8])
	errorType = types.Universe.Lookup("error").Type()

	textMarshaler   = oneMethod("MarshalText", nil, []types.Type{bytesType, errorType})
	textUnmarshaler = oneMethod("UnmarshalText", []types.Type{bytesType}, []types.Type{errorType})
	// scanner is sql.Scanner.
	scanner = oneMethod("Scan", []types.Type{types.Universe.Lookup("any").Type()}, []types.Type{errorType})
)

// oneMethod returns the interface whose only method has the name, the
// parameters, and the results.
func oneMethod(name string, params, results []types.Type) *types.Interface {
	tuple := func(ts []types.Type) *types.Tuple {
		vars := make([]*types.Var, len(ts))
		for i, t := range ts {
			vars[i] = types.NewParam(token.NoPos, nil, "", t)
		}

		return types.NewTuple(vars...)
	}
	sig := types.NewSignatureType(nil, nil, nil, tuple(params), tuple(results), false)

	return types.NewInterfaceType([]*types.Func{types.NewFunc(token.NoPos, nil, name, sig)}, nil).Complete()
}

// readsText mirrors isPlainStruct (validation/paths.go:697), which is false
// for a struct type that reads text. The framework also names time.Time,
// date.Date, and numeric.Decimal there, whose fields hold no Sometimes.
//
//declscope:shared // measure.go finds no size in a struct that reads text
func readsText(t types.Type) bool {
	return types.Implements(types.NewPointer(t), textUnmarshaler)
}

func deref(t types.Type) types.Type {
	if p, ok := t.Underlying().(*types.Pointer); ok {
		return p.Elem()
	}

	return t
}

func contains(ts []types.Type, t types.Type) bool {
	return slices.ContainsFunc(ts, func(u types.Type) bool { return types.Identical(u, t) })
}
