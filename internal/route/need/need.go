// Package need tells whether a function needs the text that it reads of a request, or goes on
// without it. It follows the text, and the error of what is made of it, to each place that they
// reach. A function that may look at one where it isn't followed may go on without the text.
package need

import (
	"go/ast"
	"go/constant"
	"go/token"
	"go/types"
	"net/http"
	"slices"
	"strings"

	"github.com/mpyw/laravel-go-lint/internal/route/table"
	"github.com/mpyw/laravel-go-lint/internal/typename"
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
			t.branches = append(t.branches, branch{[]ast.Expr{n.Cond}, n.Body.List, n.Body.Pos(), n.Body.End()})
		case *ast.CaseClause:
			if up, ok := t.parents[t.parents[n]].(*ast.SwitchStmt); ok && up.Tag == nil {
				t.branches = append(t.branches, branch{n.List, n.Body, n.Colon, n.End()})
			}
		}
		stack = append(stack, n)

		return true
	})

	return t.follow(call)
}

// Fault reports whether a value of type t, when it isn't nil, says that a function failed: an
// error, or a response in place of the handler's.
func Fault(t types.Type) bool {
	return isError(t) || typename.Is(t, "*"+framework+"/web.Response")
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

// A branch is the body of an if, or of a case of a switch without a value. It runs when one of
// its conditions holds.
type branch struct {
	conds    []ast.Expr
	body     []ast.Stmt
	from, to token.Pos
}

// failed reports whether a branch runs whenever err isn't nil, unless an earlier one does.
func (b branch) failed(info *types.Info, err types.Object) bool {
	return slices.ContainsFunc(b.conds, func(cond ast.Expr) bool { return Failed(info, cond, err) })
}

// leaves reports whether a branch returns.
func (b branch) leaves() bool {
	return slices.ContainsFunc(b.body, func(stmt ast.Stmt) bool {
		_, ok := stmt.(*ast.ReturnStmt)

		return ok
	})
}

// A trace follows a text through the body of a function.
type trace struct {
	info    *types.Info
	body    *ast.BlockStmt
	call    *ast.CallExpr
	parents map[ast.Node]ast.Node
	// names and branches are those of the body, in order.
	names    []*ast.Ident
	branches []branch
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
		call, argument := t.parents[up].(*ast.CallExpr)
		// A conversion gets no address.
		argument = argument && !t.info.Types[call.Fun].IsType()

		return (up.Op != token.AND || argument || literal(up)) && t.follow(up)
	case *ast.BinaryExpr:
		return t.compared(up, e)
	case *ast.CallExpr:
		if err && t.asks(up) {
			return t.denies(up, e)
		}

		return t.given(up, e) && t.follow(up)
	case *ast.AssignStmt:
		if slices.Contains(up.Lhs, e) {
			// Another value may be for a request without the text. One error takes the
			// place of another in most functions.
			return err || t.made(up.Rhs[min(slices.Index(up.Lhs, e), len(up.Rhs)-1)])
		}

		return (up.Tok == token.ASSIGN || up.Tok == token.DEFINE) && t.assigned(up.Lhs, up.Rhs, e)
	case *ast.ValueSpec:
		return t.assigned(expressions(up.Names), up.Values, e)
	case *ast.ReturnStmt:
		return t.returned(up, e)
	case *ast.CaseClause:
		return slices.ContainsFunc(t.branches, func(b branch) bool { return slices.Contains(b.conds, e) })
	case *ast.ExprStmt:
		return t.kept(e)
	case *ast.IfStmt:
		return true
	}

	return false
}

// kept follows the variable that a statement gives something made of the text with a method,
// as a call of url.Values.Set does.
func (t trace) kept(e ast.Expr) bool {
	call, ok := ast.Unparen(e).(*ast.CallExpr)
	if !ok || !t.of(call, "net/url") {
		return true
	}
	var to *ast.Ident
	if sel, ok := ast.Unparen(call.Fun).(*ast.SelectorExpr); ok {
		to, _ = ast.Unparen(sel.X).(*ast.Ident)
	}

	return to != nil && t.hold(t.info.ObjectOf(to))
}

