// Package encode finds the types that encoding/json/v2 can't encode, whatever
// their value. The framework stores jobs, and much else, with its default options.
//
// It mirrors the walk of json.Marshal over a value, for what each value of the
// type has: a field of a struct, and an element of an array. What a value may lack
// has no report: what is behind a pointer, a slice, a map, or an interface, which
// may be nil, and a field with omitzero.
//
// The rules are those of Go 1.27.3, and the lines are of its encoding/json/v2.
// TestFindAgreesWithJSON holds them to the Go that runs it.
// proof/LaravelGoLint/Json/Encode.lean is a model of the walk.
package encode

import (
	"fmt"
	"go/token"
	"go/types"
	"reflect"
	"regexp"
	"slices"
	"strings"
	"unicode"
	"unicode/utf8"

	"golang.org/x/tools/go/analysis"
	"golang.org/x/tools/go/types/typeutil"

	"github.com/mpyw/laravel-go-lint/internal/hint"
	"github.com/mpyw/laravel-go-lint/internal/model/schema"
)

// A Failure is why no value of a type can be encoded.
type Failure struct {
	// path is where in the value the walk stops, such as Window.Wait or Waits[0],
	// or "" for the value itself.
	path string
	// typ is the type there.
	typ types.Type
	// reason is what json/v2 says of a struct that it refuses for its fields, or of a
	// field that it refuses for its string option, or "" for a type that has no form
	// in JSON.
	reason string
	// fix is what to change in the struct that json/v2 refuses, or in the one that has the
	// field, and pkg the package that declares that struct's fields. A fix of "" is none.
	fix func(s Storage) string
	pkg *types.Package
	// held is the Failure of the value of type holds that an interface at the path at holds,
	// when f is of a value with such an interface.
	held  *Failure
	holds types.Type
	at    string
}

// A Storage is what a fix has to know of what stores the value.
type Storage struct {
	// Keeps reports whether a field of a type is stored and read back, whatever it holds.
	Keeps func(t types.Type) bool
	// In is where the program has the value again, and can make what isn't stored, such as
	// Handle, or "" when it can't.
	In string
}

// hides reports whether a value in a field of type t can fail without a report on the
// field, such as a *sql.DB. No fix may lead to one.
func (s Storage) hides(t types.Type) bool { return find(t, "") == nil && !s.Keeps(t) }

// Words says why, and what to change in root, the type of the whole value, to go after a
// "since". They are ours: json/v2 starts its own with one of two phrases, which it picks
// at random as the program starts (errorModalVerb, errors.go:328), and names the place as
// a JSON pointer. Its reason is in parentheses.
func (f *Failure) Words(pass *analysis.Pass, root types.Type, s Storage) string {
	words := "encoding/json/v2 can't encode " + Place(f.path, f.typ)
	reason, fix := f.reason, ""
	if f.fix != nil && hint.Ours(pass, f.pkg) {
		fix = f.fix(s)
	}
	switch {
	case fix != "":
	case reason == "" && isDuration(f.typ) && (f.path == "" || isElement(f.path) || f.typed(pass, root)):
		fix = "use an int64 instead, such as a number of seconds"
	case f.path == "" || isElement(f.path):
		if reason == "" {
			reason = "JSON has no form for " + kindOf(f.typ)
		}
		if hint.Editable(pass, root) {
			fix = "declare " + types.TypeString(root, (*types.Package).Name) + " as a struct with the data that it needs"
		}
	default:
		fix = f.without(pass, root)
	}
	if reason != "" {
		words += " (" + reason + ")"
	}
	if fix != "" {
		words += ": " + fix
	}

	return words
}

// kindOf names the kind of a type that hasNoForm.
func kindOf(t types.Type) string {
	switch u := t.Underlying().(type) {
	case *types.Chan:
		return "a chan"
	case *types.Signature:
		return "a func"
	case *types.Basic:
		if u.Kind() == types.UnsafePointer {
			return "an unsafe.Pointer"
		}
	}

	return "a complex number"
}

