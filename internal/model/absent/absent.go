// Package absent reports an update that writes the Value of a validation.Sometimes that a
// request may omit: Value is then zero, and it is written.
//
// model.Update, and the Update and UpdateFrom of a Builder and of a Query, leave out a
// value with an OptionalValue method that says that it is absent, as a Sometimes does
// (model/write.go:347-370, db/write.go:770-791). Its Value is an ordinary value. Line
// numbers are those of go.laravel.com v0.6.0.
package absent

import (
	"fmt"
	"go/ast"
	"go/constant"
	"go/token"
	"go/types"
	"reflect"
	"slices"

	"golang.org/x/tools/go/analysis"
	"golang.org/x/tools/go/analysis/passes/inspect"
	"golang.org/x/tools/go/ast/inspector"
	"golang.org/x/tools/go/types/typeutil"

	"github.com/mpyw/laravel-go-lint/internal/formvar"
	"github.com/mpyw/laravel-go-lint/internal/program"
	"github.com/mpyw/laravel-go-lint/internal/route/pathvalue"
	"github.com/mpyw/laravel-go-lint/internal/testfile"
	"github.com/mpyw/laravel-go-lint/internal/typename"
	"github.com/mpyw/laravel-go-lint/internal/validation/entry"
)

// updates are the functions and methods that write the values of a db.Values, and how the
// report names each.
var updates = map[string]string{
	"go.laravel.com/model.Update":               "model.Update",
	"(*go.laravel.com/model.Builder[T]).Update": "Builder.Update",
	"(*go.laravel.com/db.Query).Update":         "Query.Update",

	"(*go.laravel.com/model.Builder[T]).UpdateFrom": "Builder.UpdateFrom",
	"(*go.laravel.com/db.Query).UpdateFrom":         "Query.UpdateFrom",
}

// A given is x.F.Value in the values of an update.
type given struct {
	update string
	// column is that of the value, or "this column" when it isn't a constant.
	column string
	value  *ast.SelectorExpr
	// root is x, and path the indexes of the fields that lead from it to F.
	root *types.Var
	path []int
}

// A Fact is what the methods of a type read or set of its fields: a Rules method may refuse a
// request without the field, and another may ask for its presence or give it a value.
type Fact struct {
	// Paths are the indexes of the fields that lead to each. An empty one is the whole
	// value, given to a function.
	Paths [][]int
}

// AFact marks Fact as an analysis fact.
func (*Fact) AFact() {}

// Analyzer records the Fact of each type, and gives the reports on a package.
var Analyzer = &analysis.Analyzer{
	Name:       "laravelabsent",
	Doc:        "find the fields that the methods of a form read, and the updates that write the Value of a validation.Sometimes",
	Requires:   []*analysis.Analyzer{inspect.Analyzer},
	FactTypes:  []analysis.Fact{(*Fact)(nil)},
	ResultType: reflect.TypeFor[program.Reports](),
	Run:        func(pass *analysis.Pass) (any, error) { return check(pass), nil },
}

// Run reports each such value.
func Run(pass *analysis.Pass) {
	for _, d := range pass.ResultOf[Analyzer].(program.Reports) {
		pass.Report(d)
	}
}

// check reports each such value of a form that the function reads from a request. It is
// silent unless the zero value is certain to be written for a request that omits the
// field: nothing else reads the field, the form goes nowhere, and the update always runs.
// A test says nothing of what a request may omit.
func check(pass *analysis.Pass) (reports program.Reports) {
	if program.Framework(pass.Pkg) || !pathvalue.Reaches(pass.Pkg) {
		return nil
	}
	in := pass.ResultOf[inspect.Analyzer].(*inspector.Inspector)
	exportMethods(pass, in)
	var found []given
	tests := testfile.Of(pass)
	in.WithStack([]ast.Node{(*ast.CallExpr)(nil)}, func(n ast.Node, push bool, stack []ast.Node) bool {
		if push && !tests.Has(n.Pos()) {
			found = append(found, givenTo(pass.TypesInfo, n.(*ast.CallExpr), stack)...)
		}

		return true
	})
	if len(found) == 0 {
		return nil
	}
	vars := formvar.New(pass)
	read := readForms(pass, in)
	uses := usesOf(pass.TypesInfo, in)
	values := map[ast.Expr]bool{}
	for _, g := range found {
		values[g.value] = true
	}
	for _, g := range found {
		if !read[g.root] || vars.Given(g.root) || slices.ContainsFunc(uses[g.root], func(u use) bool {
			return u.touches(g.path) && !values[u.value]
		}) || usedByMethod(pass, g) {
			continue
		}
		field := types.ExprString(g.value.X)
		reports = append(reports, analysis.Diagnostic{
			Pos: g.value.Pos(), End: g.value.End(),
			Message: fmt.Sprintf("%s sets %s to a zero value for a request without one, since %s.Value is a zero value then: pass %[3]s", g.update, g.column, field),
		})
	}

	return reports
}