// of reports whether a call is of a function of a package.
func (t trace) of(call *ast.CallExpr, path string) bool {
	fn := table.Function(t.info, call.Fun)

	return fn != nil && fn.Pkg() != nil && fn.Pkg().Path() == path
}

// literal reports whether e is the address of a value that is written out there.
func literal(e *ast.UnaryExpr) bool {
	_, ok := ast.Unparen(e.X).(*ast.CompositeLit)

	return ok
}

// asks reports whether a call asks what kind of error it is given.
func (t trace) asks(call *ast.CallExpr) bool {
	fn := table.Function(t.info, call.Fun)

	return fn != nil && slices.Contains([]string{"errors.Is", "errors.As", framework + "/db.IsNotFound"}, fn.FullName())
}

// denies reports whether the function fails for the kind of error that a call asks for, as with
// a 404, and leaves for every other one after that. A function that answers in another way for
// one kind may do without the text.
func (t trace) denies(asked *ast.CallExpr, e ast.Expr) bool {
	at := t.taken(asked)
	id, ok := e.(*ast.Ident)
	if at == nil || !ok || !t.denied(at.body) {
		return false
	}
	err := t.info.ObjectOf(id)

	return slices.ContainsFunc(t.branches, func(b branch) bool {
		return b.from > at.to && b.leaves() && b.failed(t.info, err) && !slices.ContainsFunc(t.names, func(id *ast.Ident) bool {
			// The error of another call takes its place.
			assign, ok := t.parents[id].(*ast.AssignStmt)

			return ok && at.to < id.Pos() && id.Pos() < b.from && t.info.ObjectOf(id) == err && slices.Contains(assign.Lhs, ast.Expr(id))
		})
	})
}

// denied reports whether a body ends with a failure, and returns nothing else.
func (t trace) denied(body []ast.Stmt) bool {
	returns := 0
	for _, stmt := range body {
		ast.Inspect(stmt, func(n ast.Node) bool {
			if _, ok := n.(*ast.ReturnStmt); ok {
				returns++
			}

			return true
		})
	}
	if returns != 1 {
		return false
	}
	last, ok := body[len(body)-1].(*ast.ReturnStmt)

	return ok && len(last.Results) > 0 && t.failure(last.Results[len(last.Results)-1])
}

// failure reports whether e is certain to be an error, or a response with the status of one.
func (t trace) failure(e ast.Expr) bool {
	if isError(t.info.TypeOf(e)) {
		return true
	}
	call, ok := ast.Unparen(e).(*ast.CallExpr)
	if !ok || !t.of(call, framework+"/web") {
		return false
	}
	switch table.Function(t.info, call.Fun).Name() {
	case "Fail", "Invalid", "InvalidErrors":
		return true
	case "Abort", "Abortf", "WithStatus":
		status := t.info.Types[call.Args[0]].Value

		return status != nil && constant.Compare(status, token.GEQ, constant.MakeInt64(http.StatusBadRequest))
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
	at := t.taken(cond)

	return at != nil && at.leaves()
}

// taken is the branch that runs whenever cond holds, unless an earlier one does, or nil.
func (t trace) taken(cond ast.Expr) *branch {
	switch up := t.parents[cond].(type) {
	case *ast.ParenExpr:
		return t.taken(up)
	case *ast.BinaryExpr:
		if up.Op == token.LOR {
			return t.taken(up)
		}
	}
	at := slices.IndexFunc(t.branches, func(b branch) bool { return slices.Contains(b.conds, cond) })
	if at < 0 {
		return nil
	}

	return &t.branches[at]
}

// nothing reports whether e is "" or 0, or ".", which path.Base makes of "".
func (t trace) nothing(e ast.Expr) bool {
	value := t.info.Types[e].Value

	return value != nil && (value.ExactString() == `""` || value.ExactString() == `"."` || constant.Compare(constant.ToFloat(value), token.EQL, constant.MakeFloat64(0)))
}

// texts are the packages of the standard library whose functions make a text of another, or
// write it to a log, and have no value of their own for an empty one.
var texts = []string{"log", "log/slog", "net/url", "path", "path/filepath", "strconv", "strings"}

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
		if strings.HasPrefix(path+"/", framework+"/") {
			// Input may be bound to it. A model that is stored keeps the text.
			return path == framework+"/model" || !t.writes(e)
		}
		if slices.Contains(texts, path) || path == "fmt" && strings.HasPrefix(fn.Name(), "Sprint") {
			return true
		}
	}

	return fails && !slices.ContainsFunc(call.Args, t.writes)
}