// without is the fix that keeps the field of root at f out of the JSON, or "" when the user
// can't edit the struct of any field on the way there. In a struct of another module, it is
// the last field before that struct.
func (f *Failure) without(pass *analysis.Pass, root types.Type) string {
	last, _ := f.lastOurs(pass, root)
	switch rest := strings.TrimPrefix(f.path, last); {
	case last == "":
		return ""
	case strings.Contains(rest, "."):
		return leave("the field " + last)
	}

	return leave("the field")
}

// typed reports whether the user chose the type of the field at f: the field is in a struct
// of the user's, or has the type that the user gives a generic one, as in
// sql.Null[time.Duration].
func (f *Failure) typed(pass *analysis.Pass, root types.Type) bool {
	last, given := f.lastOurs(pass, root)

	return given || last != "" && !strings.Contains(strings.TrimPrefix(f.path, last), ".")
}

// lastOurs is the function of that name for the place of f in root, also through an
// interface.
func (f *Failure) lastOurs(pass *analysis.Pass, root types.Type) (last string, given bool) {
	if f.held == nil {
		return lastOurs(pass, root, f.path)
	}
	last, given = lastOurs(pass, f.holds, f.held.path)
	if last != "" || f.held.path == "" {
		last = Join(f.at, last)
	}
	if last == "" || last == f.at {
		outer, _ := lastOurs(pass, root, f.at)

		// What an interface holds has the type that the user gives it.
		return outer, given || last != ""
	}

	return last, given
}

// lastOurs returns the path of the last field on the way to path in a t that is declared in
// a package of the user's, or "", and whether the type of the last one of all is an argument
// of a generic type.
func lastOurs(pass *analysis.Pass, t types.Type, path string) (last string, given bool) {
	at := ""
	for _, place := range strings.Split(path, ".") {
		name, _, _ := strings.Cut(place, "[")
		if name != "" {
			// Every type on the way has the shape that the path was made from.
			fields := slices.Collect(pointed(t).(*types.Struct).Fields())
			v := fields[slices.IndexFunc(fields, func(v *types.Var) bool { return v.Name() == name })]
			if t = v.Type(); hint.Ours(pass, v.Pkg()) {
				last = Join(at, name)
			}
			_, given = v.Origin().Type().(*types.TypeParam)
		}
		for range strings.Count(place, "[") {
			t = pointed(t).(interface{ Elem() types.Type }).Elem()
		}
		at = Join(at, place)
	}

	return last, given
}

// pointed returns the type literal that t stands for, or that of what it points to.
func pointed(t types.Type) types.Type {
	if pointer, ok := t.Underlying().(*types.Pointer); ok {
		t = pointer.Elem()
	}

	return t.Underlying()
}

// leave is the fix that keeps a field out of the JSON.
func leave(field string) string {
	return "take " + field + ` out, or tag it json:"-" to keep it out of the JSON`
}

// Under returns the Failure of a value that holds one of type t in an interface at path. f
// is that of the t. The worker can't read the t back as one, so to export its fields is no
// fix.
func (f *Failure) Under(path string, t types.Type) *Failure {
	under := *f
	under.path, under.at, under.held, under.holds = Join(path, f.path), path, f, t
	if f.reason == noExported {
		under.fix = nil
	}

	return &under
}

// noExported is what json/v2 says of a struct without exported fields.
const noExported = "Go struct has no exported fields"

// export returns the fix for the struct s, which has no exported fields: to export those
// that are stored then. The others stay as they are, unless none is left to export.
func export(s *types.Struct) func(Storage) string {
	return func(storage Storage) string {
		var stored, others []string
		for v := range s.Fields() {
			switch {
			case v.Name() == "_":
			case storage.Keeps(v.Type()):
				stored = append(stored, v.Name())
			default:
				others = append(others, v.Name())
			}
		}
		switch {
		case len(stored)+len(others) == 0:
			return ""
		case len(stored) == 0 && storage.In == "":
			return "take " + listed(others) + " out"
		case len(stored) == 0:
			return "take " + listed(others) + " out, and make the value in " + storage.In
		case len(others) == 0 || storage.In == "":
			return "export " + listed(stored)
		}

		return "export " + listed(stored) + ", and set " + listed(others) + " in " + storage.In
	}
}

