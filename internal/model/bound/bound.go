// Package bound reports a request that is read into a model which the program then writes,
// so that the request chooses the model's ID. The framework says nothing. Line numbers are
// those of go.laravel.com v0.5.0.
//
// A request sets each field that JSON shows (web/bind.go:48, web/body.go:104).
// model.Create stores an ID that isn't zero (model/write.go:262), and Save, Update, and
// Delete find their row by it (model/write.go:278, :319, :437). docs/models.md:858 says
// never to validate a request into a model.
//
// The other columns that a request can set may be meant, as in the form of an admin. An ID
// is hardly ever, but for one that the client makes, such as a UUID.
package bound

import (
	"go/ast"
	"go/types"
	"reflect"
	"slices"
	"strings"

	"golang.org/x/tools/go/analysis"
	"golang.org/x/tools/go/analysis/passes/inspect"
	"golang.org/x/tools/go/ast/inspector"
	"golang.org/x/tools/go/types/typeutil"

	"github.com/mpyw/laravel-go-lint/internal/model/schema"
	"github.com/mpyw/laravel-go-lint/internal/queue/dispatch"
)

const (
	framework = "go.laravel.com/"
	request   = "(*go.laravel.com/web.Request)."

	created = "the request can choose the ID of the row that model.%s stores, since %s reads %q into the %s: read the request into a struct that has only the fields it may set, %sand copy them into a %[4]s"
	loaded  = "the request can choose the row that model.%s %s, since %s reads %q into the %s that was loaded: read the request into a struct that has only the fields it may set, %sand copy them into the %[5]s"
)

// A Ruled is a fact of a method of a form, such as Rules, that names an ID. It may refuse
// one that the request sends.
type Ruled struct{}

// AFact marks Ruled as an analysis fact.
func (*Ruled) AFact() {}

func (*Ruled) String() string { return "names an ID" }

// methods are those of a form that the framework calls.
var methods = []string{"Authorize", "Rules"}

// Reports are the reports on a package.
type Reports []analysis.Diagnostic

// Analyzer records the Ruled methods of each package, and gives its Reports.
var Analyzer = &analysis.Analyzer{
	Name:     "laravelboundids",
	Doc:      "find the models that a request is read into, and the methods of forms that have a rule for an ID",
	Requires: []*analysis.Analyzer{inspect.Analyzer},
	Run: func(pass *analysis.Pass) (any, error) {
		in := pass.ResultOf[inspect.Analyzer].(*inspector.Inspector)
		in.Preorder([]ast.Node{(*ast.FuncDecl)(nil)}, func(n ast.Node) {
			decl := n.(*ast.FuncDecl)
			if decl.Recv != nil && slices.Contains(methods, decl.Name.Name) && names(decl, "ID") {
				pass.ExportObjectFact(pass.TypesInfo.Defs[decl.Name], &Ruled{})
			}
		})

		return read(pass, in), nil
	},
	FactTypes:  []analysis.Fact{new(Ruled)},
	ResultType: reflect.TypeFor[Reports](),
}

// Run reports each request that is read into a model whose ID it then chooses, at the call
// that reads it, since the type there is what has to change.
func Run(pass *analysis.Pass) {
	for _, d := range pass.ResultOf[Analyzer].(Reports) {
		pass.Report(d)
	}
}

// names reports whether code has a selector called name.
func names(code ast.Node, name string) bool {
	found := false
	ast.Inspect(code, func(n ast.Node) bool {
		selector, ok := n.(*ast.SelectorExpr)
		found = found || ok && selector.Sel.Name == name

		return !found
	})

	return found
}

// takers are the methods of web.Request that read a request into a value, by the argument
// that points to it, or -1 when the method makes the value.
var takers = map[string]int{
	request + "Bind":            -1,
	request + "BindInto":        0,
	request + "JSON":            -1,
	request + "JSONInto":        0,
	request + "Validate":        -1,
	request + "ValidateInto":    0,
	request + "ValidateIn":      -1,
	request + "ValidateIntoBag": 1,
}

// writers are the functions of the model package that write a model by its ID, with the
// place of the model in their arguments. does is what a loaded model is given to them for.
var writers = map[string]struct {
	model int
	does  string
}{
	"go.laravel.com/model.Create":        {1, ""},
	"go.laravel.com/model.CreateRelated": {2, ""},
	"go.laravel.com/model.Save":          {1, "writes"},
	"go.laravel.com/model.Update":        {1, "writes"},
	"go.laravel.com/model.Delete":        {1, "deletes"},
}