// writes reports whether a function may write through e to what the body reads after the call:
// e is a pointer to a variable of the body or of the package, or one that either makes, and no
// parameter, such as its request.
func (t trace) writes(e ast.Expr) bool {
	if _, ok := t.info.TypeOf(e).Underlying().(*types.Pointer); !ok {
		return false
	}
	e = ast.Unparen(e)
	address, ok := e.(*ast.UnaryExpr)
	if ok {
		if literal(address) {
			return false
		}
		e = ast.Unparen(address.X)
	}
	id, isName := e.(*ast.Ident)
	if !isName {
		return true
	}
	v := t.info.ObjectOf(id)
	if !t.inside(v) {
		return ok || v.Parent() == v.Pkg().Scope()
	}

	return !ok && !t.own(v) || slices.ContainsFunc(t.names, func(later *ast.Ident) bool { return later.Pos() > id.Pos() && t.info.Uses[later] == v })
}

// own reports whether a pointer is certain to be the only name of what it points to: each value
// that it gets is written out there, or is found by a function that may fail.
func (t trace) own(v types.Object) bool {
	return !slices.ContainsFunc(t.names, func(id *ast.Ident) bool {
		if t.info.ObjectOf(id) != v {
			return false
		}
		var names, values []ast.Expr
		switch up := t.parents[id].(type) {
		case *ast.AssignStmt:
			names, values = up.Lhs, up.Rhs
		case *ast.ValueSpec:
			names, values = expressions(up.Names), up.Values
		case *ast.RangeStmt, *ast.Field:
			return true
		}
		at := slices.Index(names, ast.Expr(id))
		if at < 0 || len(values) == 0 {
			return false
		}
		value := ast.Unparen(values[min(at, len(values)-1)])
		if len(values) < len(names) {
			_, call := value.(*ast.CallExpr)

			return !call
		}
		address, ok := value.(*ast.UnaryExpr)

		return !ok || !literal(address)
	})
}

func expressions(names []*ast.Ident) []ast.Expr {
	all := make([]ast.Expr, len(names))
	for i, name := range names {
		all[i] = name
	}

	return all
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
	return err != nil && isError(err.Type()) && slices.ContainsFunc(t.branches, func(b branch) bool {
		return b.failed(t.info, err) && b.leaves()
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

// refusal reports whether an error is used in a branch for it that leaves, or in one for a
// kind of it that fails, such as in a log line there.
func (t trace) refusal(id *ast.Ident) bool {
	err := t.info.Uses[id]

	return slices.ContainsFunc(t.names, func(other *ast.Ident) bool {
		call, ok := t.parents[other].(*ast.CallExpr)
		if !ok || t.info.Uses[other] != err || !isError(err.Type()) || !t.asks(call) {
			return false
		}
		at := t.taken(call)

		return at != nil && at.from <= id.Pos() && id.Pos() < at.to && t.denied(at.body)
	}) || slices.ContainsFunc(t.branches, func(b branch) bool {
		return b.from <= id.Pos() && id.Pos() < b.to && b.failed(t.info, t.info.Uses[id]) && b.leaves()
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

		given := t.info.TypeOf(e)
		if results, ok := given.(*types.Tuple); ok {
			// As in return model.Find[Order](ctx, id).
			given = results.At(results.Len() - 1).Type()
		}

		return Fault(given)
	}

	return true
}
