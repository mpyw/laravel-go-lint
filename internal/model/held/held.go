// Package held reports the values that model.Update leaves as they are in the database,
// since the model that it is given holds them already. The framework says nothing. Line
// numbers are those of go.laravel.com v0.6.0.
//
// Update drops each value that its field of the model equals (model/write.go:320, dirty
// and holds, model/events.go:65-117). It returns no error, runs no hook, and dispatches no
// event when none is left. So a value that the program put into the field before is never
// written: post.Title = t, then model.Update(ctx, &post, db.Values{"title": post.Title}).
//
// It writes a value that shares memory with the field, such as the same pointer, slice, or
// map (sharesMemory, :122). It writes the updated_at that it is given when it writes any
// other value (model/write.go:325).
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
	"github.com/mpyw/laravel-go-lint/internal/testfile"
	"github.com/mpyw/laravel-go-lint/internal/typename"
)

const (
	unwritten = "model.Update doesn't write %s, since "
	already   = "%s already holds the new value"
	unchanged = "%s is the value that the model already has"

	// The fixes hold only when nothing else reads the field before the call. The first %s is
	// what to pass.
	give   = "pass %s to it, and "
	remove = "remove the assignment to %s"
)

// Run reports each value of a literal given to model.Update that is the same column's
// field of the model, or that the statements right before the call assigned to it. A test
// may show that Update does nothing, so one has no report.
func Run(pass *analysis.Pass) {
	in := pass.ResultOf[inspect.Analyzer].(*inspector.Inspector)
	tests := testfile.Of(pass)
	in.WithStack([]ast.Node{(*ast.CallExpr)(nil)}, func(n ast.Node, push bool, stack []ast.Node) bool {
		if push && !tests.Has(n.Pos()) {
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
	of    *types.Var
}

func check(pass *analysis.Pass, call *ast.CallExpr, stack []ast.Node) {
	fn := typeutil.StaticCallee(pass.TypesInfo, call)
	if fn == nil || fn.FullName() != "go.laravel.com/model.Update" || len(call.Args) != 3 {
		return
	}
	switch stack[len(stack)-2].(type) {
	case *ast.DeferStmt, *ast.GoStmt:
		// The values are read now, and the model later.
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
	if len(values.Elts) > 1 {
		// Update writes the updated_at too when it writes one of the others.
		columns = slices.DeleteFunc(columns, func(c schema.ColumnField) bool { return c.Column == "updated_at" })
	}
	for _, element := range values.Elts {
		entry := element.(*ast.KeyValueExpr)
		key := pass.TypesInfo.Types[entry.Key].Value
		i := slices.IndexFunc(columns, func(c schema.ColumnField) bool {
			return key != nil && constant.StringVal(key) == c.Column && !writesAnyway(c.Field.Type())
		})
		if i < 0 {
			continue
		}
		f := field{pass.TypesInfo, model, root, columns[i].Field}
		value := ast.Unparen(entry.Value)
		assigned := f.assigned(stack)
		// The framework copies a value into a new pointer for the field, which shares
		// nothing with the address of the value but what the value itself does.
		copied := addressed(pass.TypesInfo, assigned, value) && !mayShare(pass.TypesInfo.TypeOf(value))
		if !f.is(value) {
			if !same(pass.TypesInfo, value, value) || rootOf(pass.TypesInfo, value) == root || assigned == nil || !same(pass.TypesInfo, assigned, value) && !copied {
				continue
			}
		}
		// Two nil values share nothing, but those of a *time.Time aren't equal
		// (model/events.go:111). An untyped nil is compared before that (:86).
		none := pass.TypesInfo.Types[value].IsNil() || pass.TypesInfo.Types[assigned].IsNil() && !typename.Is(columns[i].Field.Type(), "*time.Time")
		if mayShare(columns[i].Field.Type()) && !none && !copied {
			continue
		}
		name := types.ExprString(model) + "." + columns[i].Field.Name()
		assignments, read := f.uses(stack, call, entry.Value)
		message := fmt.Sprintf(unwritten, columns[i].Column) + fmt.Sprintf(already, name)
		switch {
		case assignments == 0:
			message = fmt.Sprintf(unwritten, columns[i].Column) + fmt.Sprintf(unchanged, name)
		case read:
		case !f.is(value):
			if assignments == 1 {
				message += ": " + fmt.Sprintf(remove, name)
			}
		case assignments == 1:
			message += ": " + f.passed(assigned) + fmt.Sprintf(remove, name)
		default:
			message += ": pass the new value to it, and remove the assignments to " + name
		}
		pass.ReportRangef(entry.Value, "%s", message)
	}
}

// passed is the fix that passes what assigned, the last value of the field, holds: by its name
// when it is a variable of the field's type.
func (f field) passed(assigned ast.Expr) string {
	what := "the new value"
	if id, ok := assigned.(*ast.Ident); ok {
		if v, ok := f.info.Uses[id].(*types.Var); ok && types.Identical(v.Type(), f.of.Type()) {
			what = v.Name()
		}
	}

	return fmt.Sprintf(give, what)
}

// columnsOf gives the columns of the model that t, a pointer, points to. There are none
// when they aren't known, or when the model has an Updating hook, which may add a column to
// the values.
func columnsOf(t types.Type) []schema.ColumnField {
	pointer, ok := t.Underlying().(*types.Pointer)
	if !ok {
		return nil
	}
	if _, ok := pointer.Elem().Underlying().(*types.Struct); !ok || has(pointer.Elem(), "Updating") {
		return nil
	}
	columns, _ := schema.ColumnFields(pointer.Elem())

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

	return ok && f.info.Uses[selector.Sel] == f.of && same(f.info, selector.X, f.model)
}

// addressed reports whether a is the address of b.
func addressed(info *types.Info, a, b ast.Expr) bool {
	address, ok := a.(*ast.UnaryExpr)

	return ok && address.Op == token.AND && same(info, address.X, b)
}

// mayShare reports whether two equal values of type t may share memory, as sharesMemory
// looks for it: in a pointer, a map, or a slice, at any depth. A type parameter's
// underlying type is an interface, which may hold any of them.
func mayShare(t types.Type) bool {
	switch u := t.Underlying().(type) {
	case *types.Basic:
		return false
	case *types.Array:
		return mayShare(u.Elem())
	case *types.Struct:
		// Nothing can write through what a time or a unique.Handle points to.
		if named, ok := types.Unalias(t).(*types.Named); ok && named.Obj().Pkg() != nil && slices.Contains([]string{"time", "unique"}, named.Obj().Pkg().Path()) {
			return false
		}
		for field := range u.Fields() {
			if mayShare(field.Type()) {
				return true
			}
		}

		return false
	}

	return true
}

// assigned gives what the statements right before the one that makes the call assign to the
// field, or nil. They assign nothing else but fields of the model, and call no function
// after it.
func (f field) assigned(stack []ast.Node) ast.Expr {
	for _, statement := range slices.Backward(before(stack)) {
		assignment, ok := statement.(*ast.AssignStmt)
		if !ok || assignment.Tok != token.ASSIGN || len(assignment.Lhs) != len(assignment.Rhs) {
			return nil
		}
		for i, target := range assignment.Lhs {
			selector, ok := ast.Unparen(target).(*ast.SelectorExpr)
			switch {
			case ok && f.is(selector):
				return ast.Unparen(assignment.Rhs[i])
			case !ok || !same(f.info, selector.X, f.model) || !same(f.info, assignment.Rhs[i], assignment.Rhs[i]):
				return nil
			}
		}
	}

	return nil
}

// before gives the statements before the one that makes call, in its block. There are none
// for one that may do something else first, as a loop runs its body, a switch its tag, and
// an if with an else if its own condition.
func before(stack []ast.Node) []ast.Stmt {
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
		switch statement := stack[i+1].(type) {
		case *ast.ForStmt, *ast.SwitchStmt, *ast.TypeSwitchStmt:
			return nil
		case *ast.IfStmt:
			if stack[i+2] != statement.Init && (statement.Init != nil || stack[i+2] != statement.Cond) {
				return nil
			}
		}
		// A case that makes the call itself isn't one of its statements.
		return statements[:max(0, slices.IndexFunc(statements, func(s ast.Stmt) bool { return s == stack[i+1] }))]
	}

	return nil
}

// uses counts the assignments to the field before call in the declaration around it. It also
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
	ast.Inspect(stack[1], func(n ast.Node) bool {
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
			if _, isField := f.info.Uses[n.Sel].(*types.Var); isField && same(f.info, n.X, f.model) {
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
// so that they give one value when nothing is assigned in between. An expression that does
// more, such as a call, isn't the same as itself.
func same(info *types.Info, a, b ast.Expr) bool {
	a, b = ast.Unparen(a), ast.Unparen(b)
	if x, y := info.Types[a].Value, info.Types[b].Value; x != nil || y != nil {
		return x != nil && y != nil && x.ExactString() == y.ExactString()
	}
	switch a := a.(type) {
	case *ast.Ident:
		b, ok := b.(*ast.Ident)

		return ok && info.Uses[a] == info.Uses[b]
	case *ast.SelectorExpr:
		b, ok := b.(*ast.SelectorExpr)

		return ok && info.Uses[a.Sel] == info.Uses[b.Sel] && same(info, a.X, b.X)
	case *ast.IndexExpr:
		b, ok := b.(*ast.IndexExpr)

		return ok && same(info, a.X, b.X) && same(info, a.Index, b.Index)
	case *ast.UnaryExpr:
		b, ok := b.(*ast.UnaryExpr)

		// A channel gives another value each time.
		return ok && a.Op == b.Op && a.Op != token.ARROW && same(info, a.X, b.X)
	}

	return false
}