// givenTo are the values x.F.Value that call, which ends stack, writes, when it is certain
// to run each time that the function does.
func givenTo(info *types.Info, call *ast.CallExpr, stack []ast.Node) []given {
	fn := typeutil.StaticCallee(info, call)
	if fn == nil || len(call.Args) == 0 {
		return nil
	}
	update := updates[typename.Function(fn.Origin())]
	if update == "" || conditional(stack) {
		return nil
	}
	literal, ok := ast.Unparen(call.Args[len(call.Args)-1]).(*ast.CompositeLit)
	if !ok {
		return nil
	}
	var found []given
	for _, element := range literal.Elts {
		// A db.Values is a map, whose literal has a key for each value.
		entry := element.(*ast.KeyValueExpr)
		value, ok := ast.Unparen(entry.Value).(*ast.SelectorExpr)
		if !ok || value.Sel.Name != "Value" || !sometimes(info.TypeOf(value.X)) || mayBeLeftOut(info.TypeOf(value)) {
			continue
		}
		if root, path := chain(info, value.X); root != nil && len(path) > 0 {
			column := "this column"
			if key := info.Types[entry.Key].Value; key != nil {
				column = constant.StringVal(key)
			}
			found = append(found, given{update, column, value, root, path})
		}
	}

	return found
}

// conditional reports whether the last node of stack may not run when the function that
// holds it does: it is in a branch, a case, or a loop, also around a function literal.
func conditional(stack []ast.Node) bool {
	for i := 1; i < len(stack); i++ {
		switch n := stack[i-1].(type) {
		case *ast.IfStmt:
			if stack[i] == n.Body || stack[i] == n.Else {
				return true
			}
		case *ast.CaseClause, *ast.CommClause, *ast.ForStmt, *ast.RangeStmt:
			return true
		}
	}

	return false
}

// sometimes reports whether t is a validation.Sometimes.
func sometimes(t types.Type) bool {
	named, ok := types.Unalias(t).(*types.Named)

	return ok && named.Obj().Pkg() != nil && named.Obj().Pkg().Path() == "go.laravel.com/validation" && named.Obj().Name() == "Sometimes"
}

// mayBeLeftOut reports whether t is made of what checkboxes send: a bool, a slice, a map,
// an array or a struct of these alone, or a pointer to one. A browser sends nothing for a
// checkbox that isn't checked, nor for a group of them without a checked one, so the zero
// value may be what the request says.
func mayBeLeftOut(t types.Type) bool {
	seen := map[types.Type]bool{}
	var leftOut func(t types.Type) bool
	leftOut = func(t types.Type) bool {
		if pointer, ok := t.Underlying().(*types.Pointer); ok {
			t = pointer.Elem()
		}
		switch u := t.Underlying().(type) {
		case *types.Basic:
			return u.Info()&types.IsBoolean != 0
		case *types.Slice, *types.Map:
			return true
		case *types.Array:
			// A UUID is an array of bytes, which no checkbox sends.
			return leftOut(u.Elem())
		case *types.Struct:
			// A time or a decimal has no field that a request names.
			if u.NumFields() == 0 || seen[t] {
				return false
			}
			seen[t] = true
			defer delete(seen, t)
			for field := range u.Fields() {
				if !field.Exported() || !leftOut(field.Type()) {
					return false
				}
			}

			return true
		}

		return false
	}

	return leftOut(t)
}

// chain is the variable that e, a chain of fields, starts with, and the indexes of the
// fields, or nil.
func chain(info *types.Info, e ast.Expr) (*types.Var, []int) {
	switch e := ast.Unparen(e).(type) {
	case *ast.Ident:
		v, _ := info.Uses[e].(*types.Var)

		return v, nil
	case *ast.SelectorExpr:
		selection := info.Selections[e]
		if selection == nil || selection.Kind() != types.FieldVal {
			return nil, nil
		}
		root, path := chain(info, e.X)

		return root, append(path, selection.Index()...)
	}

	return nil, nil
}

