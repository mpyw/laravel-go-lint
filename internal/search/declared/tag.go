package declared

import (
	"go/token"
	"go/types"
	"strconv"
	"strings"

	"github.com/mpyw/laravel-go-lint/internal/suggest"
)

// A tagField is what the search tag of a column says.
//
//declscope:shared // declared.go keeps those of a model
type tagField struct {
	// text reports that the terms match it: it is tagged text, prefix, or
	// fulltext.
	text           bool
	filters, sorts bool
}

// tagOptions are the options of a search tag, but for weight=N.
var tagOptions = []string{"text", "prefix", "fulltext", "filterable", "sortable"}

// readTag mirrors parseTag (search/tags.go:79): it reads the search tag of f, which
// is the key's column when key is true. It returns false, and adds the first of the
// tag's problems, when the framework refuses it.
//
//declscope:shared // declared.go reads each tag of a model with it
func (m *Model) readTag(f *types.Var, tag string, key bool) (tagField, bool) {
	refuse := func(format string, args ...any) (tagField, bool) {
		m.problem("%s.%s"+format, append([]any{m.tagged, f.Name()}, args...)...)

		return tagField{}, false
	}
	var read tagField
	weighted := false
	for option := range strings.SplitSeq(tag, ",") {
		option = strings.TrimSpace(option)
		switch option {
		case "text", "prefix", "fulltext":
			if read.text {
				return refuse("'s search tag has more than one of text, prefix, and fulltext: keep the one that says how the field matches")
			}
			read.text = true
		case "filterable":
			read.filters = true
		case "sortable":
			read.sorts = true
		default:
			weight, ok := strings.CutPrefix(option, "weight=")
			if n, err := strconv.Atoi(weight); !ok || err != nil || n < 1 {
				hint := ""
				if near := suggest.Nearest(option, tagOptions); near != "" {
					hint = suggest.Hint(near)
				}

				return refuse(" has the search tag option %q, which isn't one of text, prefix, fulltext, weight=N with N at least 1, filterable, and sortable%s", option, hint)
			}
			weighted = true
		}
	}
	basic, ok := tagValue(f.Type()).Underlying().(*types.Basic)
	switch {
	case key && read.text:
		return refuse(" is the model's key, which a search doesn't match as text: remove its text, prefix, or fulltext tag, and look a row up by its key in your handler when a query is an ID")
	case weighted && !read.text:
		return refuse(`'s search tag has a weight but no text, prefix, or fulltext: a weight ranks text matches, such as search:"text,weight=3"`)
	case read.text && (!ok || basic.Kind() != types.String):
		return refuse(" is tagged to match text, but it's a %s: tag a string field", f.Type())
	case !tagIndexable(f.Type()):
		return refuse(" is a %s, which an index can't hold: tag a string, number, bool, or time.Time field", f.Type())
	}

	return read, true
}

// tagValue returns t without its pointers, or a pointer type that leads back to
// itself.
func tagValue(t types.Type) types.Type {
	for seen := map[types.Type]bool{}; !seen[t]; {
		p, ok := t.Underlying().(*types.Pointer)
		if !ok {
			break
		}
		seen[t] = true
		t = p.Elem()
	}

	return t
}

// tagMarshaler is encoding.TextMarshaler, which time.Time implements too.
var tagMarshaler = func() *types.Interface {
	results := types.NewTuple(
		types.NewParam(token.NoPos, nil, "", types.NewSlice(types.Typ[types.Byte])),
		types.NewParam(token.NoPos, nil, "", types.Universe.Lookup("error").Type()),
	)
	method := types.NewFunc(token.NoPos, nil, "MarshalText", types.NewSignatureType(nil, nil, nil, nil, results, false))

	return types.NewInterfaceType([]*types.Func{method}, nil).Complete()
}()

// tagIndexable mirrors indexable (search/tags.go:150): it reports whether an index
// holds values of t.
func tagIndexable(t types.Type) bool {
	t = tagValue(t)
	if types.Implements(t, tagMarshaler) || types.Implements(types.NewPointer(t), tagMarshaler) {
		return true
	}
	basic, ok := t.Underlying().(*types.Basic)

	return ok && basic.Info()&(types.IsString|types.IsBoolean|types.IsInteger|types.IsFloat) != 0 && basic.Kind() != types.Uintptr
}
