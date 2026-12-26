// Package enum walks the types that ai makes a schema of, and reports the enums of ai
// tags that no answer passes, and the types that are read from text, which the schema
// asks for in another form. Line numbers are those of go.laravel.com v0.5.0.
//
// The values of an enum are strings, put on the node of the field itself
// (ai/schema.go:272), and compared with reflect.DeepEqual (:436). A number, a bool, or a
// list never equals a string. The values aren't trimmed, so a space around one stays in
// it.
//
// The walk mirrors buildSchemaNode. A type that the framework panics on when it makes
// the agent or the tool has a clear report already, and none here.
package enum

import (
	"go/ast"
	"go/types"
	"reflect"
	"regexp"
	"slices"
	"strconv"
	"strings"

	"golang.org/x/tools/go/analysis"
	"golang.org/x/tools/go/analysis/passes/inspect"
	"golang.org/x/tools/go/ast/inspector"
	"golang.org/x/tools/go/types/typeutil"

	"github.com/mpyw/laravel-go-lint/internal/ai/kept"
	"github.com/mpyw/laravel-go-lint/internal/hint"
	"github.com/mpyw/laravel-go-lint/internal/json/decode"
	"github.com/mpyw/laravel-go-lint/internal/json/encode"
	"github.com/mpyw/laravel-go-lint/internal/typename"
)

const pkg = "go.laravel.com/ai"

// A maker is a function that makes a schema of one of its type arguments, and lets the
// method that overrides names replace that schema.
type maker struct {
	arg      int
	override string
}

// makers are the functions that make a schema that the framework then holds answers, or
// the arguments of a tool call, to (ai/loop.go:1113, ai/tool.go:105).
var makers = map[string]maker{
	pkg + ".AgentOf":                     {0, "Schema"},
	pkg + ".Function":                    {0, "WithSchema"},
	pkg + ".Output":                      {0, "Schema"},
	pkg + ".Structured":                  {0, "Schema"},
	pkg + ".WithOutput":                  {0, "Schema"},
	"(" + pkg + ".Definition[T]).Output": {0, "Schema"},
	"(" + pkg + ".Pending[T]).Output":    {0, "Schema"},
}

// Run reports the enums of the types that the package gives to makers.
func Run(pass *analysis.Pass) {
	in := pass.ResultOf[inspect.Analyzer].(*inspector.Inspector)
	// A schema that replaces the one of the type may be given anywhere in the package.
	replaced := map[string]bool{}
	in.Preorder([]ast.Node{(*ast.SelectorExpr)(nil)}, func(n ast.Node) {
		if fn, ok := pass.TypesInfo.Uses[n.(*ast.SelectorExpr).Sel].(*types.Func); ok && fn.Pkg() != nil && fn.Pkg().Path() == pkg && fn.Signature().Recv() != nil {
			replaced[fn.Name()] = true
		}
	})
	keeper := kept.New(pass)
	in.Preorder([]ast.Node{(*ast.CallExpr)(nil)}, func(n ast.Node) {
		call := n.(*ast.CallExpr)
		fn := typeutil.StaticCallee(pass.TypesInfo, call)
		if fn == nil {
			return
		}
		m, ok := makers[fn.Origin().FullName()]
		if !ok || replaced[m.override] {
			return
		}
		fun := ast.Unparen(call.Fun)
		switch index := fun.(type) {
		case *ast.IndexExpr:
			fun = index.X
		case *ast.IndexListExpr:
			fun = index.X
		}
		// A maker is generic, so it is called by its name.
		fun = ast.Unparen(fun)
		id, _ := fun.(*ast.Ident)
		if sel, ok := fun.(*ast.SelectorExpr); ok {
			id = sel.Sel
		}
		args := pass.TypesInfo.Instances[id].TypeArgs
		w := walker{pass: pass, seen: map[string]bool{}}
		reports, _ := w.node(elem(args.At(m.arg)))
		if len(reports) == 0 || !keeper.Keeps(call) {
			return
		}
		for _, r := range reports {
			if r.fix != "" {
				r.words += ": " + r.fix
			}
			pass.ReportRangef(call.Fun, "%s", r.words)
		}
	})
}

type walker struct {
	pass *analysis.Pass
	// Seen holds the structs that the walk is in, by their words.
	seen  map[string]bool
	depth int
}

// A report is of one field. Fix is empty when no fix is certain.
type report struct {
	words, fix string
	// refused is whether the report says that an answer is refused.
	refused bool
}

// A property is a name in the schema of an object, with the reports of its value.
type property struct {
	name    string
	reports []report
}

// deepest is deeper than any type that a person writes.
const deepest = 100