// readForms are the variables that a call of web.Request fills with a form, and that hold
// nothing else before: form, err := r.Validate[T](), or var form T with ValidateInto.
func readForms(pass *analysis.Pass, in *inspector.Inspector) map[*types.Var]bool {
	info := pass.TypesInfo
	read, blank, assigned := map[*types.Var]bool{}, map[*types.Var]bool{}, map[*types.Var]bool{}
	in.Preorder([]ast.Node{(*ast.AssignStmt)(nil), (*ast.ValueSpec)(nil), (*ast.CallExpr)(nil)}, func(n ast.Node) {
		switch n := n.(type) {
		case *ast.AssignStmt:
			for i, left := range n.Lhs {
				ident, ok := ast.Unparen(left).(*ast.Ident)
				if !ok {
					continue
				}
				if v, ok := info.Uses[ident].(*types.Var); ok {
					assigned[v] = true
				}
				v, ok := info.Defs[ident].(*types.Var)
				if !ok || i != 0 || len(n.Rhs) != 1 {
					continue
				}
				if call, ok := ast.Unparen(n.Rhs[0]).(*ast.CallExpr); ok {
					name, place, _ := formvar.Of(info, call)
					read[v] = name != "" && place < 0
				}
			}
		case *ast.ValueSpec:
			if len(n.Values) == 0 {
				for _, name := range n.Names {
					if v, ok := info.Defs[name].(*types.Var); ok && v.Parent() != pass.Pkg.Scope() {
						blank[v] = true
					}
				}
			}
		case *ast.CallExpr:
			name, place, _ := formvar.Of(info, n)
			if name == "" || place < 0 {
				return
			}
			// One call may give all the arguments.
			args := entry.Args(info, n)
			if len(args) <= place {
				return
			}
			if address, ok := ast.Unparen(args[place]).(*ast.UnaryExpr); ok && address.Op == token.AND {
				if root, path := chain(info, address.X); len(path) == 0 && blank[root] {
					read[root] = true
				}
			}
		}
	})
	for v := range assigned {
		delete(read, v)
	}

	return read
}

// A use is a chain of fields of a variable, as far as it goes.
type use struct {
	path []int
	// value is what the chain does with a Sometimes, as in x.F.Value, or nil.
	value ast.Expr
	// ruled is whether the chain gives the address of a Sometimes to rule.Field. An omitted
	// one skips every rule (validation/sometimes.go).
	ruled bool
}

// touches reports whether the use may read the field at path: it is of it, or of what holds
// it.
func (u use) touches(path []int) bool {
	n := min(len(u.path), len(path))

	return slices.Equal(u.path[:n], path[:n])
}

// usesOf are the uses of each variable.
func usesOf(info *types.Info, in *inspector.Inspector) map[*types.Var][]use {
	uses := map[*types.Var][]use{}
	in.WithStack([]ast.Node{(*ast.Ident)(nil)}, func(n ast.Node, push bool, stack []ast.Node) bool {
		v, ok := info.Uses[n.(*ast.Ident)].(*types.Var)
		if !push || !ok || v.IsField() {
			return true
		}
		var u use
		for at := len(stack) - 2; at >= 0; at-- {
			if _, ok := stack[at].(*ast.ParenExpr); ok {
				continue
			}
			selector, ok := stack[at].(*ast.SelectorExpr)
			if !ok || info.Selections[selector] == nil {
				break
			}
			if info.Selections[selector].Kind() != types.FieldVal {
				break
			}
			// A field of a Sometimes is what the chain does with it.
			if sometimes(info.TypeOf(selector.X)) {
				u.value = selector
				break
			}
			u.path = append(u.path, info.Selections[selector].Index()...)
			u.ruled = sometimes(info.TypeOf(selector)) && ruledField(info, stack[:at+1])
		}
		// What calls a method of the form, or takes it whole, is for Vars to see.
		if len(u.path) > 0 {
			uses[v] = append(uses[v], u)
		}

		return true
	})

	return uses
}

