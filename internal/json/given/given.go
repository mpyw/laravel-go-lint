// Package given finds what goes wrong with a value that a program writes out where it
// gives it to the framework to store, as in queue.Dispatch(r, jobs.Notify{Sender: s}).
// Packages encode and decode read only its type, and are silent on a field that may be
// nil. The literal shows that the field is set.
//
// It reads literals only: the one that is given, and those of the structs, lists, and
// maps in it. The lines are of encoding/json/v2 in Go 1.27.3.
package given

import (
	"fmt"
	"go/ast"
	"go/constant"
	"go/token"
	"go/types"
	"reflect"
	"slices"
	"strings"

	"golang.org/x/tools/go/types/typeutil"

	"github.com/mpyw/laravel-go-lint/internal/json/decode"
	"github.com/mpyw/laravel-go-lint/internal/json/encode"
	"github.com/mpyw/laravel-go-lint/internal/model/schema"
)

// Found holds the first of each kind of mistake in a value, or nil.
type Found struct {
	// Encode is of a value in an interface, which can't be encoded for its own type.
	Encode *encode.Failure
	// Decode is of an interface with methods that holds a value. json.Unmarshal
	// can't tell which type to make for it (arshal_default.go:1921).
	Decode *decode.Failure
	// Lost is of an unexported field that is set. The value is decoded without it.
	Lost *Lost
}

// A Lost is an unexported field that a literal sets.
type Lost struct {
	path string
	typ  types.Type
	fix  string
}

// Words says why the field is lost, to go after a "since".
func (l *Lost) Words() string {
	return "encoding/json/v2 leaves out " + encode.Place(l.path, l.typ) + ", which isn't exported: " + l.fix
}

// Find reads the literal e of a value that is stored as a t. The two have the same
// fields, but for those that the framework stores as something else, which have the
// type of a type parameter in t. The place is where the program has the value again, and
// can make what isn't stored, such as Handle.
func Find(info *types.Info, t types.Type, e ast.Expr, place string) Found {
	r := reader{info: info, place: place}
	r.value(t, e, "")

	return r.found
}

type reader struct {
	info  *types.Info
	place string
	// alike is whether the elements of the list that is read have one type.
	alike bool
	found Found
}

// value reads e, which is stored as a t at path.
func (r *reader) value(t types.Type, e ast.Expr, path string) {
	if types.IsInterface(t) {
		if _, ok := types.Unalias(t).(*types.TypeParam); !ok {
			r.held(t, e, path)
		}
		return
	}
	e, _ = pointed(e)
	if pointer, ok := t.Underlying().(*types.Pointer); ok {
		t = pointer.Elem()
	}
	literal, ok := e.(*ast.CompositeLit)
	if !ok || encode.Itself(t) || decode.Itself(t) {
		return
	}
	switch u := t.Underlying().(type) {
	case *types.Struct:
		r.fields(t, literal, path)
	case *types.Slice:
		r.elements(u.Elem(), literal, path)
	case *types.Array:
		r.elements(u.Elem(), literal, path)
	case *types.Map:
		r.entries(u.Elem(), literal, path)
	}
}

