// Package need tells whether a function needs the text that it reads of a request, or goes on
// without it. It follows the text, and the error of what is made of it, to each place that they
// reach. A function that may look at one where it isn't followed may go on without the text.
package need

import (
	"go/ast"
	"go/constant"
	"go/token"
	"go/types"
	"slices"
	"strings"

	"github.com/mpyw/laravel-go-lint/internal/route/table"
)

const framework = "go.laravel.com"

// Text reports whether a function needs the text that a call in its body reads: it gives the
// text, or what it makes of it, to functions that may fail for it, to a condition, or to its
// caller, and leaves for each error. It doesn't when it compares one with nothing, or orders it,
// when it has another value in place of it, or when one gets to where it isn't followed: a field,
// a pointer, a channel, a loop, a switch, or a function of the application that can't fail.
func Text(info *types.Info, body *ast.BlockStmt, call *ast.CallExpr) bool {
	t := trace{info: info, body: body, call: call, parents: map[ast.Node]ast.Node{}, held: map[types.Object]bool{}}
	var stack []ast.Node
	ast.Inspect(body, func(n ast.Node) bool {
		if n == nil {
			stack = stack[:len(stack)-1]
			return true
		}
		if len(stack) > 0 {
			t.parents[n] = stack[len(stack)-1]
		}
		switch n := n.(type) {
		case *ast.Ident:
			t.names = append(t.names, n)
		case *ast.IfStmt:
			t.branches = append(t.branches, n)
		}
		stack = append(stack, n)

		return true
	})

	return t.follow(call)
}

// Fault reports whether a value of type t, when it isn't nil, says that a function failed: an
// error, or a response in place of the handler's.
func Fault(t types.Type) bool {
	return isError(t) || types.TypeString(types.Unalias(t), nil) == "*"+framework+"/web.Response"
}

func isError(t types.Type) bool {
	return types.Implements(t, types.Universe.Lookup("error").Type().Underlying().(*types.Interface))
}

// Failed reports whether a condition holds whenever err isn't nil.
func Failed(info *types.Info, cond ast.Expr, err types.Object) bool {
	compared, ok := ast.Unparen(cond).(*ast.BinaryExpr)
	if !ok {
		return false
	}
	if compared.Op == token.LOR {
		return Failed(info, compared.X, err) || Failed(info, compared.Y, err)
	}
	id, ok := ast.Unparen(compared.X).(*ast.Ident)

	return ok && compared.Op == token.NEQ && info.ObjectOf(id) == err && info.Types[compared.Y].IsNil()
}

// A trace follows a text through the body of a function.
type trace struct {
	info    *types.Info
	body    *ast.BlockStmt
	call    *ast.CallExpr
	parents map[ast.Node]ast.Node
	// names and branches are those of the body, in order.
	names    []*ast.Ident
	branches []*ast.IfStmt
	// held are the variables that hold something made of the text.
	held map[types.Object]bool
}

// follow reports whether each place that e reaches needs it.
func (t trace) follow(e ast.Expr) bool {
	err := isError(t.info.TypeOf(e))
	switch up := t.parents[e].(type) {
	case *ast.ParenExpr:
		return t.follow(up)
	case *ast.SelectorExpr, *ast.IndexExpr, *ast.SliceExpr, *ast.StarExpr, *ast.CompositeLit:
		// What is made of an error may tell what it is.
		return !err && t.follow(up.(ast.Expr))
	case *ast.KeyValueExpr:
		return !err && t.follow(t.parents[up].(ast.Expr))
	case *ast.TypeAssertExpr:
		// Without a type, it is that of a switch.
		return !err && up.Type != nil && t.follow(up)
	case *ast.UnaryExpr:
		_, literal := ast.Unparen(up.X).(*ast.CompositeLit)

		return (up.Op != token.AND || literal) && t.follow(up)
	case *ast.BinaryExpr:
		return t.compared(up, e)
	case *ast.CallExpr:
		return t.given(up, e) && t.follow(up)
	case *ast.AssignStmt:
		if slices.Contains(up.Lhs, e) {
			// Another value may be for a request without the text. One error takes the
			// place of another in most functions.
			return err || t.made(up.Rhs[min(slices.Index(up.Lhs, e), len(up.Rhs)-1)])
		}

		return (up.Tok == token.ASSIGN || up.Tok == token.DEFINE) && t.assigned(up.Lhs, up.Rhs, e)
	case *ast.ValueSpec:
		names := make([]ast.Expr, len(up.Names))
		for i, name := range up.Names {
			names[i] = name
		}

		return t.assigned(names, up.Values, e)
	case *ast.ReturnStmt:
		return t.returned(up, e)
	case *ast.IfStmt, *ast.ExprStmt:
		return true
	}

	return false
}

// compared follows e, an operand of a comparison or of another operator.
func (t trace) compared(up *ast.BinaryExpr, e ast.Expr) bool {
	if Fault(t.info.TypeOf(e)) {
		return up.Op == token.NEQ && t.info.Types[up.Y].IsNil() && t.refuses(up)
	}
	switch up.Op {
	case token.LSS, token.LEQ, token.GTR, token.GEQ:
		return false
	}

	return !t.nothing(up.X) && !t.nothing(up.Y) && t.follow(up)
}

// refuses reports whether the function leaves when a comparison holds.
func (t trace) refuses(cond ast.Expr) bool {
	switch up := t.parents[cond].(type) {
	case *ast.ParenExpr:
		return t.refuses(up)
	case *ast.BinaryExpr:
		return up.Op == token.LOR && t.refuses(up)
	case *ast.IfStmt:
		return leaves(up.Body)
	}

	return false
}

