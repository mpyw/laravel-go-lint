// Package enum reports the enums of ai tags that no answer passes. Line numbers are
// those of go.laravel.com v0.5.0.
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
	// A schema that replaces the one of the type may be given anywhere.
	replaced := map[string]bool{}
	in.Preorder([]ast.Node{(*ast.SelectorExpr)(nil)}, func(n ast.Node) {
		if fn, ok := pass.TypesInfo.Uses[n.(*ast.SelectorExpr).Sel].(*types.Func); ok && fn.Pkg() != nil && fn.Pkg().Path() == pkg && fn.Signature().Recv() != nil {
			replaced[fn.Name()] = true
		}
	})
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
		w := walker{pass: pass, provider: provider(fn.Pkg()), seen: map[string]bool{}}
		if w.node(elem(args.At(m.arg))) {
			for _, words := range w.reports {
				pass.ReportRangef(call.Fun, "%s", words)
			}
		}
	})
}

// provider is ai.SchemaProvider, of the ai package.
func provider(ai *types.Package) *types.Interface {
	return ai.Scope().Lookup("SchemaProvider").Type().Underlying().(*types.Interface)
}

type walker struct {
	pass     *analysis.Pass
	provider *types.Interface
	// Seen holds the structs that the walk is in, by their words.
	seen    map[string]bool
	depth   int
	reports []string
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
func (w *walker) gives(t types.Type) bool {
	return types.Implements(t, w.provider) || types.Implements(types.NewPointer(t), w.provider)
}

// node walks t as buildSchemaNode does (ai/schema.go:91), and reports whether the
// framework makes the schema. A type that holds a type parameter isn't known.
func (w *walker) node(t types.Type) bool {
	// A type that holds itself without a struct between, such as type Tree []Tree,
	// recurses until the stack overflows.
	w.depth++
	defer func() { w.depth-- }()
	if _, ok := types.Unalias(t).(*types.TypeParam); ok || w.depth > deepest {
		return false
	}
	if w.gives(t) {
		// The framework calls Schema on a nil pointer for a method of the value, and
		// panics (ai/schema.go:93).
		p, ok := t.Underlying().(*types.Pointer)

		return !ok || !types.Implements(p.Elem(), w.provider)
	}
	switch u := t.Underlying().(type) {
	case *types.Pointer:
		return w.node(u.Elem())
	case *types.Basic:
		return u.Info()&(types.IsString|types.IsBoolean|types.IsInteger|types.IsFloat) != 0 && u.Kind() != types.Uintptr
	case *types.Slice:
		if isByte(u.Elem()) {
			return true
		}

		return w.node(u.Elem())
	case *types.Array:
		return w.node(u.Elem())
	case *types.Map:
		key, ok := u.Key().Underlying().(*types.Basic)

		return ok && key.Info()&types.IsString != 0 && w.node(u.Elem())
	case *types.Interface:
		return true
	case *types.Struct:
		key := types.TypeString(t, nil)
		if isTime(t) || w.seen[key] {
			return true
		}
		w.seen[key] = true
		defer delete(w.seen, key)

		return w.fields(t, u)
	}

	return false
}

func isByte(t types.Type) bool {
	b, ok := t.Underlying().(*types.Basic)

	return ok && b.Kind() == types.Uint8
}

func isTime(t types.Type) bool {
	named, ok := types.Unalias(t).(*types.Named)

	return ok && named.Obj().Name() == "Time" && named.Obj().Pkg() != nil && named.Obj().Pkg().Path() == "time"
}

// fields walks a struct as collectStructFields does (ai/schema.go:177).
func (w *walker) fields(owner types.Type, s *types.Struct) bool {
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
				ok = w.fields(t, inner)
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
		if p, ok := t.Underlying().(*types.Pointer); ok {
			t = p.Elem()
		}
		if !w.node(t) {
			return false
		}
		values, ok := parse(tag.Get("ai"))
		if !ok {
			return false
		}
		if values != nil {
			w.enum(owner, f.Name(), t, values)
		}
	}

	return true
}

// enum reports the enum of a field of the type t.
func (w *walker) enum(owner types.Type, field string, t types.Type, values []string) {
	// The type itself gives a schema when what it points to does.
	kind := elem(t)
	if w.gives(kind) {
		return
	}
	at := field
	if named, ok := types.Unalias(owner).(*types.Named); ok {
		at = named.Obj().Name() + "." + field
	}
	var fix string
	switch u := kind.Underlying().(type) {
	case *types.Basic:
		switch {
		case u.Info()&types.IsString != 0:
		case u.Info()&types.IsBoolean != 0:
			fix = "remove the enum"
		default:
			fix = "use min and max in place of the enum, or make " + field + " a string"
		}
	case *types.Interface:
	case *types.Slice:
		if !isByte(u.Elem()) {
			fix = "move the enum to a type of the item's own with a Schema method"
		}
	case *types.Array:
		fix = "move the enum to a type of the item's own with a Schema method"
	case *types.Struct:
		if !isTime(kind) {
			fix = "remove the enum"
		}
	default:
		fix = "remove the enum"
	}
	if fix != "" {
		of := types.TypeString(t, types.RelativeTo(w.pass.Pkg))
		w.reports = append(w.reports, "every answer that sets "+at+" is refused, since the values of an enum are strings and "+field+" has the type "+of+": "+fix)

		return
	}
	var spaced []string
	for _, v := range values {
		if strings.TrimSpace(v) != v {
			spaced = append(spaced, strconv.Quote(v))
		}
	}
	if len(spaced) > 0 {
		w.reports = append(w.reports, "the enum of "+at+" allows "+strings.Join(spaced, " and ")+", since ai splits it at | without trimming: remove the spaces around each |")
	}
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
