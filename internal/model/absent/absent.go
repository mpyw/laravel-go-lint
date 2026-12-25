// Package absent reports an update that writes the Value of a validation.Sometimes that a
// request may omit: Value is then zero, and it is written.
//
// model.Update, Builder.Update, and Query.Update leave out a value with an OptionalValue
// method that says that it is absent, as a Sometimes does (model/write.go:341-364,
// db/write.go:643-664). Its Value is an ordinary value. Line numbers are those of
// go.laravel.com v0.5.0.
package absent

import (
	"go/ast"
	"go/token"
	"go/types"
	"slices"

	"golang.org/x/tools/go/analysis"
	"golang.org/x/tools/go/analysis/passes/inspect"
	"golang.org/x/tools/go/ast/inspector"
	"golang.org/x/tools/go/types/typeutil"

	"github.com/mpyw/laravel-go-lint/internal/formvar"
	"github.com/mpyw/laravel-go-lint/internal/queue/dispatch"
	"github.com/mpyw/laravel-go-lint/internal/validation/entry"
)

// updates are the functions and methods that write the values of a db.Values, and how the
// report names each.
var updates = map[string]string{
	"go.laravel.com/model.Update":               "model.Update",
	"(*go.laravel.com/model.Builder[T]).Update": "Builder.Update",
	"(*go.laravel.com/db.Query).Update":         "Query.Update",
}

// A given is x.F.Value in the values of an update.
type given struct {
	update string
	value  *ast.SelectorExpr
	// root is x, and path the indexes of the fields that lead from it to F.
	root *types.Var
	path []int
}

// Run reports each such value of a form that the function reads from a request. It is
// silent unless the zero value is certain to be written for a request that omits the
// field: nothing else reads the field, the form goes nowhere, and the update always runs.
// A test says nothing of what a request may omit.
func Run(pass *analysis.Pass) {
	in := pass.ResultOf[inspect.Analyzer].(*inspector.Inspector)
	var found []given
	in.WithStack([]ast.Node{(*ast.CallExpr)(nil)}, func(n ast.Node, push bool, stack []ast.Node) bool {
		if push && !dispatch.InTest(pass, n.Pos()) {
			found = append(found, givenTo(pass.TypesInfo, n.(*ast.CallExpr), stack)...)
		}

		return true
	})
	if len(found) == 0 {
		return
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
		pass.ReportRangef(g.value, "%s.Value writes a zero value for a request that omits it, since %s leaves out a Sometimes, not its Value: give %s", field, g.update, field)
	}
}

// givenTo are the values x.F.Value that call, which ends stack, writes, when it is certain
// to run each time that the function does.
func givenTo(info *types.Info, call *ast.CallExpr, stack []ast.Node) []given {
	fn := typeutil.StaticCallee(info, call)
	if fn == nil || len(call.Args) == 0 {
		return nil
	}
	update := updates[fn.Origin().FullName()]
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
		if !ok || value.Sel.Name != "Value" || !sometimes(info.TypeOf(value.X)) {
			continue
		}
		if root, path := chain(info, value.X); root != nil && len(path) > 0 {
			found = append(found, given{update, value, root, path})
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
		}
		// What calls a method of the form, or takes it whole, is for Vars to see.
		if len(u.path) > 0 {
			uses[v] = append(uses[v], u)
		}

		return true
	})

	return uses
}

// usedByMethod reports whether a method of the form, which may ask whether the request had
// the field, reads it.
func usedByMethod(pass *analysis.Pass, g given) bool {
	field := pass.TypesInfo.Selections[ast.Unparen(g.value.X).(*ast.SelectorExpr)].Obj()
	form := types.Unalias(g.root.Type())

	return slices.ContainsFunc(pass.Files, func(file *ast.File) bool {
		return slices.ContainsFunc(file.Decls, func(decl ast.Decl) bool {
			method, ok := decl.(*ast.FuncDecl)
			if !ok || method.Recv == nil {
				return false
			}
			receiver := pass.TypesInfo.Defs[method.Name].(*types.Func).Signature().Recv().Type()
			if pointer, ok := types.Unalias(receiver).(*types.Pointer); ok {
				receiver = pointer.Elem()
			}
			if !types.Identical(receiver, form) {
				return false
			}
			found := false
			ast.Inspect(method, func(n ast.Node) bool {
				ident, ok := n.(*ast.Ident)
				found = found || ok && pass.TypesInfo.Uses[ident] == field

				return true
			})

			return found
		})
	})
}