// listed names fields, the first three of them and how many more.
func listed(names []string) string {
	last := len(names) - 1
	switch {
	case last == 0:
		return "the field " + names[0]
	case last > 2:
		names, last = append(slices.Clone(names[:3]), fmt.Sprintf("%d more", last-2)), 3
	}

	return "the fields " + strings.Join(names[:last], ", ") + " and " + names[last]
}

// Place names the place at path in a value, which has the type t there: a field, an
// element of a list, or the value itself.
func Place(path string, t types.Type) string {
	if path == "" {
		return "it"
	}
	kind := "field "
	if isElement(path) {
		kind = "element "
	}

	return "its " + kind + path + schema.TypeWords(" of type %s", t)
}

// isElement reports whether the place at path is an element of a value that is a list.
func isElement(path string) bool {
	return strings.HasPrefix(path, "[") && !strings.Contains(path, ".")
}

// Join returns the path of what is at inner in the value at path.
func Join(path, inner string) string {
	if path == "" || inner == "" || strings.HasPrefix(inner, "[") {
		return path + inner
	}

	return path + "." + inner
}

// Find returns the first Failure that json.Marshal meets in each value of t, or
// nil when a value may encode, or when that isn't certain. A type with a marshal
// method encodes itself.
func Find(t types.Type) *Failure { return find(t, "") }

// Shows reports whether t is a struct that json.Marshal encodes as an object of its
// fields, one at least, unless a value in them can't be encoded. It is false for a type
// with a marshal method, and when that isn't certain.
func Shows(t types.Type) bool {
	if _, ok := t.Underlying().(*types.Struct); !ok || has(t, marshalMethods) || Find(t) != nil {
		return false
	}
	fields, _ := fieldsOf(t, "")

	return len(fields) > 0
}

// Itself reports whether json.Marshal calls a method of t to encode it.
func Itself(t types.Type) bool { return has(t, marshalMethods) }

// A Field is a field that json.Marshal encodes.
type Field struct {
	Type types.Type
	// Path is where the field is in the struct, such as Base.Wait.
	Path string
	// Optional is whether a value may leave the field out: one with omitzero or
	// omitempty, or in a struct that a pointer embeds.
	Optional bool
	// Quoted is whether the field has a string option.
	Quoted bool
}

// Fields returns the fields of the struct type t that json.Marshal encodes, or none
// when it refuses the type, or when they aren't known.
func Fields(t types.Type) []Field {
	fields, _ := fieldsOf(t, "")
	out := make([]Field, len(fields))
	for i, f := range fields {
		out[i] = Field{f.typ, f.path, f.optional || f.omitempty, f.quoted}
	}

	return out
}

func find(t types.Type, path string) *Failure {
	if has(t, marshalMethods) {
		return nil
	}
	if isDuration(t) || hasNoForm(t) {
		return &Failure{path: path, typ: t}
	}
	switch u := t.Underlying().(type) {
	case *types.Array:
		if u.Len() > 0 {
			return find(u.Elem(), path+"[0]")
		}
	case *types.Struct:
		fields, refused := fieldsOf(t, path)
		if refused != nil {
			return refused
		}
		for _, f := range fields {
			if f.optional {
				continue
			}
			if f.misquoted {
				name := f.path[strings.LastIndex(f.path, ".")+1:]

				return &Failure{f.path, f.typ, "invalid use of `string` tag option", unless(f.typ, name, "remove the string option from the json tag of "+name), f.pkg, nil, nil, ""}
			}
			if failure := find(f.typ, f.path); failure != nil {
				return failure
			}
		}
	}

	return nil
}

// hasNoForm mirrors makeInvalidArshaler (arshal_default.go:1973), which fails for
// a nil func or chan too.
func hasNoForm(t types.Type) bool {
	switch u := t.Underlying().(type) {
	case *types.Chan, *types.Signature:
		return true
	case *types.Basic:
		return u.Info()&types.IsComplex != 0 || u.Kind() == types.UnsafePointer
	}

	return false
}

// isDuration reports whether t is time.Duration, for which json/v2 has yet to
// choose a form (arshal_time.go:59, go.dev/issue/71631). Another type that is
// declared as one is a number.
func isDuration(t types.Type) bool {
	return types.TypeString(types.Unalias(t), nil) == "time.Duration"
}

