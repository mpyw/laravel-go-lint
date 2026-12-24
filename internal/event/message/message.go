// Package message checks the messages that a notification builds: whether its
// notifiable can receive each, and whether any channel sends it.
package message

import (
	"go/ast"
	"go/token"
	"go/types"
	"slices"
	"strings"

	"golang.org/x/tools/go/analysis"
	"golang.org/x/tools/go/analysis/passes/inspect"
	"golang.org/x/tools/go/ast/inspector"

	"github.com/mpyw/laravel-go-lint/internal/event/channel"
	"github.com/mpyw/laravel-go-lint/internal/hint"
	"github.com/mpyw/laravel-go-lint/internal/model/schema"
	"github.com/mpyw/laravel-go-lint/internal/queue/jobtype"
)

// Run reads each Messages method of a notification, and reports a message that it
// returns and that the framework panics on.
func Run(pass *analysis.Pass) {
	in := pass.ResultOf[inspect.Analyzer].(*inspector.Inspector)
	in.Preorder([]ast.Node{(*ast.FuncDecl)(nil)}, func(n ast.Node) {
		decl := n.(*ast.FuncDecl)
		method := pass.TypesInfo.Defs[decl.Name].(*types.Func)
		if decl.Body == nil || !isMessages(method) {
			return
		}
		c := checker{pass, method, method.Signature().Params().At(1).Type()}
		for _, b := range c.returned(decl.Body) {
			c.check(b)
		}
	})
}

// isMessages reports whether fn is the method of a notification.Notification.
func isMessages(fn *types.Func) bool {
	sig := fn.Signature()
	params, results := sig.Params(), sig.Results()

	return fn.Name() == "Messages" && sig.Recv() != nil && !sig.Variadic() && params.Len() == 2 && results.Len() == 2 &&
		jobtype.Spell(params.At(0).Type()) == "context.Context" &&
		jobtype.Spell(results.At(0).Type()) == channel.Notification+".Messages" && jobtype.Spell(results.At(1).Type()) == "error"
}

// A checker checks the messages that a method builds for a notifiable of one type.
type checker struct {
	pass       *analysis.Pass
	method     *types.Func
	notifiable types.Type
}

// built is what a notification.Messages is known to hold: its Mail, or nil, and
// elements of its Channels.
type built struct {
	mail     ast.Expr
	channels []ast.Expr
}

// read returns what e holds, when it is a literal.
func read(e ast.Expr) (b built) {
	lit, ok := ast.Unparen(e).(*ast.CompositeLit)
	if !ok {
		return b
	}
	for _, elt := range lit.Elts {
		entry, ok := elt.(*ast.KeyValueExpr)
		switch {
		case ok && types.ExprString(entry.Key) == "Mail":
			b.mail = entry.Value
		case ok && types.ExprString(entry.Key) == "Channels":
			b.channels = elements(entry.Value)
		}
	}

	return b
}

// elements returns the elements of e, when it is a literal of a list.
func elements(e ast.Expr) (out []ast.Expr) {
	lit, ok := ast.Unparen(e).(*ast.CompositeLit)
	if !ok {
		return nil
	}
	for _, elt := range lit.Elts {
		if entry, ok := elt.(*ast.KeyValueExpr); ok {
			elt = entry.Value
		}
		out = append(out, elt)
	}

	return out
}

// returned returns what body returns beside a nil error, in literals and in
// variables. The framework drops the messages that come with an error.
func (c checker) returned(body *ast.BlockStmt) (out []built) {
	vars := map[*types.Var]bool{}
	inspectOwn(body, func(n ast.Node) {
		sent := c.sent(n)
		if id, ok := sent.(*ast.Ident); ok {
			vars[c.pass.TypesInfo.Uses[id].(*types.Var)] = true
		} else if sent != nil {
			out = append(out, read(sent))
		}
	})
	for v := range vars {
		out = append(out, c.variable(body, v))
	}

	return out
}

// sent returns the messages that n returns, when it returns them beside a nil
// error, or nil.
func (c checker) sent(n ast.Node) ast.Expr {
	ret, ok := n.(*ast.ReturnStmt)
	if !ok || len(ret.Results) != 2 || !c.pass.TypesInfo.Types[ret.Results[1]].IsNil() {
		return nil
	}

	return ret.Results[0]
}

// reaches reports whether body may return v beside a nil error after the statement
// n. It looks at the statements after n in each list around it, from the innermost
// one out, up to the first that returns.
func (c checker) reaches(body *ast.BlockStmt, n ast.Node, v *types.Var) bool {
	var lists [][]ast.Stmt
	ast.Inspect(body, func(around ast.Node) bool {
		if around == nil || around.Pos() > n.Pos() || around.End() < n.End() {
			return false
		}
		switch around := around.(type) {
		case *ast.BlockStmt:
			lists = append(lists, around.List)
		case *ast.CaseClause:
			lists = append(lists, around.Body)
		case *ast.CommClause:
			lists = append(lists, around.Body)
		}

		return true
	})
	for _, list := range slices.Backward(lists) {
		for _, stmt := range list {
			if stmt.Pos() < n.End() {
				continue
			}
			found := false
			inspectOwn(stmt, func(n ast.Node) {
				id, ok := c.sent(n).(*ast.Ident)
				found = found || ok && c.pass.TypesInfo.Uses[id] == v
			})
			if _, ends := stmt.(*ast.ReturnStmt); found || ends {
				return found
			}
		}
	}

	return false
}