// elem is what t points to, through each of its pointers, as far as it ends.
func elem(t types.Type) types.Type {
	for range deepest {
		p, ok := t.Underlying().(*types.Pointer)
		if !ok {
			break
		}
		t = p.Elem()
	}

	return t
}

// gives reports whether t gives its own schema.
func gives(t types.Type) bool { return provides(t) || provides(types.NewPointer(t)) }

// provides reports whether t is an ai.SchemaProvider: it has the method Schema() ai.Schema.
// The interface itself can't be looked up in the ai package. When the package doesn't
// import ai, go vet knows only the parts of ai that the package's imports refer to.
func provides(t types.Type) bool {
	method := types.NewMethodSet(t).Lookup(nil, "Schema")
	if method == nil {
		return false
	}
	signature := method.Obj().(*types.Func).Signature()
	if signature.Params().Len() != 0 || signature.Results().Len() != 1 {
		return false
	}
	result, ok := types.Unalias(signature.Results().At(0).Type()).(*types.Named)

	return ok && result.Obj().Name() == "Schema" && result.Obj().Pkg() != nil && result.Obj().Pkg().Path() == pkg
}

// node walks t as buildSchemaNode does (ai/schema.go:91), and returns the reports of the
// enums in it. It returns none, and false, when the framework doesn't make the schema, and for a
// type that holds a type parameter, which isn't known.
func (w *walker) node(t types.Type) ([]report, bool) {
	// A type that holds itself without a struct between, such as type Tree []Tree,
	// recurses until the stack overflows.
	w.depth++
	defer func() { w.depth-- }()
	if _, ok := types.Unalias(t).(*types.TypeParam); ok || w.depth > deepest {
		return nil, false
	}
	if gives(t) {
		// The framework calls Schema on a nil pointer for a method of the value, and
		// panics (ai/schema.go:93).
		p, ok := t.Underlying().(*types.Pointer)

		return nil, !ok || !provides(p.Elem())
	}
	switch u := t.Underlying().(type) {
	case *types.Pointer:
		return w.node(u.Elem())
	case *types.Basic:
		return nil, u.Info()&(types.IsString|types.IsBoolean|types.IsInteger|types.IsFloat) != 0 && u.Kind() != types.Uintptr
	case *types.Slice:
		if isByte(u.Elem()) {
			return nil, true
		}

		return w.node(u.Elem())
	case *types.Array:
		return w.node(u.Elem())
	case *types.Map:
		if key, ok := u.Key().Underlying().(*types.Basic); !ok || key.Info()&types.IsString == 0 {
			return nil, false
		}
		// The values of a map are never checked: validateNode goes into the properties
		// of an object and the items of a list alone (ai/schema.go:497, :512).
		reports, ok := w.node(u.Elem())

		return slices.DeleteFunc(reports, func(r report) bool { return r.refused }), ok
	case *types.Interface:
		return nil, true
	case *types.Struct:
		key := types.TypeString(t, nil)
		if isTime(t) || w.seen[key] {
			return nil, true
		}
		w.seen[key] = true
		defer delete(w.seen, key)
		var props []property
		if !w.fields(t, u, &props) {
			return nil, false
		}
		var reports []report
		for _, p := range props {
			reports = append(reports, p.reports...)
		}

		return reports, true
	}

	return nil, false
}

func isByte(t types.Type) bool {
	b, ok := t.Underlying().(*types.Basic)

	return ok && b.Kind() == types.Uint8
}

func isTime(t types.Type) bool { return isNamed(t, "time", "Time") }

// fields walks a struct as collectStructFields does (ai/schema.go:177), and adds its
// fields to props.
func (w *walker) fields(owner types.Type, s *types.Struct, props *[]property) bool {
	for i := range s.NumFields() {
		f := s.Field(i)
		if !f.Exported() {
			continue
		}
		tag := reflect.StructTag(s.Tag(i))
		json := tag.Get("json")
		if f.Embedded() {
			t := elem(f.Type())
			if inner, ok := t.Underlying().(*types.Struct); ok && json == "" {
				// The framework follows an embedded struct that holds itself until the
				// stack overflows.
				key := types.TypeString(t, nil)
				if w.seen[key] {
					return false
				}
				w.seen[key] = true
				ok = w.fields(t, inner, props)
				delete(w.seen, key)
				if !ok {
					return false
				}

				continue
			}
		}
		if json == "-" {
			continue
		}
		t := f.Type()
		name, options, _ := strings.Cut(json, ",")
		// An answer may leave out a pointer, and a field that JSON may omit (:197).
		optional := slices.ContainsFunc(strings.Split(options, ","), func(o string) bool { return o == "omitempty" || o == "omitzero" })
		if p, ok := t.Underlying().(*types.Pointer); ok {
			t, optional = p.Elem(), true
		}
		reports, ok := w.node(t)
		if !ok {
			return false
		}
		values, ok := parse(tag.Get("ai"))
		if !ok {
			return false
		}
		if required, said := override(tag.Get("ai")); said {
			optional = !required
		}
		if read, ok := w.text(owner, f, t, 0); ok && !optional {
			// What else is wrong in such a field says nothing: no answer gets there.
			reports = []report{read}
		} else if values != nil {
			reports = append(reports, w.enum(owner, f, t, values)...)
		}
		if name == "" {
			name = f.Name()
		}
		set(props, property{name, reports})
	}

	return true
}