// marshalMethods are those that json/v2 encodes a value with, and
// unmarshalMethods those that it decodes one with (arshal_methods.go:34). It
// finds those of the pointer too, since it copies a value to one that has an
// address (arshal.go:234).
var (
	marshalMethods   = []string{"MarshalJSONTo", "MarshalJSON", "AppendText", "MarshalText"}
	unmarshalMethods = []string{"UnmarshalJSONFrom", "UnmarshalJSON", "UnmarshalText"}
)

// has reports whether t or its pointer has a method with one of names. One of
// another signature than json/v2's is a mistake that go vet reports.
func has(t types.Type, names []string) bool {
	methods := types.NewMethodSet(types.NewPointer(t))

	return slices.ContainsFunc(names, func(name string) bool { return methods.Lookup(nil, name) != nil })
}

// A field is one of a struct, or of a struct that it embeds, that gives a member
// of the JSON object.
type field struct {
	typ  types.Type
	path string
	// index is the place of the field in its struct, after those of the embedded
	// structs that it is in.
	index []int
	name  string
	// named is whether the tag gives the name.
	named bool
	// optional is whether a value may leave the member out.
	optional bool
	// misquoted is whether the field fails for its string option.
	misquoted bool
	// omitempty and quoted are whether the field has that option, and string.
	omitempty, quoted bool
	// pkg is the package that declares the field.
	pkg *types.Package
}

// hides reports whether f keeps g, which has its name, out of the object: f is less
// deep, or as deep and not the one of the two without a name of its own.
func (f field) hides(g field) bool {
	if len(f.index) != len(g.index) {
		return len(f.index) < len(g.index)
	}

	return f.named || !g.named
}

// An embed is a struct type whose fields are still to be read.
type embed struct {
	typ   types.Type
	path  string
	index []int
	// again is whether the type was met before, so that the structs that it embeds
	// aren't read again.
	again bool
	// optional is whether a pointer that may be nil leads to it.
	optional bool
}

// fieldsOf returns the fields of the struct type t at path that json/v2 encodes,
// in its order, or why it refuses the type, as makeStructFields does
// (fields.go:80). It refuses one for its type alone, before it looks at the value.
// It returns neither for a struct with a shape that isn't read here.
func fieldsOf(t types.Type, path string) (fields []field, refused *Failure) {
	var unsupported *Failure
	var seen typeutil.Map
	seen.Set(t, true)
	queue := []embed{{typ: t, path: path}}
	for len(queue) > 0 {
		e := queue[0]
		queue = queue[1:]
		s := e.typ.Underlying().(*types.Struct)
		refuse := func(fix func(Storage) string, format string, args ...any) *Failure {
			return &Failure{e.path, e.typ, fmt.Sprintf(format, args...), fix, s.Field(0).Pkg(), nil, nil, ""}
		}
		names := map[string]*types.Var{}
		tagged, encodes := false, false
		for i := range s.NumFields() {
			v := s.Field(i)
			tag, hasTag := reflect.StructTag(s.Tag(i)).Lookup("json")
			tagged = tagged || hasTag
			if tag == "-" {
				continue
			}
			if !v.Exported() && !v.Embedded() {
				if hasTag {
					return nil, refuse(untagged(v), "unexported Go struct field %s cannot have non-ignored `json:%q` tag", v.Name(), tag)
				}
				continue
			}
			encodes = true
			o, ok := readTag(tag)
			if !ok {
				return nil, nil
			}
			f := field{v.Type(), strings.TrimPrefix(e.path+"."+v.Name(), "."), append(slices.Clone(e.index), i), o.name, o.name != "", e.optional || o.omitzero, o.quoted && !quotes(v.Type(), o.omitempty), o.omitempty, o.quoted, v.Pkg()}
			if v.Embedded() && !f.named {
				inner := indirect(f.typ)
				if _, ok := inner.Underlying().(*types.Struct); !ok {
					return nil, refuse(nameless(v), "embedded Go struct field %s of non-struct type must be explicitly given a JSON name", v.Name())
				}
				if o.set {
					return nil, refuse(optionless(v, inner, o.embed), "Go struct field %s cannot have any options other than `embed` specified", v.Name())
				}
				if has(inner, marshalMethods) || has(inner, unmarshalMethods) {
					return nil, nil
				}
				if !e.again {
					again := seen.Set(inner, true) != nil
					queue = append(queue, embed{inner, f.path, f.index, again, e.optional || inner != f.typ})
				}
				continue
			}
			if o.embed {
				return nil, nil
			}
			if !v.Exported() {
				inner := indirect(f.typ)
				if _, ok := inner.Underlying().(*types.Struct); !ok {
					return nil, refuse(nameless(v), "Go struct field %s is not exported", v.Name())
				}
				// It can't call a method of such a field.
				if has(inner, marshalMethods) || has(inner, unmarshalMethods) || o.omitzero && has(inner, []string{"IsZero"}) {
					return nil, nil
				}
			}
			if !f.named {
				f.name = v.Name()
			}
			if other, ok := names[f.name]; ok {
				return nil, refuse(renamed(other, v), "Go struct fields %s and %s conflict over JSON object name %q", other.Name(), v.Name(), f.name)
			}
			names[f.name] = v
			fields = append(fields, f)
			if o.format && unsupported == nil {
				unsupported = refuse(unless(v.Type(), v.Name(), "remove the format option from the json tag of "+v.Name()), "Go struct field %s has unsupported `format` tag option", v.Name())
			}
		}
		if s.NumFields() > 0 && !tagged && !encodes {
			return nil, refuse(export(s), noExported)
		}
	}
	if unsupported != nil {
		return nil, unsupported
	}

	return ordered(fields), nil
}

