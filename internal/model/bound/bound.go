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
	"github.com/mpyw/laravel-go-lint/internal/route/pathvalue"
	"github.com/mpyw/laravel-go-lint/internal/testfile"
	"github.com/mpyw/laravel-go-lint/internal/typename"
	"github.com/mpyw/laravel-go-lint/internal/validation/entry"
)

const (
	framework = "go.laravel.com/"
	request   = "(*go.laravel.com/web.Request)."

	created = "a request can choose the ID of the new %s, since %s reads %q into it"
	loaded  = "a request can %s any %s, since %s reads %q into the one that model.%s %s"

	// The first fix is of a method that empties each field which the request leaves out, as
	// the new struct does. JSONInto keeps what the model holds there, so its struct has to
	// hold it too.
	copied = ": read the request into a struct with only the fields that it may set, %sand copy them"
	filled = ": read the request into a struct with only the fields that it may set, filled from the %s first, and copy them back"
)

// A Ruled is a fact of a method of a form, such as Rules, that names an ID. It may refuse
// one that the request sends.
type Ruled struct{}

// AFact marks Ruled as an analysis fact.
func (*Ruled) AFact() {}

// methods are those of a form that Validate and its like call. Bind and JSON call none.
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
// place of the model in their arguments. does is what they do with a loaded model, and can
// what a request can then do with any other.
var writers = map[string]struct {
	model     int
	does, can string
}{
	"go.laravel.com/model.Create":        {1, "", ""},
	"go.laravel.com/model.CreateRelated": {2, "", ""},
	"go.laravel.com/model.Save":          {1, "writes", "overwrite"},
	"go.laravel.com/model.Update":        {1, "writes", "overwrite"},
	"go.laravel.com/model.Delete":        {1, "deletes", "delete"},
}

// read gives the reports on a package. A test may send an ID on purpose, so one has none.
func read(pass *analysis.Pass, in *inspector.Inspector) (reports Reports) {
	if !pathvalue.Reaches(pass.Pkg) {
		return nil
	}
	tests := testfile.Of(pass)
	in.WithStack([]ast.Node{(*ast.CallExpr)(nil)}, func(n ast.Node, push bool, stack []ast.Node) bool {
		if push && !tests.Has(n.Pos()) {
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
	at, ok := takers[typename.Function(fn)]
	if !ok {
		return ""
	}
	// The declaration around the call has all that uses its variables.
	code := stack[1]
	v, fresh := given(pass.TypesInfo, code, call, at, stack)
	if v == nil {
		return ""
	}
	key, ok := keyOf(pass, v.Type(), strings.HasPrefix(fn.Name(), "Validate"))
	if !ok || fresh && !key.numbered {
		return ""
	}
	writer := writerOf(pass.TypesInfo, code, call, stack, v)
	if writer == "" || (writers[writer].does == "") != fresh {
		return ""
	}
	name, model := strings.TrimPrefix(writer, "go.laravel.com/model."), modelOf(v.Type())
	words := schema.TypeWords(created, model, fn.Name(), key.name)
	if !fresh {
		words = schema.TypeWords(loaded, writers[writer].can, model, fn.Name(), key.name, name, writers[writer].does)
	}
	switch {
	case fn.Name() == "JSONInto":
		return words + schema.TypeWords(filled, model)
	case at >= 0 && len(key.methods) > 0:
		// The methods may read what the model holds, as an Authorize that refuses a locked
		// one does. On a new struct they would read zeros, and let the request in.
		return words
	}

	return words + schema.TypeWords(copied, key.moved(model))
}

// given finds the variable that call reads the request into, and whether it holds a new
// model, not one that the framework loaded. It is nil when that isn't known.
func given(info *types.Info, code ast.Node, call *ast.CallExpr, at int, stack []ast.Node) (v *types.Var, fresh bool) {
	if at < 0 {
		assignment, ok := stack[len(stack)-2].(*ast.AssignStmt)
		if !ok {
			return nil, false
		}

		return variableOf(info, assignment.Lhs[0]), true
	}
	arguments := entry.Args(info, call)
	if len(arguments) <= at {
		return nil, false
	}
	v = variableOf(info, arguments[at])
	fresh, ok := origin(info, code, call, v)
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

// origin reports whether v holds a new model before call, by the last thing that code
// assigns to it, and not one that a function of the framework gives. ok is false for any
// other, such as a parameter.
func origin(info *types.Info, code ast.Node, call *ast.CallExpr, v *types.Var) (fresh, ok bool) {
	ast.Inspect(code, func(n ast.Node) bool {
		if n == nil || n.Pos() >= call.Pos() {
			return false
		}
		switch n := n.(type) {
		case *ast.ValueSpec:
			if len(n.Values) == 0 && slices.ContainsFunc(n.Names, func(id *ast.Ident) bool { return info.Defs[id] == v }) {
				fresh, ok = true, true
			}
		case *ast.AssignStmt:
			for i, target := range n.Lhs {
				if id, isName := target.(*ast.Ident); isName && info.ObjectOf(id) == v {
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
// request can set it, or when that isn't known, as when a rule of the model names it, the
// model decodes itself, or a hook may change it. validates is whether the call runs the
// model's methods of a form.
func keyOf(pass *analysis.Pass, t types.Type, validates bool) (k key, ok bool) {
	model := modelOf(t)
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
	for _, name := range []string{"Creating", "UnmarshalJSON", "UnmarshalJSONFrom", "UnmarshalText"} {
		if methodOf(model, name) != nil {
			return key{}, false
		}
	}
	for _, name := range methods {
		method := methodOf(model, name)
		if method == nil || !validates {
			continue
		}
		if pass.ImportObjectFact(method, &Ruled{}) {
			return key{}, false
		}
		k.methods = append(k.methods, name)
	}

	return k, true
}

// methodOf gives the method of a model, or of a pointer to one, or nil.
func methodOf(model types.Type, name string) *types.Func {
	object, _, _ := types.LookupFieldOrMethod(model, true, nil, name)
	method, _ := object.(*types.Func)

	return method
}

// writerOf gives the first of writers that code gives v once call has read the request
// into it. It is "" when there is none, when both may never run, or when something in
// between may change v's ID, or looks at it. stack ends in call.
func writerOf(info *types.Info, code ast.Node, call *ast.CallExpr, stack []ast.Node, v *types.Var) (writer string) {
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
					unsure = !follows(n, stack)
				}
				// It compares the IDs.
				unsure = unsure || after && name == "go.laravel.com/model.Is"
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

// follows reports whether n, which is after the last node of stack, may run once that has.
// It doesn't when the two are in branches of one if, switch, or select, or when a block
// around the one, and not around n, ends its function or its loop.
func follows(n ast.Node, stack []ast.Node) bool {
	for i, around := range slices.Backward(stack[:len(stack)-1]) {
		inside := n.End() <= around.End()
		switch around := around.(type) {
		case *ast.IfStmt:
			if inside && stack[i+1] == around.Body {
				return false
			}
		case *ast.BlockStmt:
			if !inside && leaves(around.List) {
				return false
			}
		case *ast.CaseClause, *ast.CommClause:
			if !inside && n.End() <= stack[i-1].End() {
				return false
			}
		}
		if inside {
			break
		}
	}

	return true
}

// leaves reports whether statements end with one that goes elsewhere.
func leaves(statements []ast.Stmt) bool {
	switch statements[len(statements)-1].(type) {
	case *ast.ReturnStmt, *ast.BranchStmt:
		return true
	}

	return false
}