// set puts p in the place of a property of its name, as the framework does
// (ai/schema.go:222): the last field counts. JSON may decode into the other one, so no
// change of the last field alone is certain to help.
func set(props *[]property, p property) {
	if i := slices.IndexFunc(*props, func(q property) bool { return q.name == p.name }); i >= 0 {
		*props = slices.Delete(*props, i, i+1)
		for j := range p.reports {
			p.reports[j].fix = ""
		}
	}
	*props = append(*props, p)
}

// enum reports the enum of a field of the type t.
func (w *walker) enum(owner types.Type, f *types.Var, t types.Type, values []string) []report {
	// The type itself gives a schema when what it points to does.
	kind := elem(t)
	if gives(kind) {
		return nil
	}
	field, at := f.Name(), f.Name()
	if named, ok := types.Unalias(owner).(*types.Named); ok {
		at = named.Obj().Name() + "." + field
	}
	// The tag of another module's type isn't the user's to change. One on a field whose
	// type an instantiation chooses, such as T, is there for the other instantiations too.
	ours := hint.Ours(w.pass, f.Pkg()) && types.Identical(f.Type(), f.Origin().Type())
	if !takesText(kind) {
		fix := ""
		if ours {
			fix = w.fix(kind)
		}
		of := types.TypeString(t, types.RelativeTo(w.pass.Pkg))

		return []report{{"every answer that sets " + at + " is refused, since an enum allows only strings and " + field + " is " + typename.WithArticle(of), fix, true}}
	}
	var spaced []string
	for _, v := range values {
		if strings.TrimSpace(v) != v {
			spaced = append(spaced, strconv.Quote(v))
		}
	}
	if len(spaced) == 0 {
		return nil
	}

	fix := ""
	if ours {
		fix = "remove the spaces around each |"
	}

	can := " can be "
	if len(spaced) == len(values) {
		can = " can only be "
	}

	return []report{{at + can + strings.Join(spaced, " or ") + ", with the spaces, since ai keeps them in an enum", fix, false}}
}

// takesText reports whether the schema of t lets a string through.
func takesText(t types.Type) bool {
	switch u := t.Underlying().(type) {
	case *types.Basic:
		return u.Info()&types.IsString != 0
	case *types.Interface:
		return true
	case *types.Slice:
		return isByte(u.Elem())
	}

	return isTime(t)
}

// fix says what to change for a field of the type t, which no string passes. It is empty
// when t would be refused, or not decode, without the enum too.
func (w *walker) fix(t types.Type) string {
	if w.special(t, map[string]bool{}) || encode.Find(t) != nil {
		return ""
	}
	var item types.Type
	switch u := t.Underlying().(type) {
	case *types.Basic:
		if u.Info()&types.IsBoolean == 0 {
			return "replace the enum with min and max"
		}
	case *types.Slice:
		item = u.Elem()
	case *types.Array:
		item = u.Elem()
	}
	if item == nil {
		return "remove the enum"
	}
	// A value of an enum is one word, which no item that is a list or an object is.
	if _, ok := item.Underlying().(*types.Basic); !ok {
		return ""
	}

	return "give the item a type of its own, with the enum in its Schema method"
}

// special reports whether a value of t, or one in it, is decoded by a method, such as a
// numeric.Decimal, which is a struct and is read from text. The schema that the framework
// makes of such a type is of its fields, and not of what the method reads.
func (w *walker) special(t types.Type, seen map[string]bool) bool {
	key := types.TypeString(t, nil)
	switch {
	case isTime(t) || gives(t) || seen[key]:
		return false
	case decode.Itself(t):
		return true
	}
	seen[key] = true
	switch u := t.Underlying().(type) {
	case *types.Pointer:
		return w.special(u.Elem(), seen)
	case *types.Slice:
		return w.special(u.Elem(), seen)
	case *types.Array:
		return w.special(u.Elem(), seen)
	case *types.Map:
		return w.special(u.Elem(), seen)
	case *types.Struct:
		for f := range u.Fields() {
			if f.Exported() && w.special(f.Type(), seen) {
				return true
			}
		}
	}

	return false
}