// read gives the reports on a package. A test may send an ID on purpose, so one has none.
func read(pass *analysis.Pass, in *inspector.Inspector) (reports Reports) {
	in.WithStack([]ast.Node{(*ast.CallExpr)(nil)}, func(n ast.Node, push bool, stack []ast.Node) bool {
		if push && !dispatch.InTest(pass, n.Pos()) {
			if words := wordsOf(pass, n.(*ast.CallExpr), stack); words != "" {
				reports = append(reports, analysis.Diagnostic{Pos: n.Pos(), End: n.End(), Message: words})
			}
		}

		return true
	})

	return reports
}

// wordsOf is the report on a call that reads a request, or "".
func wordsOf(pass *analysis.Pass, call *ast.CallExpr, stack []ast.Node) string {
	fn := typeutil.StaticCallee(pass.TypesInfo, call)
	if fn == nil {
		return ""
	}
	at, ok := takers[fn.FullName()]
	if !ok {
		return ""
	}
	code := functionAround(stack)
	v, fresh := given(pass.TypesInfo, code, call, at, stack)
	if v == nil {
		return ""
	}
	key, ok := keyOf(pass, v.Type())
	if !ok || fresh && !key.numbered {
		return ""
	}
	writer := writerOf(pass.TypesInfo, code, call, v)
	if writer == "" || (writers[writer].does == "") != fresh {
		return ""
	}
	name, model := strings.TrimPrefix(writer, "go.laravel.com/model."), modelOf(v.Type())
	if fresh {
		return schema.TypeWords(created, name, fn.Name(), key.name, model, key.moved(model))
	}

	return schema.TypeWords(loaded, name, writers[writer].does, fn.Name(), key.name, model, key.moved(model))
}

// functionAround gives the innermost function that holds the last node of stack.
func functionAround(stack []ast.Node) ast.Node {
	around := stack[0]
	for _, n := range stack {
		switch n.(type) {
		case *ast.FuncDecl, *ast.FuncLit:
			around = n
		}
	}

	return around
}

// given finds the variable that call reads the request into, and whether it holds a new
// model, not one that the framework loaded. It is nil when that isn't known.
func given(info *types.Info, code ast.Node, call *ast.CallExpr, at int, stack []ast.Node) (v *types.Var, fresh bool) {
	if at < 0 {
		assignment, ok := stack[len(stack)-2].(*ast.AssignStmt)
		if !ok || len(assignment.Lhs) != 2 {
			return nil, false
		}

		return variableOf(info, assignment.Lhs[0]), true
	}
	// A method expression has the request first, and has no report.
	if selector, ok := ast.Unparen(call.Fun).(*ast.SelectorExpr); !ok || info.Selections[selector].Kind() != types.MethodVal || len(call.Args) <= at {
		return nil, false
	}
	v = variableOf(info, call.Args[at])
	if v == nil {
		return nil, false
	}
	fresh, ok := origin(info, code, v)
	if !ok {
		return nil, false
	}

	return v, fresh
}

// variableOf gives the variable that e is, or is the address of, or nil.
func variableOf(info *types.Info, e ast.Expr) *types.Var {
	e = ast.Unparen(e)
	if address, ok := e.(*ast.UnaryExpr); ok {
		e = ast.Unparen(address.X)
	}
	id, ok := e.(*ast.Ident)
	if !ok {
		return nil
	}
	v, _ := info.ObjectOf(id).(*types.Var)

	return v
}

// origin reports whether v is declared in code as a new model, and not as one that a
// function of the framework gives. ok is false for any other, such as a parameter.
func origin(info *types.Info, code ast.Node, v *types.Var) (fresh, ok bool) {
	ast.Inspect(code, func(n ast.Node) bool {
		switch n := n.(type) {
		case *ast.ValueSpec:
			if len(n.Values) == 0 && len(n.Names) == 1 && info.Defs[n.Names[0]] == v {
				_, pointer := v.Type().Underlying().(*types.Pointer)
				fresh, ok = true, !pointer
			}
		case *ast.AssignStmt:
			for i, target := range n.Lhs {
				if id, isName := target.(*ast.Ident); isName && info.Defs[id] == v {
					fresh, ok = made(info, n.Rhs[min(i, len(n.Rhs)-1)])
				}
			}
		}

		return true
	})

	return fresh, ok
}