// nameless is the fix for v, a field that embeds what is no struct, and that json/v2 asks
// a JSON name for. It takes none for a field that isn't exported. A name is no fix for what
// it can't encode then, or can't decode, as an interface.
func nameless(v *types.Var) func(Storage) string {
	return func(s Storage) string {
		switch {
		case isDuration(indirect(v.Type())):
			return "replace " + v.Name() + " with an int64 field, such as Seconds int64"
		case !s.Keeps(v.Type()):
			return leave(v.Name())
		case !v.Exported():
			first, size := utf8.DecodeRuneInString(v.Name())
			name := string(unicode.ToUpper(first)) + v.Name()[size:]
			if !token.IsExported(name) {
				name = "Value"
			}

			return "declare " + v.Name() + " as a field with a name, such as " + name + " " + types.TypeString(v.Type(), types.RelativeTo(v.Pkg()))
		}

		return named(v)
	}
}

// untagged is the fix for v, a field with a json tag that isn't exported.
func untagged(v *types.Var) func(Storage) string {
	return func(s Storage) string {
		out := ` json:"-" to keep it out of the JSON`
		if s.Keeps(v.Type()) {
			return "export the field " + v.Name() + ", or tag it" + out
		}

		return "tag " + v.Name() + out
	}
}

// renamed is the fix for two fields with one JSON name.
func renamed(v, other *types.Var) func(Storage) string {
	return func(s Storage) string {
		for _, v := range []*types.Var{v, other} {
			if s.hides(v.Type()) {
				return leave(v.Name())
			}
		}

		return "give " + v.Name() + " or " + other.Name() + " another name in its json tag"
	}
}

// unless returns the fix for a field called name of type t, unless a value in the field
// can't be stored after it either. Then the field has to go.
func unless(t types.Type, name, fix string) func(Storage) string {
	return func(s Storage) string {
		if s.hides(t) {
			return leave(name)
		}

		return fix
	}
}

// optionless is the fix for v, a field that embeds the struct type inner with an option.
// Without one, json/v2 refuses a type that encodes itself, unless the field has a name. It
// takes no name beside embed, and none for a field that isn't exported.
func optionless(v *types.Var, inner types.Type, embed bool) func(Storage) string {
	return func(s Storage) string {
		itself := has(inner, marshalMethods) || has(inner, unmarshalMethods)
		switch {
		case s.hides(v.Type()), itself && (embed || !v.Exported()):
			return leave(v.Name())
		case itself:
			return named(v)
		}

		return "remove the options from the json tag of " + v.Name()
	}
}

