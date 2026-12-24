// Package binding finds the options of a console command that are lost: those that its
// Flags method binds to a field of its receiver, when that is a copy of the command.
// The framework calls Flags and then Run on one value (command.go:516, :230 of
// go.laravel.com v0.5.0), so Run sees the field as it was before Flags.
package binding

import (
	"go/ast"
	"go/token"
	"go/types"
	"slices"

	"golang.org/x/tools/go/ast/inspector"
)

// readers are the methods of a *flag.FlagSet that give the options that it holds, and
// so the variables that they are bound to.
var readers = []string{"Lookup", "Visit", "VisitAll"}

// Lost returns the first field that the method at decl, which takes a *flag.FlagSet,
// binds an option to, and that is certain to be lost. It returns nil when the receiver
// is a pointer, and when anything but the binding may reach the copy or its options
// after the method: the method keeps the address of the copy, or of a field, uses the
// receiver in a function literal, or gives it or the flag set to another function.
func Lost(info *types.Info, decl inspector.Cursor) ast.Expr {
	sig := info.Defs[decl.Node().(*ast.FuncDecl).Name].(*types.Func).Signature()
	m := method{info, sig.Recv(), sig.Params().At(0)}
	var lost ast.Expr
	for cur := range decl.Preorder((*ast.FuncLit)(nil), (*ast.Ident)(nil)) {
		id, ok := cur.Node().(*ast.Ident)
		if !ok {
			if m.usedIn(cur) {
				return nil
			}
			continue
		}
		switch info.Uses[id] {
		case m.flags:
			if isKept(cur) {
				return nil
			}
		case m.receiver:
			field := m.field(cur)
			switch {
			case m.isBound(field):
				if lost == nil {
					lost = field.Node().(ast.Expr)
				}
			case !m.isRead(field):
				return nil
			}
		}
	}

	return lost
}

// A method is a Flags method, by its receiver and its parameter.
type method struct {
	info            *types.Info
	receiver, flags *types.Var
}

// usedIn reports whether the function literal at cur uses the receiver. It may run after
// the method, as that of a flag's Func does.
func (m method) usedIn(cur inspector.Cursor) bool {
	for id := range cur.Preorder((*ast.Ident)(nil)) {
		if m.info.Uses[id.Node().(*ast.Ident)] == m.receiver {
			return true
		}
	}

	return false
}

// isKept reports whether the flag set at cur is there for anything but a method that
// gives none of its options.
func isKept(cur inspector.Cursor) bool {
	sel, ok := cur.Parent().Node().(*ast.SelectorExpr)

	return !ok || slices.Contains(readers, sel.Sel.Name)
}

// field returns the longest selector that starts at the receiver at cur and stays in
// the copy, as p.limits.days does. One that goes through a pointer, such as a receiver
// that is one, leaves it.
func (m method) field(cur inspector.Cursor) inspector.Cursor {
	for {
		sel, ok := cur.Parent().Node().(*ast.SelectorExpr)
		if !ok {
			return cur
		}
		if m.info.Selections[sel].Indirect() {
			return cur
		}
		cur = cur.Parent()
	}
}

// isBound reports whether the field at cur is there as &p.days, the variable that a
// method of the flag set, such as IntVar, binds an option to. Var and TextVar take an
// interface, whose methods may keep the address.
func (m method) isBound(cur inspector.Cursor) bool {
	address := cur.Parent()
	if !isAddress(address) {
		return false
	}
	call, ok := address.Parent().Node().(*ast.CallExpr)
	if !ok {
		return false
	}
	sel, ok := call.Fun.(*ast.SelectorExpr)
	if !ok {
		return false
	}
	set, ok := sel.X.(*ast.Ident)

	return ok && m.info.Uses[set] == m.flags && !types.IsInterface(m.info.TypeOf(sel).(*types.Signature).Params().At(0).Type())
}

func isAddress(cur inspector.Cursor) bool {
	unary, ok := cur.Node().(*ast.UnaryExpr)

	return ok && unary.Op == token.AND
}

// isRead reports whether the field at cur is there for its value, such as a default,
// which doesn't lead to the copy: it is of a basic type or a pointer, and nothing takes
// its address.
func (m method) isRead(cur inspector.Cursor) bool {
	if isAddress(cur.Parent()) {
		return false
	}
	switch types.Unalias(m.info.TypeOf(cur.Node().(ast.Expr))).(type) {
	case *types.Basic, *types.Pointer:
		return true
	}

	return false
}