// inspectOwn visits the nodes of body outside its function literals, in the order
// of the source.
func inspectOwn(body ast.Node, visit func(ast.Node)) {
	ast.Inspect(body, func(n ast.Node) bool {
		if _, ok := n.(*ast.FuncLit); ok {
			return false
		}
		visit(n)

		return n != nil
	})
}

// variable returns what v holds when body returns it beside a nil error. A value
// that a later statement replaces isn't in it, nor is one that body only returns with
// an error. Nothing is when body uses v in a way that isn't followed: other than to
// assign it or a field of it, to append to its Channels, and to return it.
func (c checker) variable(body *ast.BlockStmt, v *types.Var) (b built) {
	info := c.pass.TypesInfo
	followed := map[*ast.Ident]bool{}
	is := func(e ast.Expr) bool {
		id, ok := e.(*ast.Ident)
		if !ok || info.ObjectOf(id) != v {
			return false
		}
		followed[id] = true

		return true
	}
	field := func(e ast.Expr, name string) bool {
		sel, ok := e.(*ast.SelectorExpr)

		return ok && sel.Sel.Name == name && is(sel.X)
	}
	assign := func(to, value ast.Expr) {
		switch {
		case is(to):
			b = read(value)
		case field(to, "Mail"):
			b.mail = value
		case field(to, "Channels"):
			call, ok := value.(*ast.CallExpr)
			if ok && info.Types[call.Fun].IsBuiltin() && field(call.Args[0], "Channels") {
				// A list given with ... is no message, also when it is nil.
				if call.Ellipsis == token.NoPos {
					b.channels = slices.Concat(b.channels, call.Args[1:])
				}
			} else {
				b.channels = elements(value)
			}
		}
	}
	inspectOwn(body, func(n ast.Node) {
		switch n := n.(type) {
		case *ast.ReturnStmt:
			for _, e := range n.Results {
				is(e)
			}
		case *ast.ValueSpec:
			for i, value := range n.Values {
				assign(n.Names[i], value)
			}
		case *ast.AssignStmt:
			if len(n.Lhs) != len(n.Rhs) {
				return
			}
			before := b
			for i, value := range n.Rhs {
				assign(n.Lhs[i], value)
			}
			if !c.reaches(body, n, v) {
				b = before
			}
		}
	})
	for id, obj := range info.Uses {
		if obj == v && !followed[id] {
			return built{}
		}
	}

	return b
}

// check reports each message of b that the framework panics on. It panics on the
// first, but each of the others would be the next once that is fixed.
func (c checker) check(b built) {
	info := c.pass.TypesInfo
	if b.mail != nil && !info.Types[b.mail].IsNil() && !types.IsInterface(info.TypeOf(b.mail)) {
		c.report(b.mail, channel.Mail.Refuses(c.pass, c.notifiable))
	}
	for _, e := range b.channels {
		c.report(e, c.listed(e))
	}
}

// listed returns the framework's words for the message e in Channels, or "" when it
// may be sent. It looks the channel up by the exact type of the message
// (notification/notification.go:317), so a nil has none. Nor has a pointer to the
// message of a channel that every application has, unless the application has
// made a channel for the pointer too.
func (c checker) listed(e ast.Expr) string {
	message := c.pass.TypesInfo.Types[e]
	spelled := jobtype.Spell(message.Type)
	for _, ch := range channel.Listed {
		if spelled == ch.Message {
			return ch.Refuses(c.pass, c.notifiable)
		}
		if message.IsNil() || spelled == "*"+ch.Message && !c.hasChannel(spelled) {
			return hint.Add(schema.TypeWords("no channel sends %s: register the channel's package, or add the channel to Options.NotificationChannels", message.Type), unsent(e, message))
		}
	}

	return ""
}

// unsent returns the hint for the message e, a nil or a pointer. What the framework says
// to do is wrong for both: the channel is there, and sends the value.
func unsent(e ast.Expr, message types.TypeAndValue) string {
	if message.IsNil() {
		return "remove the nil"
	}
	fix := "put a * before it"
	if address, ok := ast.Unparen(e).(*ast.UnaryExpr); ok && address.Op == token.AND {
		fix = "remove the &"
	}

	return schema.TypeWords(fix+": a channel sends %s", types.Unalias(message.Type).(*types.Pointer).Elem())
}

// hasChannel reports whether the package makes a channel whose messages are of the
// type that spelled writes.
func (c checker) hasChannel(spelled string) bool {
	for id, instance := range c.pass.TypesInfo.Instances {
		fn, ok := c.pass.TypesInfo.Uses[id].(*types.Func)
		if ok && fn.FullName() == channel.Notification+".NewChannel" && jobtype.Spell(instance.TypeArgs.At(2)) == spelled {
			return true
		}
	}

	return false
}

// report reports words, if any, at e, unless the package calls the method itself,
// as a notification that wraps another does. Its messages may then go to a
// notifiable of another type, or be changed first. A test that calls the method
// says nothing of how it is sent.
func (c checker) report(e ast.Expr, words string) {
	if words == "" {
		return
	}
	for id, obj := range c.pass.TypesInfo.Uses {
		fn, ok := obj.(*types.Func)
		if ok && fn.Origin() == c.method && !strings.HasSuffix(c.pass.Fset.Position(id.Pos()).Filename, "_test.go") {
			return
		}
	}
	c.pass.Reportf(e.Pos(), "%s", words)
}
