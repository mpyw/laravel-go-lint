// Package held reports the values that model.Update leaves as they are in the database,
// since the model that it is given holds them already. The framework says nothing. Line
// numbers are those of go.laravel.com v0.5.0.
//
// Update drops each value that its field of the model equals (model/write.go:325, dirty
// and holds, model/events.go:62-99). It returns no error, runs no hook, and dispatches no
// event when none is left. So a value that the program put into the field before is never
// written: post.Title = t, then model.Update(ctx, &post, db.Values{"title": post.Title}).
package held

import (
	"fmt"
	"go/ast"
	"go/constant"
	"go/token"
	"go/types"
	"slices"

	"golang.org/x/tools/go/analysis"
	"golang.org/x/tools/go/analysis/passes/inspect"
	"golang.org/x/tools/go/ast/inspector"
	"golang.org/x/tools/go/types/typeutil"

	"github.com/mpyw/laravel-go-lint/internal/model/schema"
	"github.com/mpyw/laravel-go-lint/internal/queue/dispatch"
)

const (
	itself  = "model.Update leaves %s as it is in the database, since it compares %s with itself"
	already = "model.Update leaves %s as it is in the database, since %s already holds this value"

	// The fixes hold only when nothing else reads the field before the call.
	variable = ": assign the new value to a variable instead of %s, and give model.Update the variable"
	remove   = ": remove the assignment to %s"
)

// Run reports each value of a literal given to model.Update that is the same column's
// field of the model, or that the statements right before the call assigned to it. A test
// may show that Update does nothing, so one has no report.
func Run(pass *analysis.Pass) {
	in := pass.ResultOf[inspect.Analyzer].(*inspector.Inspector)
	in.WithStack([]ast.Node{(*ast.CallExpr)(nil)}, func(n ast.Node, push bool, stack []ast.Node) bool {
		if push && !dispatch.InTest(pass, n.Pos()) {
			check(pass, n.(*ast.CallExpr), stack)
		}

		return true
	})
}

// A field is a field of the model that a call of Update is given.
type field struct {
	info *types.Info
	// model is the model as the call names it, such as post or posts[i], and root is the
	// variable that it starts with.
	model ast.Expr
	root  types.Object
	index []int
}

func check(pass *analysis.Pass, call *ast.CallExpr, stack []ast.Node) {
	fn := typeutil.StaticCallee(pass.TypesInfo, call)
	if fn == nil || fn.FullName() != "go.laravel.com/model.Update" || len(call.Args) != 3 {
		return
	}
	values, ok := ast.Unparen(call.Args[2]).(*ast.CompositeLit)
	model := ast.Unparen(call.Args[1])
	if address, ok := model.(*ast.UnaryExpr); ok {
		model = ast.Unparen(address.X)
	}
	root := rootOf(pass.TypesInfo, model)
	if !ok || root == nil || !same(pass.TypesInfo, model, model) {
		return
	}
	columns := columnsOf(pass.TypesInfo.TypeOf(call.Args[1]))
	for _, element := range values.Elts {
		entry := element.(*ast.KeyValueExpr)
		key := pass.TypesInfo.Types[entry.Key].Value
		i := slices.IndexFunc(columns, func(c schema.ColumnField) bool {
			return key != nil && constant.StringVal(key) == c.Column && !writesAnyway(c.Field.Type())
		})
		if i < 0 {
			continue
		}
		f := field{pass.TypesInfo, model, root, columns[i].Index}
		words, fix := itself, variable
		value := ast.Unparen(entry.Value)
		if !f.is(value) {
			if !f.assigned(value, call, stack) {
				continue
			}
			words, fix = already, remove
		}
		name := types.ExprString(model) + "." + columns[i].Field.Name()
		message := fmt.Sprintf(words, columns[i].Column, name)
		if assignments, read := f.uses(stack, call, entry.Value); !read && (assignments == 1 || assignments > 1 && fix == variable) {
			message += fmt.Sprintf(fix, name)
		}
		pass.ReportRangef(entry.Value, "%s", message)
	}
}

// columnsOf gives the columns of the model that t, a pointer, points to. There are none
// when they aren't known, or when the model has an Updating hook, which may add a column to
// the values.
func columnsOf(t types.Type) []schema.ColumnField {
	pointer, ok := t.Underlying().(*types.Pointer)
	if !ok {
		return nil
	}
	named, ok := types.Unalias(pointer.Elem()).(*types.Named)
	if !ok || named.TypeArgs().Len() > 0 || schema.HasTypeParam(named) {
		return nil
	}
	if _, ok := named.Underlying().(*types.Struct); !ok || has(named, "Updating") {
		return nil
	}
	columns, _ := schema.ColumnFields(named)

	return columns
}

// writesAnyway reports whether a value of type t isn't compared as it is: an encrypted one
// is written again when a previous key decrypted it, and an optional one is unwrapped.
func writesAnyway(t types.Type) bool {
	return has(t, "UsesPreviousKey") || has(t, "OptionalValue")
}

func has(t types.Type, method string) bool {
	object, _, _ := types.LookupFieldOrMethod(t, true, nil, method)
	_, ok := object.(*types.Func)

	return ok
}

// is reports whether e is the field.
func (f field) is(e ast.Expr) bool {
	selector, ok := e.(*ast.SelectorExpr)
	if !ok || !same(f.info, selector.X, f.model) {
		return false
	}
	selection := f.info.Selections[selector]

	return selection != nil && selection.Kind() == types.FieldVal && slices.Equal(selection.Index(), f.index)
}