// entries reads the values that literal gives a map, each at its key. A key that
// isn't constant may be that of a later value, which then takes its place, so none
// is read then. A key with a character that a path means something by is skipped.
func (r *reader) entries(t types.Type, literal *ast.CompositeLit, path string) {
	var keys []string
	for _, element := range literal.Elts {
		key := r.info.Types[element.(*ast.KeyValueExpr).Key].Value
		if key == nil {
			return
		}
		keys = append(keys, key.ExactString())
	}
	for i, element := range literal.Elts {
		if strings.ContainsAny(strings.Trim(keys[i], `"`), `.[]"\`) {
			continue
		}
		value := element.(*ast.KeyValueExpr).Value
		r.alike = !slices.ContainsFunc(literal.Elts, func(other ast.Expr) bool {
			return !types.Identical(r.info.TypeOf(other.(*ast.KeyValueExpr).Value), r.info.TypeOf(value))
		})
		r.value(t, value, path+"["+keys[i]+"]")
	}
}

// pointed returns what e is the address of, as in &smtp.Client{}, or e when it is no
// such expression.
func pointed(e ast.Expr) (ast.Expr, bool) {
	e = ast.Unparen(e)
	if address, ok := e.(*ast.UnaryExpr); ok && address.Op == token.AND {
		return ast.Unparen(address.X), true
	}

	return e, false
}

func (r *reader) elements(t types.Type, literal *ast.CompositeLit, path string) {
	for i, element := range literal.Elts {
		// An index may be any constant.
		if _, ok := element.(*ast.KeyValueExpr); ok {
			return
		}
		r.alike = !slices.ContainsFunc(literal.Elts, func(other ast.Expr) bool {
			return !types.Identical(r.info.TypeOf(other), r.info.TypeOf(element))
		})
		r.value(t, element, fmt.Sprintf("%s[%d]", path, i))
	}
}

// fields reads the fields that literal sets. One that json.Marshal may leave out is
// skipped, and so is an embedded struct, some of whose fields others may hide.
func (r *reader) fields(t types.Type, literal *ast.CompositeLit, path string) {
	stored := encode.Fields(t)
	// The struct is unknown, or has nothing to encode.
	if len(stored) == 0 {
		return
	}
	for i, value := range literal.Elts {
		field, tag := r.field(literal, i)
		if set, ok := value.(*ast.KeyValueExpr); ok {
			value = set.Value
		}
		at := encode.Join(path, field.Name())
		k := slices.IndexFunc(stored, func(f encode.Field) bool { return f.Path == field.Name() })
		switch {
		case field.Embedded():
		case !field.Exported():
			if reflect.StructTag(tag).Get("json") != "-" && r.found.Lost == nil && !r.zero(field.Type(), value) {
				fix := "set it in " + r.place
				if Keeps(field.Type()) {
					fix = "export the field, or " + fix
				}
				r.found.Lost = &Lost{at, field.Type(), fix}
			}
		case k >= 0 && !stored[k].Optional:
			r.value(stored[k].Type, value, at)
		}
	}
}

// field returns the field that the i-th element of literal sets, and its tag.
func (r *reader) field(literal *ast.CompositeLit, i int) (*types.Var, string) {
	t := r.info.TypeOf(literal)
	if pointer, ok := t.Underlying().(*types.Pointer); ok {
		t = pointer.Elem()
	}
	s := t.Underlying().(*types.Struct)
	if set, ok := literal.Elts[i].(*ast.KeyValueExpr); ok {
		for i = 0; s.Field(i).Name() != set.Key.(*ast.Ident).Name; i++ {
		}
	}

	return s.Field(i), s.Tag(i)
}

// held reads e, which an interface of type t holds.
func (r *reader) held(t types.Type, e ast.Expr, path string) {
	concrete := r.info.TypeOf(e)
	if types.IsInterface(concrete) || r.info.Types[e].IsNil() {
		return
	}
	if pointer, ok := concrete.Underlying().(*types.Pointer); ok {
		// A nil pointer is stored as null, which is a nil interface.
		if _, ok := pointed(e); !ok {
			return
		}
		concrete = pointer.Elem()
	}
	if failure := encode.Find(concrete); failure != nil {
		if r.found.Encode == nil {
			r.found.Encode = failure.Under(path, concrete)
		}
		return
	}
	// A type with a method for JSON may write null.
	if r.found.Decode != nil || t.Underlying().(*types.Interface).Empty() || encode.Itself(concrete) && !decode.WritesText(concrete) {
		return
	}
	what, fix, alike := "field", "make the value in "+r.place, true
	if strings.HasSuffix(path, "]") {
		what, alike = "elements", r.alike
	}
	if alike && returns(concrete) {
		fix = "declare the " + what + " as " + schema.TypeString(r.info.TypeOf(e)) + ", or " + fix
	}
	r.found.Decode = &decode.Failure{Path: path, Type: t, Why: ", an interface with methods", Fix: fix}
}

// returns reports whether a value of t may be decoded from what it is encoded as. A type
// with a method for one of the two only may write what it can't read.
func returns(t types.Type) bool {
	return encode.Find(t) == nil && decode.Find(t) == nil && encode.Itself(t) == decode.Itself(t)
}

// Keeps reports whether an exported field of type t could be stored and read back with
// something in it, whatever holds that: a pointer, a list, a map, or a field of a struct.
func Keeps(t types.Type) bool { return keeps(t, &walk{back: true}) }

// Writes is Keeps for a value that is written and never read back, such as that of a
// response.
func Writes(t types.Type) bool { return keeps(t, &walk{}) }

// A walk is what keeps knows as it goes into a type.
type walk struct {
	// back is whether the value has to be read back.
	back bool
	// Map has the types that the walk is inside of, any of which may hold itself.
	typeutil.Map
}

// keeps is Keeps, or Writes when the walk doesn't read back, for a t inside the types
// that seen has.
func keeps(t types.Type, seen *walk) bool {
	if seen.Set(t, true) != nil {
		return true
	}
	if i, ok := t.Underlying().(*types.Interface); ok {
		return i.Empty() || !seen.back
	}
	if seen.back && !returns(t) || encode.Find(t) != nil {
		return false
	}
	if encode.Itself(t) {
		return true
	}
	if holder, ok := t.Underlying().(interface{ Elem() types.Type }); ok {
		return keeps(holder.Elem(), seen)
	}
	if _, ok := t.Underlying().(*types.Struct); !ok {
		return true
	}

	return !slices.ContainsFunc(encode.Fields(t), func(f encode.Field) bool { return !keeps(f.Type, seen) })
}

// zero reports whether e, which a t holds, is certain to be a zero value, or an empty
// list, of which nothing is lost.
func (r *reader) zero(t types.Type, e ast.Expr) bool {
	// An interface that holds a zero isn't nil.
	if types.IsInterface(t) {
		return r.info.Types[e].IsNil()
	}
	if literal, ok := ast.Unparen(e).(*ast.CompositeLit); ok {
		switch u := r.info.TypeOf(literal).Underlying().(type) {
		case *types.Struct:
			for i, element := range literal.Elts {
				field, _ := r.field(literal, i)
				if set, ok := element.(*ast.KeyValueExpr); ok {
					element = set.Value
				}
				if !r.zero(field.Type(), element) {
					return false
				}
			}

			return true
		case *types.Array:
			for _, element := range literal.Elts {
				if set, ok := element.(*ast.KeyValueExpr); ok {
					element = set.Value
				}
				if !r.zero(u.Elem(), element) {
					return false
				}
			}

			return true
		case *types.Slice, *types.Map:
			return len(literal.Elts) == 0
		}

		// It is a pointer, in a list whose literal leaves out the &.
		return false
	}
	tv := r.info.Types[e]
	if tv.Value == nil {
		return tv.IsNil()
	}
	switch tv.Value.Kind() {
	case constant.String:
		return constant.StringVal(tv.Value) == ""
	case constant.Bool:
		return !constant.BoolVal(tv.Value)
	}

	return constant.Sign(tv.Value) == 0
}