// ruledField reports whether the address of the last node of stack is the field that
// rule.Field is given.
func ruledField(info *types.Info, stack []ast.Node) bool {
	// parent is the index of what holds stack[at] and its parentheses.
	parent := func(at int) int {
		for at--; ; at-- {
			if _, ok := stack[at].(*ast.ParenExpr); !ok {
				return at
			}
		}
	}
	at := parent(len(stack) - 1)
	address, ok := stack[at].(*ast.UnaryExpr)
	if !ok || address.Op != token.AND {
		return false
	}
	call, ok := stack[parent(at)].(*ast.CallExpr)
	if !ok {
		return false
	}
	fn := typeutil.StaticCallee(info, call)

	return fn != nil && fn.Origin().FullName() == "go.laravel.com/validation/rule.Field" && ast.Unparen(call.Args[0]) == address
}

// exportMethods records, for each type of the package, the fields that its methods use.
func exportMethods(pass *analysis.Pass, in *inspector.Inspector) {
	var uses map[*types.Var][]use
	facts := map[*types.TypeName]*Fact{}
	for _, file := range pass.Files {
		for _, decl := range file.Decls {
			method, ok := decl.(*ast.FuncDecl)
			if !ok || method.Recv == nil || len(method.Recv.List[0].Names) == 0 {
				continue
			}
			v := pass.TypesInfo.Defs[method.Recv.List[0].Names[0]].(*types.Var)
			named, ok := pointed(v.Type()).(*types.Named)
			if !ok || !holdsSometimes(named) {
				continue
			}
			if uses == nil {
				uses = usesOf(pass.TypesInfo, in)
			}
			obj := named.Origin().Obj()
			if facts[obj] == nil {
				facts[obj] = &Fact{}
			}
			for _, u := range uses[v] {
				// The Rules method asks nothing about a field that it gives rule.Field: the
				// rules of an omitted one don't run.
				if !u.ruled || method.Name.Name != "Rules" {
					facts[obj].Paths = append(facts[obj].Paths, u.path)
				}
			}
			if givesAway(pass.TypesInfo, method, v) {
				facts[obj].Paths = append(facts[obj].Paths, nil)
			}
		}
	}
	for obj, fact := range facts {
		if len(fact.Paths) > 0 {
			pass.ExportObjectFact(obj, fact)
		}
	}
}

// pointed is t, or what it points to, by its own name.
func pointed(t types.Type) types.Type {
	if pointer, ok := types.Unalias(t).(*types.Pointer); ok {
		t = pointer.Elem()
	}

	return types.Unalias(t)
}

// holdsSometimes reports whether a chain of fields of a value of type t leads to a
// validation.Sometimes. No other type needs a Fact.
func holdsSometimes(t types.Type) bool {
	seen := map[*types.TypeName]bool{}
	var holds func(t types.Type) bool
	holds = func(t types.Type) bool {
		if sometimes(t) {
			return true
		}
		t = pointed(t)
		if named, ok := t.(*types.Named); ok {
			if seen[named.Origin().Obj()] {
				return false
			}
			seen[named.Origin().Obj()] = true
		}
		if st, ok := t.Underlying().(*types.Struct); ok {
			for f := range st.Fields() {
				if holds(f.Type()) {
					return true
				}
			}
		}

		return false
	}

	return holds(t)
}

// givesAway reports whether method uses v other than by a field or a method, or as the target
// of validation.For, which reads the fields that its rules name.
func givesAway(info *types.Info, method *ast.FuncDecl, v *types.Var) bool {
	kept := map[*ast.Ident]bool{}
	found := false
	ast.Inspect(method, func(n ast.Node) bool {
		var target ast.Expr
		switch n := n.(type) {
		case *ast.SelectorExpr:
			target = n.X
		case *ast.CallExpr:
			if fn := typeutil.StaticCallee(info, n); fn != nil && fn.Origin().FullName() == "go.laravel.com/validation.For" {
				target = n.Args[0]
			}
		case *ast.Ident:
			found = found || info.Uses[n] == v && !kept[n]
		}
		if ident, ok := ast.Unparen(target).(*ast.Ident); ok {
			kept[ident] = true
		}

		return true
	})

	return found
}

// usedByMethod reports whether a method of the form, or of a struct in it that has the
// field, uses the field: it may ask whether the request had it.
func usedByMethod(pass *analysis.Pass, g given) bool {
	t := g.root.Type()
	for i, index := range g.path {
		t = pointed(t)
		var fact Fact
		if named, ok := t.(*types.Named); ok && pass.ImportObjectFact(named.Origin().Obj(), &fact) {
			if slices.ContainsFunc(fact.Paths, func(path []int) bool { return use{path: path}.touches(g.path[i:]) }) {
				return true
			}
		}
		t = t.Underlying().(*types.Struct).Field(index).Type()
	}

	return false
}
