// Package prop reports the props that no Inertia page can render: a function
// that the framework doesn't call, such as func(r *web.Request) (Stats, error),
// a prop called head, whose name is the framework's own, a scroll prop that
// isn't a page of items, and a page that isn't a struct.
package prop

import (
	"cmp"
	"go/ast"
	"go/constant"
	"go/token"
	"go/types"
	"maps"
	"reflect"
	"slices"
	"strings"

	"golang.org/x/tools/go/analysis"
	"golang.org/x/tools/go/analysis/passes/inspect"
	"golang.org/x/tools/go/ast/inspector"
	"golang.org/x/tools/go/types/typeutil"

	"github.com/mpyw/laravel-go-lint/internal/hint"
	"github.com/mpyw/laravel-go-lint/internal/model/schema"
	"github.com/mpyw/laravel-go-lint/internal/typename"
)

const inertia = "go.laravel.com/inertia."

// structFormat is the framework's words for a page that isn't a struct (pageProps,
// inertia/page.go:102).
const structFormat = "RenderPage needs a struct Page, not %s"

// The words for a scroll prop without ScrollMetadata are ours, since the
// framework's name the prop, which the call doesn't show.
const scrollFormat = "a page with this scroll prop fails to render, since %s isn't a paginator: give inertia.Scroll what a query's CursorPaginate returns"

// headFormat is the framework's words for a prop called head (guardHead,
// inertia/inertia.go:265), of the page or a shared one. inertia.Share panics with
// the same words after its name (inertia/page.go:370).
const headFormat = `the %s prop %q would replace the page's head, which Laravel sends as the prop "head": rename it`

// The words for a function that the framework doesn't call. They are ours: the
// framework only says that the page's props can't encode, in words of
// encoding/json/v2, one of which it picks at random as the program starts. The fix, when
// one is certain, comes after a colon.
const (
	functionFormat = "a page with this prop fails to render, since Laravel can't call a %s"
	functionFix    = ": make it a func(context.Context) (%s, error)"
	fieldFormat    = "a page with this %s fails to render, since Laravel can't call its field %s, a %s"
	fieldFix       = ": declare %s as func(context.Context) (%s, error)"
	// form ends the cause where there is no fix, which would show it.
	form = ", but only a func(context.Context) (T, error)"
)

// Run reports the props of a package that fail each page that has them. It
// reads only those that the framework is certain to get: the literals given to
// inertia.Render and returned by the Share function of an inertia.Middleware, the
// fields of the page given to inertia.RenderPage, and the values given to
// inertia.Share and to the functions that make a *inertia.Prop.
func Run(pass *analysis.Pass) {
	c := checker{pass, map[*ast.BlockStmt]bool{}}
	in := pass.ResultOf[inspect.Analyzer].(*inspector.Inspector)
	in.Preorder([]ast.Node{(*ast.CallExpr)(nil), (*ast.CompositeLit)(nil)}, func(n ast.Node) {
		switch n := n.(type) {
		case *ast.CallExpr:
			c.call(n)
		case *ast.CompositeLit:
			c.middleware(n)
		}
	})
}

type checker struct {
	*analysis.Pass
	// read holds the bodies of the Share functions already read, since two
	// middleware may have one.
	read map[*ast.BlockStmt]bool
}

func (c checker) call(call *ast.CallExpr) {
	fn := typeutil.StaticCallee(c.TypesInfo, call)
	if fn == nil {
		return
	}
	name, _ := strings.CutPrefix(fn.FullName(), inertia)
	switch name {
	case "Render":
		// A later argument replaces the props of an earlier one.
		later := map[string]bool{}
		for _, props := range slices.Backward(call.Args[1:]) {
			c.props(props, "page", later)
		}
	case "RenderPage":
		c.page(call.Args[0])
	case "Share":
		// One call may give all the arguments, as in inertia.Share(tenant(r)).
		if len(call.Args) == 3 {
			if name, _ := c.constant(call.Args[1]); isHead(name) {
				c.ReportRangef(call.Args[1], "inertia.Share: "+headFormat, "shared", name)
			}
			c.value(call.Args[2])
		}
	case "Always", "Merge", "DeepMerge", "Once", "Live":
		c.value(call.Args[0])
	case "Scroll":
		c.scroll(call.Args[0])
	}
}

// middleware reads the props that the Share function of lit returns, when lit is
// an inertia.Middleware whose Share is a literal or a function of this package. No
// other field takes a function with two results.
func (c checker) middleware(lit *ast.CompositeLit) {
	if !typename.Is(c.TypesInfo.TypeOf(lit), inertia+"Middleware") {
		return
	}
	for _, field := range lit.Elts {
		if named, ok := field.(*ast.KeyValueExpr); ok {
			field = named.Value
		}
		body := c.body(field)
		if body == nil || c.read[body] {
			continue
		}
		c.read[body] = true
		ast.Inspect(body, func(n ast.Node) bool {
			result, ok := n.(*ast.ReturnStmt)
			if ok && len(result.Results) == 2 && c.TypesInfo.Types[result.Results[1]].IsNil() {
				c.props(result.Results[0], "shared", map[string]bool{})
			}
			_, nested := n.(*ast.FuncLit)

			return !nested
		})
	}
}