// named is the fix that gives v a JSON name, which encoding/json gave it by itself.
func named(v *types.Var) string {
	return fmt.Sprintf("give %s a name in its json tag, such as json:%[1]q", v.Name())
}

// quotes reports whether a field of type t may have a string option, which json/v2
// takes on numbers only (errInvalidStringTag, arshal_default.go:1106). It looks at the
// option before what is in the field, and before whether that is nil. The option does
// nothing to a type that encodes itself, or to a nil pointer. A time.Time has methods
// for it, but json/v2 encodes one without them (arshal_time.go:144). A type without a form
// has a reason of its own. With omitempty, a value that is empty is left out first.
func quotes(t types.Type, omitempty bool) bool {
	if types.TypeString(types.Unalias(t), nil) == "time.Time" {
		return false
	}
	if has(t, marshalMethods) {
		return true
	}
	if _, ok := types.Unalias(t).(*types.TypeParam); ok {
		return true
	}
	switch u := t.Underlying().(type) {
	case *types.Basic:
		return u.Info()&types.IsBoolean == 0 && (u.Info()&types.IsString == 0 || omitempty)
	case *types.Struct:
		return false
	case *types.Array:
		return omitempty && u.Len() == 0
	case *types.Slice, *types.Map, *types.Interface:
		return omitempty
	}

	return true
}

// indirect returns the type that t points to, or t when it isn't a pointer.
func indirect(t types.Type) types.Type {
	if p, ok := types.Unalias(t).(*types.Pointer); ok {
		return p.Elem()
	}

	return t
}

// ordered returns the fields that no other of their name hides, depth first.
func ordered(fields []field) []field {
	var out []field
	for _, f := range fields {
		hidden := slices.ContainsFunc(fields, func(g field) bool {
			return g.name == f.name && !slices.Equal(g.index, f.index) && g.hides(f)
		})
		if !hidden {
			out = append(out, f)
		}
	}
	slices.SortFunc(out, func(f, g field) int { return slices.Compare(f.index, g.index) })

	return out
}

// options are those of a field's json tag.
type options struct {
	name string
	// set is whether there is an option that json/v2 knows, besides embed.
	set      bool
	embed    bool
	format   bool
	omitzero bool
	// omitempty leaves out an empty string, list, or map, a nil pointer, and a nil
	// interface.
	omitempty bool
	// quoted is whether there is a string option, which writes a number in quotes.
	quoted bool
}

// identifierRE matches an option, and formatRE one with a format.
var (
	identifierRE = regexp.MustCompile(`^[\pL_][\pL\pN_]*$`)
	formatRE     = regexp.MustCompile(`^format:(?:[\pL_][\pL\pN_]*|'[^'\\\n]+')$`)
)

// readTag reads a json tag, or returns false for one that json/v2 may refuse
// (parseFieldOptions, fields.go:410). It ignores an option that it doesn't know,
// unless that looks like one of its own, such as omitEmpty.
func readTag(tag string) (options, bool) {
	name, rest, more := strings.Cut(tag, ",")
	o := options{name: name}
	if strings.ContainsAny(name, "\\'\"`") || !utf8.ValidString(tag) {
		return o, false
	}
	if !more {
		return o, true
	}
	given := map[string]bool{}
	for _, option := range strings.Split(rest, ",") {
		key, _, _ := strings.Cut(option, ":")
		if given[key] || o.format {
			return o, false
		}
		given[key] = true
		switch option {
		case "embed":
			o.embed = true
			continue
		case "omitzero":
			o.omitzero = true
		case "string":
			o.quoted = true
		case "omitempty":
			o.omitempty = true
		case "case:ignore", "case:strict":
		default:
			if formatRE.MatchString(option) {
				o.format = true
				break
			}
			known := []string{"case", "embed", "omitzero", "omitempty", "string", "format"}
			if !identifierRE.MatchString(option) || slices.Contains(known, strings.ReplaceAll(strings.ToLower(option), "_", "")) {
				return o, false
			}
			continue
		}
		o.set = true
	}

	return o, true
}