// leaves reports whether a block returns.
func leaves(block *ast.BlockStmt) bool {
	return slices.ContainsFunc(block.List, func(stmt ast.Stmt) bool {
		_, ok := stmt.(*ast.ReturnStmt)

		return ok
	})
}

// nothing reports whether e is "" or 0.
func (t trace) nothing(e ast.Expr) bool {
	value := t.info.Types[e].Value

	return value != nil && (value.ExactString() == `""` || constant.Compare(constant.ToFloat(value), token.EQL, constant.MakeFloat64(0)))
}

// given reports whether what a call gives is still about e, which is an argument of it or its
// function: whether it fails for a text that is wrong, or only makes another value of it. A
// function of the application that can't fail may have a value for a request without the text, as
// cmp.Or does, and a pointer beside the text may get one.
func (t trace) given(call *ast.CallExpr, e ast.Expr) bool {
	fun := t.info.Types[call.Fun]
	if fun.IsType() {
		return true
	}
	if _, literal := ast.Unparen(call.Fun).(*ast.FuncLit); literal {
		return false
	}
	if id := table.Named(call.Fun); fun.IsBuiltin() {
		return id.Name != "min" && id.Name != "max"
	}
	fails := false
	if sig, ok := fun.Type.Underlying().(*types.Signature); ok && sig.Results().Len() > 0 {
		fails = Fault(sig.Results().At(sig.Results().Len() - 1).Type())
	}
	if fn := table.Function(t.info, call.Fun); fn != nil && fn.Pkg() != nil && !isError(t.info.TypeOf(e)) {
		path := fn.Pkg().Path()
		if path == "strings" || path == "strconv" || path == framework || strings.HasPrefix(path, framework+"/") {
			return true
		}
	}

	return fails && !slices.ContainsFunc(call.Args, t.writes)
}

// writes reports whether a function may write through e to what the body reads later: e is a
// pointer that the body makes, and no parameter, such as its request.
func (t trace) writes(e ast.Expr) bool {
	if _, ok := t.info.TypeOf(e).Underlying().(*types.Pointer); !ok {
		return false
	}
	id, ok := ast.Unparen(e).(*ast.Ident)

	return !ok || t.inside(t.info.ObjectOf(id))
}

// inside reports whether the body declares v.
func (t trace) inside(v types.Object) bool {
	return t.body.Pos() <= v.Pos() && v.Pos() < t.body.End()
}

// assigned follows e, one of the values that names get.
func (t trace) assigned(names, values []ast.Expr, e ast.Expr) bool {
	if len(names) == len(values) {
		names = names[slices.Index(values, e):][:1]
	} else if last, ok := ast.Unparen(names[len(names)-1]).(*ast.Ident); ok && t.refused(t.info.ObjectOf(last)) {
		// The other values are of a text that is right.
		names = names[len(names)-1:]
	}

	return !slices.ContainsFunc(names, func(name ast.Expr) bool {
		id, ok := ast.Unparen(name).(*ast.Ident)

		return !ok || id.Name != "_" && !t.hold(t.info.ObjectOf(id))
	})
}

// refused reports whether the function leaves for an error that a variable holds.
func (t trace) refused(err types.Object) bool {
	return err != nil && isError(err.Type()) && slices.ContainsFunc(t.branches, func(branch *ast.IfStmt) bool {
		return Failed(t.info, branch.Cond, err) && leaves(branch.Body)
	})
}

// hold follows a variable that gets something made of the text. One that is declared outside of
// the function, or as a result of a literal, is read where it isn't followed.
func (t trace) hold(v types.Object) bool {
	if t.held[v] {
		return true
	}
	if v == nil || !t.inside(v) {
		return false
	}
	t.held[v] = true

	return !slices.ContainsFunc(t.names, func(id *ast.Ident) bool {
		if t.info.Defs[id] == v {
			_, result := t.parents[id].(*ast.Field)

			return result
		}

		return t.info.Uses[id] == v && !t.refusal(id) && !t.follow(id)
	})
}

// refusal reports whether an error is used in a branch for it that leaves.
func (t trace) refusal(id *ast.Ident) bool {
	return slices.ContainsFunc(t.branches, func(branch *ast.IfStmt) bool {
		return branch.Body.Pos() <= id.Pos() && id.Pos() < branch.Body.End() && Failed(t.info, branch.Cond, t.info.Uses[id]) && leaves(branch.Body)
	})
}

// made reports whether e is made of the text.
func (t trace) made(e ast.Expr) bool {
	found := false
	ast.Inspect(e, func(n ast.Node) bool {
		id, ok := n.(*ast.Ident)
		found = found || n == t.call || ok && t.held[t.info.Uses[id]]

		return !found
	})

	return found
}

// returned follows e, a result of a return. What a literal gives goes where its call is, and a
// response goes to the framework.
func (t trace) returned(result *ast.ReturnStmt, e ast.Expr) bool {
	for up := t.parents[result]; up != nil; up = t.parents[up] {
		literal, ok := up.(*ast.FuncLit)
		if !ok {
			continue
		}
		if call, ok := t.parents[literal].(*ast.CallExpr); ok && call.Fun == literal {
			return t.follow(call)
		}

		return Fault(t.info.TypeOf(e))
	}

	return true
}