// body returns the body of the function that e is, or nil when this package
// doesn't show it.
func (c checker) body(e ast.Expr) *ast.BlockStmt {
	var name *ast.Ident
	switch e := ast.Unparen(e).(type) {
	case *ast.FuncLit:
		return e.Body
	case *ast.Ident:
		name = e
	case *ast.SelectorExpr:
		name = e.Sel
	default:
		return nil
	}
	fn, ok := c.TypesInfo.Uses[name].(*types.Func)
	if !ok {
		return nil
	}
	for _, file := range c.Files {
		for _, decl := range file.Decls {
			if decl, ok := decl.(*ast.FuncDecl); ok && c.TypesInfo.Defs[decl.Name] == fn {
				return decl.Body
			}
		}
	}

	return nil
}

// anyMap is map[string]any.
var anyMap = types.NewMap(types.Typ[types.String], types.NewInterfaceType(nil, nil))

// props reads the props of e, when it is a literal of one of the two types whose
// values the framework takes as props (asMap, inertia/resolve.go:269). kind is
// "page" or "shared", or "" for props inside others, where head is a name like
// any other. It skips the values of the names in later, and adds its own names.
func (c checker) props(e ast.Expr, kind string, later map[string]bool) {
	lit, ok := ast.Unparen(e).(*ast.CompositeLit)
	if t := c.TypesInfo.TypeOf(e); !ok || !typename.Is(t, inertia+"Props") && !types.Identical(t, anyMap) {
		return
	}
	for _, prop := range lit.Elts {
		prop := prop.(*ast.KeyValueExpr)
		name, known := c.constant(prop.Key)
		if kind != "" && isHead(name) {
			c.ReportRangef(prop.Key, headFormat, kind, name)
		}
		if known && later[name] {
			continue
		}
		later[name] = known
		c.value(prop.Value)
	}
}

// constant returns the text of e, and whether it is a constant.
func (c checker) constant(e ast.Expr) (string, bool) {
	value := c.TypesInfo.Types[e].Value
	if value == nil {
		return "", false
	}

	return constant.StringVal(value), true
}

// isHead mirrors isHeadProp (inertia/inertia.go:259).
func isHead(name string) bool {
	return name == "head" || strings.HasPrefix(name, "head.")
}

// value reports e when it is a function that the framework doesn't call, and reads
// the props in it when it is a literal of props.
func (c checker) value(e ast.Expr) {
	c.props(e, "", map[string]bool{})
	if t := c.TypesInfo.TypeOf(e); neverCalled(t) {
		c.function(e, t, loaded(t))
	}
}

// scroll is value for a scroll prop. The page fails for a function that Laravel calls too
// when what it gives isn't a page of items (inertia/resolve.go:210), so that has no fix.
func (c checker) scroll(e ast.Expr) {
	c.props(e, "", map[string]bool{})
	if t := c.TypesInfo.TypeOf(e); neverCalled(t) {
		value := loaded(t)
		if value != nil && types.NewMethodSet(value).Lookup(nil, "ScrollMetadata") == nil {
			value = nil
		}
		c.function(e, t, value)
	} else if neverPaged(t) {
		what := any(t)
		if name := schema.TypeWords("%s", t); name != "" {
			what = typename.WithArticle(name)
		}
		c.words(e, "", scrollFormat, what)
	}
}

// neverPaged reports whether a value of type t is certain to be no page of items
// when a scroll prop is resolved (inertia/resolve.go:210). A value of an interface
// or of a type parameter may be one, a function is called first, and a *inertia.Prop
// takes part as itself.
func neverPaged(t types.Type) bool {
	switch t.Underlying().(type) {
	case *types.Interface, *types.Signature:
		return false
	}
	if typename.Is(t, "*"+inertia+"Prop") {
		return false
	}
	found := types.NewMethodSet(t).Lookup(nil, "ScrollMetadata")
	if found == nil {
		return true
	}
	sig := found.Type().(*types.Signature)

	return sig.Params().Len() != 0 || sig.Results().Len() != 1 || !typename.Is(sig.Results().At(0).Type(), "go.laravel.com/pagination.ScrollMetadata")
}

// function reports the function e of type t. value is what one that Laravel calls has to
// give in its place, or nil when that isn't known.
func (c checker) function(e ast.Expr, t, value types.Type) {
	fix := form
	if value != nil {
		fix = schema.TypeWords(functionFix, value)
	}
	c.words(e, fix, functionFormat, t)
}

// page reports the fields of the page e that fail its render.
func (c checker) page(e ast.Expr) {
	t := c.TypesInfo.TypeOf(e)
	if notStruct(e, t) {
		c.words(e, "", structFormat, t)
	}
	if pointer, ok := t.Underlying().(*types.Pointer); ok {
		t = pointer.Elem()
	}
	fields := fieldsOf(t)
	for _, name := range slices.Sorted(maps.Keys(fields)) {
		f := fields[name]
		if f.omitted {
			continue
		}
		if isHead(name) {
			c.ReportRangef(e, headFormat, "page", name)
		}
		if neverCalled(f.of.Type()) {
			c.words(e, c.redeclared(t, f), fieldFormat, t, f.of.Name(), f.of.Type())
		}
	}
}