// made reports whether e is a new model, and not one that a function of the framework
// gives. ok is false for any other.
func made(info *types.Info, e ast.Expr) (fresh, ok bool) {
	e = ast.Unparen(e)
	if address, isAddress := e.(*ast.UnaryExpr); isAddress {
		e = ast.Unparen(address.X)
	}
	switch e := e.(type) {
	case *ast.CompositeLit:
		return true, true
	case *ast.CallExpr:
		if info.Types[e.Fun].IsBuiltin() {
			return true, true
		}

		return false, ours(info, e)
	}

	return false, false
}

// ours reports whether call is of a function of the framework.
func ours(info *types.Info, call *ast.CallExpr) bool {
	fn := typeutil.StaticCallee(info, call)

	return fn != nil && fn.Pkg() != nil && strings.HasPrefix(fn.Pkg().Path(), framework)
}

// A key is the ID of a model that a request can set.
type key struct {
	// name is what the request calls it.
	name string
	// numbered is whether the database gives a new row its ID. A client may make another
	// key, such as a UUID, on purpose.
	numbered bool
	// methods are those of a form that the model has.
	methods []string
}

// moved asks for the methods of the model that decide what a request may hold: without them,
// the new struct would take anything from anyone.
func (k key) moved(model types.Type) string {
	if len(k.methods) == 0 {
		return ""
	}
	noun := "method"
	if len(k.methods) > 1 {
		noun = "methods"
	}

	return schema.TypeWords("with the "+strings.Join(k.methods, " and ")+" "+noun+" of %s, ", model)
}

// modelOf is the type that t is, or points to.
func modelOf(t types.Type) types.Type {
	if pointer, ok := t.Underlying().(*types.Pointer); ok {
		return types.Unalias(pointer.Elem())
	}

	return types.Unalias(t)
}

// keyOf reads the ID of the model that t is, or points to. It reports false when no
// request can set it, or when that isn't known, as when a rule of the model names it, or a
// hook may change it.
func keyOf(pass *analysis.Pass, t types.Type) (k key, ok bool) {
	model, ok := modelOf(t).(*types.Named)
	if !ok || model.TypeArgs().Len() > 0 || schema.HasTypeParam(model) || !schema.TypeSpellable(model) {
		return key{}, false
	}
	fields, ok := model.Underlying().(*types.Struct)
	if !ok {
		return key{}, false
	}
	// The ID of an embedded struct has no report.
	index, ok := schema.ColumnID(model)
	if !ok || len(index) != 1 {
		return key{}, false
	}
	field := fields.Field(index[0])
	tag := reflect.StructTag(fields.Tag(index[0])).Get("json")
	k.name, _, _ = strings.Cut(tag, ",")
	if tag == "-" {
		return key{}, false
	}
	if k.name == "" {
		k.name = field.Name()
	}
	basic, isBasic := field.Type().Underlying().(*types.Basic)
	k.numbered = isBasic && basic.Info()&types.IsInteger != 0
	for _, name := range append([]string{"Creating"}, methods...) {
		object, _, _ := types.LookupFieldOrMethod(model, true, nil, name)
		method, isMethod := object.(*types.Func)
		if !isMethod {
			continue
		}
		if name == "Creating" || pass.ImportObjectFact(method, &Ruled{}) {
			return key{}, false
		}
		k.methods = append(k.methods, name)
	}

	return k, true
}

// writerOf gives the first of writers that code gives v once call has read the request
// into it. It is "" when there is none, or when something in between may change v's ID, or
// looks at it.
func writerOf(info *types.Info, code ast.Node, call *ast.CallExpr, v *types.Var) (writer string) {
	unsure := false
	skipped := map[ast.Node]bool{}
	ast.Inspect(code, func(n ast.Node) bool {
		if n == nil || unsure || writer != "" || skipped[n] {
			return false
		}
		after := n.Pos() >= call.End()
		switch n := n.(type) {
		case *ast.CallExpr:
			if !ours(info, n) {
				return true
			}
			// The framework doesn't change the ID of a model that it is given.
			for i, argument := range n.Args {
				if variableOf(info, argument) != v {
					continue
				}
				skipped[argument] = true
				name := typeutil.StaticCallee(info, n).FullName()
				if at, ok := writers[name]; ok && after && at.model == i {
					writer = name
				}
			}
		case *ast.SelectorExpr:
			if id, ok := ast.Unparen(n.X).(*ast.Ident); ok && info.Uses[id] == v {
				selection := info.Selections[n]
				unsure = n.Sel.Name == "ID" || after && selection.Kind() != types.FieldVal

				return false
			}
		case *ast.Ident:
			unsure = after && info.Uses[n] == v
		}

		return true
	})
	if unsure {
		return ""
	}

	return writer
}