// assigned reports whether the statements right before the one that makes call assign
// value to the field, and nothing else but fields of the model.
func (f field) assigned(value ast.Expr, call *ast.CallExpr, stack []ast.Node) bool {
	if !same(f.info, value, value) || rootOf(f.info, value) == f.root {
		return false
	}
	before := before(call, stack)
	for _, statement := range slices.Backward(before) {
		assignment, ok := statement.(*ast.AssignStmt)
		if !ok || assignment.Tok != token.ASSIGN || len(assignment.Lhs) != len(assignment.Rhs) {
			return false
		}
		for i, target := range assignment.Lhs {
			selector, ok := ast.Unparen(target).(*ast.SelectorExpr)
			if !ok || !same(f.info, selector.X, f.model) || !same(f.info, assignment.Rhs[i], assignment.Rhs[i]) {
				return false
			}
			if f.is(selector) {
				return same(f.info, assignment.Rhs[i], value)
			}
		}
	}

	return false
}

// before gives the statements before the one that makes call, in its block. There are none
// for a statement that may do something else first, such as a loop.
func before(call *ast.CallExpr, stack []ast.Node) []ast.Stmt {
	for i, n := range slices.Backward(stack) {
		var statements []ast.Stmt
		switch n := n.(type) {
		case *ast.BlockStmt:
			statements = n.List
		case *ast.CaseClause:
			statements = n.Body
		default:
			continue
		}
		at := slices.IndexFunc(statements, func(s ast.Stmt) bool { return s == stack[i+1] })
		switch statement := stack[i+1].(type) {
		case *ast.ExprStmt, *ast.AssignStmt, *ast.ReturnStmt:
			return statements[:max(at, 0)]
		case *ast.IfStmt:
			if statement.Init != nil && call.End() <= statement.Init.End() {
				return statements[:max(at, 0)]
			}
		}

		return nil
	}

	return nil
}

// uses counts the assignments to the field before call in the function around it. It also
// reports whether anything reads the field once it is assigned, in the call too, or may, as
// a function that is given the model. value is what the call writes.
func (f field) uses(stack []ast.Node, call *ast.CallExpr, value ast.Expr) (assignments int, read bool) {
	skipped := map[ast.Node]bool{value: true, call.Args[1]: true}
	assign := func(tok token.Token, given ...ast.Expr) {
		assignments++
		if assignments > 1 {
			read = read || tok != token.ASSIGN
			return
		}
		for _, e := range given {
			skipped[e] = true
		}
	}
	ast.Inspect(stack[slices.IndexFunc(stack, isFunction)], func(n ast.Node) bool {
		if n == nil || skipped[n] || n.Pos() >= call.End() {
			return false
		}
		switch n := n.(type) {
		case *ast.AssignStmt:
			for _, target := range n.Lhs {
				if f.is(ast.Unparen(target)) {
					skipped[target] = true
					assign(n.Tok, n.Rhs...)
				}
			}
		case *ast.IncDecStmt:
			if f.is(ast.Unparen(n.X)) {
				skipped[n.X] = true
				assign(n.Tok)
			}
		case *ast.SelectorExpr:
			if selection := f.info.Selections[n]; selection != nil && selection.Kind() == types.FieldVal && same(f.info, n.X, f.model) {
				read = read || assignments > 0 && f.is(n)

				return false
			}
		case *ast.Ident:
			read = read || assignments > 0 && f.info.Uses[n] == f.root
		}

		return true
	})

	return assignments, read
}

func isFunction(n ast.Node) bool {
	switch n.(type) {
	case *ast.FuncDecl, *ast.FuncLit:
		return true
	}

	return false
}

// rootOf gives the variable that e starts with, such as post of post.Author.Name, or nil.
func rootOf(info *types.Info, e ast.Expr) types.Object {
	switch e := ast.Unparen(e).(type) {
	case *ast.Ident:
		return info.Uses[e]
	case *ast.SelectorExpr:
		return rootOf(info, e.X)
	case *ast.IndexExpr:
		return rootOf(info, e.X)
	case *ast.UnaryExpr:
		return rootOf(info, e.X)
	}

	return nil
}

// same reports whether a and b are one constant, variable, or field, or the address of one,
// so that they give one value when nothing is assigned in between. An expression that isn't
// one of these, such as a call, isn't the same as itself.
func same(info *types.Info, a, b ast.Expr) bool {
	a, b = ast.Unparen(a), ast.Unparen(b)
	if x, y := info.Types[a].Value, info.Types[b].Value; x != nil || y != nil {
		return x != nil && y != nil && x.Kind() == y.Kind() && x.ExactString() == y.ExactString()
	}
	switch a := a.(type) {
	case *ast.Ident:
		b, ok := b.(*ast.Ident)
		_, isVariable := info.Uses[a].(*types.Var)

		return ok && isVariable && info.Uses[a] == info.Uses[b]
	case *ast.SelectorExpr:
		b, ok := b.(*ast.SelectorExpr)
		if !ok || info.Uses[a.Sel] != info.Uses[b.Sel] {
			return false
		}
		if _, isVariable := info.Uses[a.Sel].(*types.Var); !isVariable {
			return false
		}

		return info.Selections[a] == nil || same(info, a.X, b.X)
	case *ast.IndexExpr:
		b, ok := b.(*ast.IndexExpr)

		return ok && same(info, a.X, b.X) && same(info, a.Index, b.Index)
	case *ast.UnaryExpr:
		b, ok := b.(*ast.UnaryExpr)

		return ok && a.Op == token.AND && b.Op == token.AND && same(info, a.X, b.X)
	}

	return false
}