// notStruct reports whether the page e of type t is certain to make RenderPage
// panic: it isn't a struct, or a pointer to one that isn't a struct and that the
// expression shows not to be nil, since a nil pointer gives no props. A nil page
// panics too, but in Go's words, before the framework looks at its type
// (inertia/page.go:89).
func notStruct(e ast.Expr, t types.Type) bool {
	switch u := t.Underlying().(type) {
	case *types.Struct, *types.Interface:
		return false
	case *types.Basic:
		return u.Kind() != types.UntypedNil
	case *types.Pointer:
		unary, ok := ast.Unparen(e).(*ast.UnaryExpr)
		if !ok || unary.Op != token.AND {
			return false
		}
		t = u.Elem()
		if _, ok := t.Underlying().(*types.Struct); ok {
			return false
		}
	}
	_, open := types.Unalias(t).(*types.TypeParam)

	return !open
}

// A field is one of a page's struct that gives a prop.
type field struct {
	of *types.Var
	// in is the struct type that declares it: the page's, or one that it embeds.
	in types.Type
	// omitted is whether the page may lack the prop, since the field's zero
	// value gives none.
	omitted bool
}

// fieldsOf returns the fields of the page type t by the name of their prop, as
// collectStructProps does (inertia/page.go:113). A later field replaces an
// earlier one of its name. It reads the json tag in its own way, which is neither
// that of encoding/json nor that of a form. It returns none when t isn't a
// struct, or embeds a pointer, which gives no props when it is nil.
func fieldsOf(t types.Type) map[string]field {
	fields := map[string]field{}
	if _, ok := t.Underlying().(*types.Struct); !ok || !collect(fields, t) {
		return nil
	}

	return fields
}

// collect adds the fields of the struct type t, and reports false for an embedded
// pointer.
func collect(fields map[string]field, t types.Type) bool {
	s := t.Underlying().(*types.Struct)
	for i := range s.NumFields() {
		f := s.Field(i)
		tag := reflect.StructTag(s.Tag(i)).Get("json")
		name, options, _ := strings.Cut(tag, ",")
		inlined := f.Embedded() && name == ""
		_, isStruct := f.Type().Underlying().(*types.Struct)
		if tag == "-" {
			continue
		}
		if inlined && isStruct {
			if !collect(fields, f.Type()) {
				return false
			}
			continue
		}
		if !f.Exported() {
			continue
		}
		if _, ok := f.Type().Underlying().(*types.Pointer); ok && inlined {
			return false
		}
		fields[cmp.Or(name, f.Name())] = field{f, t, strings.Contains(options, "omitzero") || strings.Contains(options, "omitempty")}
	}

	return true
}

// words reports a message that names types, with fix at its end, unless the text of one
// of the types isn't known.
func (c checker) words(at ast.Expr, fix, format string, args ...any) {
	if words := schema.TypeWords(format, args...); words != "" {
		c.ReportRangef(at, "%s", words+fix)
	}
}

// redeclared is the fix for the field f of the page type t, or the form that the field
// needs when there is no fix: the field is of another
// module, of a generic type, whose other instances need its type, or embedded, or loaded
// can't tell what the function gives.
func (c checker) redeclared(t types.Type, f field) string {
	value := loaded(f.of.Type())
	if value == nil || f.of.Embedded() || f.of.Origin() != f.of || !hint.Ours(c.Pass, f.of.Pkg()) {
		return form
	}

	name := f.of.Name()
	if !types.Identical(f.in, t) {
		name += schema.TypeWords(" of %s", f.in)
	}

	return schema.TypeWords(fieldFix, name, value)
}

// loaded returns the type of the value that a function of type t gives for its prop: that
// of its one result that isn't an error. It returns nil when it has none or several. It
// does also for a function that returns a function, which the call that gives it as a prop
// may have to call first.
func loaded(t types.Type) types.Type {
	var value types.Type
	for result := range t.Underlying().(*types.Signature).Results().Variables() {
		if types.Implements(result.Type(), errorType) {
			continue
		}
		if value != nil {
			return nil
		}
		value = result.Type()
	}
	if value != nil {
		if _, ok := value.Underlying().(*types.Signature); ok {
			return nil
		}
	}

	return value
}

var errorType = types.Universe.Lookup("error").Type().Underlying().(*types.Interface)

// neverCalled reports whether the values of t are functions that the framework
// doesn't call (asFunc, inertia/resolve.go:240), and that JSON can't hold. A type
// with methods may encode itself.
func neverCalled(t types.Type) bool {
	sig, ok := t.Underlying().(*types.Signature)
	if !ok || types.NewMethodSet(types.NewPointer(t)).Len() > 0 {
		return false
	}

	return sig.Params().Len() != 1 || !typename.Is(sig.Params().At(0).Type(), "context.Context") ||
		sig.Results().Len() != 2 || !typename.Is(sig.Results().At(1).Type(), "error")
}
