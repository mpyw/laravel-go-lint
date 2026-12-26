// Package decode finds the types whose values encoding/json/v2 encodes, and can't
// decode again, whatever they are. The framework stores a job or a step's result, and
// reads it back when nobody waits for an error any more.
//
// One kind of type is certain to fail: one that encodes itself as text, has no method
// to decode itself, and isn't a string. json.Unmarshal takes no string for it. What a
// type with MarshalJSON writes isn't known, so there is no Failure for one.
//
// The rules are those of Go 1.27.3, and the lines are of its encoding/json/v2.
// TestFindAgreesWithJSON holds them to the Go that runs it. The walk is that of
// package encode, which proof/LaravelGoLint/Json/Encode.lean models.
package decode

import (
	"go/types"
	"slices"

	"github.com/mpyw/laravel-go-lint/internal/json/encode"
	"github.com/mpyw/laravel-go-lint/internal/model/schema"
)

// A Failure is why a value can't be decoded.
type Failure struct {
	// why goes after a "since", and fix says what to change. The words are ours, as those
	// of package encode are.
	why, fix string
}

// Words gives both.
func (f *Failure) Words() string { return f.why + ": " + f.fix }

// Hidden is the Failure of an interface with methods at path in a value, such as
// Rule.Level, or "" for the value itself. json.Unmarshal can't tell which type to make for
// what it held (arshal_default.go:1921).
func Hidden(path, fix string) *Failure {
	what := "the interface"
	if path != "" {
		what = encode.Place(path) + ", an interface,"
	}

	return &Failure{"JSON doesn't say which type " + what + " held", fix}
}

// Find returns the first Failure of each value of t that json.Marshal encodes, or nil
// when one may decode, or when that isn't certain.
func Find(t types.Type) *Failure { return find(t, "") }

func find(t types.Type, path string) *Failure {
	// The method gets what the fields would.
	if Itself(t) {
		return nil
	}
	if encode.Itself(t) {
		if WritesText(t) && !takesText(t) {
			name := schema.TypeString(t)

			return &Failure{encode.Place(path) + " is stored as text by a method of " + name + ", and none reads it", "give " + name + " an UnmarshalText method"}
		}

		return nil
	}
	switch u := t.Underlying().(type) {
	case *types.Array:
		if u.Len() > 0 {
			return find(u.Elem(), path+"[0]")
		}
	case *types.Struct:
		for _, f := range encode.Fields(t) {
			// A number takes a string for its string option.
			if f.Optional || f.Quoted {
				continue
			}
			if failure := find(f.Type, encode.Join(path, f.Path)); failure != nil {
				return failure
			}
		}
	}

	return nil
}

// textMethods are the methods that json.Marshal writes a string with. It looks for the
// exact signature (arshal_methods.go:176, :204), and a method with another does nothing.
var textMethods = func() map[string]*types.Signature {
	text := types.NewParam(0, nil, "", types.NewSlice(types.Typ[types.Byte]))
	results := types.NewTuple(text, types.NewParam(0, nil, "", types.Universe.Lookup("error").Type()))

	return map[string]*types.Signature{
		"MarshalText": types.NewSignatureType(nil, nil, nil, nil, results, false),
		"AppendText":  types.NewSignatureType(nil, nil, nil, types.NewTuple(text), results, false),
	}
}()

// WritesText reports whether json.Marshal writes each value of t as a string, by a
// method of it.
func WritesText(t types.Type) bool {
	methods := types.NewMethodSet(types.NewPointer(t))
	if methods.Lookup(nil, "MarshalJSONTo") != nil || methods.Lookup(nil, "MarshalJSON") != nil {
		return false
	}
	for name, signature := range textMethods {
		if method := methods.Lookup(nil, name); method != nil && types.Identical(method.Type(), signature) {
			return true
		}
	}

	return false
}

// Itself reports whether json.Unmarshal may call a method of t to decode it.
func Itself(t types.Type) bool {
	methods := types.NewMethodSet(types.NewPointer(t))

	return slices.ContainsFunc([]string{"UnmarshalJSONFrom", "UnmarshalJSON", "UnmarshalText"}, func(name string) bool {
		return methods.Lookup(nil, name) != nil
	})
}

// Alone reports whether json.Unmarshal may read a t that json.Marshal can't write, since a
// method of what json.Marshal stops at decodes it. A program that only reads such a value
// is right.
func Alone(t types.Type) bool {
	if encode.Find(t) == nil {
		return false
	}
	if Itself(t) {
		return true
	}
	if array, ok := t.Underlying().(*types.Array); ok {
		return Alone(array.Elem())
	}
	alone := false
	if _, ok := t.Underlying().(*types.Struct); !ok {
		return false
	}
	for _, f := range encode.Fields(t) {
		if f.Optional || encode.Find(f.Type) == nil {
			continue
		}
		if alone = Alone(f.Type); !alone {
			return false
		}
	}

	return alone
}

// OnlyText reports whether json.Unmarshal reads a t from a string alone: by the
// method UnmarshalText, with none that reads JSON.
func OnlyText(t types.Type) bool {
	methods := types.NewMethodSet(types.NewPointer(t))
	if methods.Lookup(nil, "UnmarshalJSONFrom") != nil || methods.Lookup(nil, "UnmarshalJSON") != nil {
		return false
	}
	text := types.NewParam(0, nil, "", types.NewSlice(types.Typ[types.Byte]))
	failed := types.NewParam(0, nil, "", types.Universe.Lookup("error").Type())
	method := methods.Lookup(nil, "UnmarshalText")

	return method != nil && types.Identical(method.Type(), types.NewSignatureType(nil, nil, nil, types.NewTuple(text), types.NewTuple(failed), false))
}

// takesText reports whether json.Unmarshal takes a string for a t without the help of
// a method: for a string (arshal_default.go:281), and for a list of bytes, whose string
// it reads as base64 (:424).
func takesText(t types.Type) bool {
	var elem types.Type
	switch u := t.Underlying().(type) {
	case *types.Basic:
		return u.Info()&types.IsString != 0
	case *types.Slice:
		elem = u.Elem()
	case *types.Array:
		elem = u.Elem()
	default:
		return false
	}
	basic, ok := elem.Underlying().(*types.Basic)

	return ok && basic.Kind() == types.Uint8
}