// text reports a field of the type t, or of a list with items of it, that is
// read from a string alone, and whose schema isn't that of a string: each string is
// refused (ai/schema.go:452), and what the schema asks for doesn't decode
// (ai/loop.go:1113). The report is false for a type that gives its own schema.
func (w *walker) text(owner types.Type, f *types.Var, t types.Type, depth int) (report, bool) {
	if depth > deepest || gives(t) || isTime(t) {
		return report{}, false
	}
	// numeric.Decimal reads a number too, and no other JSON (numeric/numeric.go:324).
	decimal := isNamed(t, "go.laravel.com/numeric", "Decimal")
	asked := ""
	switch u := t.Underlying().(type) {
	case *types.Pointer:
		return w.text(owner, f, u.Elem(), depth+1)
	case *types.Struct:
		asked = "an object"
	case *types.Array:
		asked = "a list"
		if !decimal && !decode.OnlyText(t) {
			return w.text(owner, f, u.Elem(), depth+1)
		}
	case *types.Slice:
		if isByte(u.Elem()) {
			return report{}, false
		}
		asked = "a list"
		if !decode.OnlyText(t) {
			return w.text(owner, f, u.Elem(), depth+1)
		}
	case *types.Map:
		// The values of a map aren't checked, so a string passes there.
		asked = "an object"
	case *types.Basic:
		switch {
		case u.Info()&types.IsBoolean != 0:
			asked = "a boolean"
		case u.Info()&(types.IsInteger|types.IsFloat) != 0:
			asked = "a number"
		}
	}
	if asked == "" || !decimal && !decode.OnlyText(t) {
		return report{}, false
	}
	at := f.Name()
	if named, ok := types.Unalias(owner).(*types.Named); ok {
		at = named.Obj().Name() + "." + at
	}
	of := types.TypeString(t, func(p *types.Package) string {
		if p == w.pass.Pkg {
			return ""
		}

		return p.Name()
	})
	// An empty list or map passes.
	sets := "sets "
	if depth > 0 && !pointed(f.Type(), t) {
		sets = "puts a value in "
	}
	words := "every answer that " + sets + at + " is refused, since ai asks the model for " + asked + ", which " + of + " can't read"
	fix := ""
	switch named, ok := types.Unalias(t).(*types.Named); {
	case ok && hint.Ours(w.pass, named.Obj().Pkg()):
		fix = "give " + of + " a Schema method that returns the schema of a string"
	case hint.Ours(w.pass, f.Pkg()) && types.Identical(f.Type(), t) && types.Identical(f.Type(), f.Origin().Type()):
		fix = "make " + f.Name() + " a string, and parse it"
	}

	return report{words, fix, true}, true
}

// pointed reports whether u is what field points to.
func pointed(field, u types.Type) bool { return types.Identical(elem(field), u) }

func isNamed(t types.Type, path, name string) bool {
	named, ok := types.Unalias(t).(*types.Named)

	return ok && named.Obj().Name() == name && named.Obj().Pkg() != nil && named.Obj().Pkg().Path() == path
}

// parse reads an ai tag as applyAITag does (ai/schema.go:247), and returns the values of
// its enum, the last one when there are several. It reports false for a tag that the
// framework panics on.
func parse(tag string) ([]string, bool) {
	var values []string
	for part := range strings.SplitSeq(strings.TrimSpace(tag), ",") {
		part = strings.TrimSpace(part)
		if part == "" {
			continue
		}
		key, val, has := strings.Cut(part, "=")
		val = strings.TrimSpace(val)
		switch strings.TrimSpace(key) {
		case "required", "optional":
		case "enum":
			if !has || val == "" {
				return nil, false
			}
			values = strings.Split(val, "|")
		case "pattern":
			if _, err := regexp.Compile(val); !has || val == "" || err != nil {
				return nil, false
			}
		case "min", "max":
			if _, err := strconv.ParseFloat(val, 64); !has || err != nil {
				return nil, false
			}
		case "min_len", "max_len":
			if n, err := strconv.Atoi(val); err != nil || n < 0 {
				return nil, false
			}
		default:
			return nil, false
		}
	}

	return slices.Clip(values), true
}

// override returns whether an ai tag says that its field is required, and whether it
// says either that or that the field is optional. The last word counts.
func override(tag string) (required, said bool) {
	for part := range strings.SplitSeq(tag, ",") {
		switch key, _, _ := strings.Cut(part, "="); strings.TrimSpace(key) {
		case "required":
			required, said = true, true
		case "optional":
			required, said = false, true
		}
	}

	return required, said
}
