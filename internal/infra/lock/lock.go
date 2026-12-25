// Package lock reports the locks of go.laravel.com/cache that keep nobody out, and
// those that are never released. The framework says nothing of either. Line numbers
// are those of go.laravel.com v0.5.0.
package lock

import (
	"go/ast"
	"go/constant"
	"go/types"
	"slices"
	"time"

	"golang.org/x/tools/go/analysis"
	"golang.org/x/tools/go/analysis/passes/inspect"
	"golang.org/x/tools/go/ast/inspector"
	"golang.org/x/tools/go/types/typeutil"

	"github.com/mpyw/laravel-go-lint/internal/queue/dispatch"
	"github.com/mpyw/laravel-go-lint/internal/queue/jobtype"
)

const (
	cache = "go.laravel.com/cache."
	held  = "(*go.laravel.com/cache.AtomicLock)."

	nanoseconds = ", since a number without a unit is in nanoseconds: multiply it by its unit, such as time.Second"

	expired    = "this lifetime of %s is over as soon as the lock is taken, so the lock keeps nobody out" + nanoseconds
	impatient  = "this wait of %s is over at once, so %s fails whenever another holds the lock" + nanoseconds
	unowned    = "this Release never frees the lock, since each cache.Lock has an owner of its own, and only the owner that took a lock frees it: call Release on the lock that was acquired, or on one that cache.RestoreLock makes with its Owner"
	unread     = "the code after this Acquire runs while another holds the lock too, since the first result is dropped: read it, and go on only when it is true"
	unreadWait = "the code after this Block runs while another holds the lock too, since the error is dropped: read it, and go on only when it is nil"
)

// lifetimes and waits are the places of a time.Duration in the arguments of the
// functions that take one. TestDurationsAreTheFrameworks reads them from its source.
var (
	lifetimes = map[string]int{
		cache + "Lock":                       1,
		"(*go.laravel.com/cache.Cache).Lock": 1,
		held + "RefreshFor":                  1,
	}
	waits = map[string]int{
		held + "Block":    1,
		held + "BlockRun": 1,
	}
)

// takers are the methods that take the lock for its lifetime, and idle those that
// neither take it nor read its lifetime. TestMethodsAreTheFrameworks has each of the
// framework's in one of them.
var (
	takers = []string{"Acquire", "Block", "BlockRun", "Refresh", "Run"}
	idle   = []string{"ForceRelease", "IsLocked", "IsOwned", "Owner", "RefreshFor", "Release"}
)

// A use is a place where a lock in a variable is read. Method is "" when it isn't a
// call of one, so that other code gets the lock.
type use struct {
	method string
	call   *ast.CallExpr
	// around is the statement that the call is, or whose value it is.
	around ast.Node
}

// A lock is a call of cache.Lock, and the use of what it returns.
type lock struct {
	made *ast.CallExpr
	use  use
}

// A checker holds the locks of a package that are in variables.
type checker struct {
	pass *analysis.Pass
	// made has the call of cache.Lock that each variable of a function starts with.
	made map[*types.Var]*ast.CallExpr
	uses map[*types.Var][]use
	// restored has the variables that start with a call of cache.RestoreLock. An Acquire
	// of such a lock always fails (cache/lock.go:55), so no other result says anything.
	restored map[*types.Var]bool
}

// Run reports the locks of a package. A test may take a lock wrongly on purpose, so
// it has no report.
func Run(pass *analysis.Pass) {
	c := checker{pass, map[*types.Var]*ast.CallExpr{}, map[*types.Var][]use{}, map[*types.Var]bool{}}
	var locks []lock
	var read []*types.Var
	in := pass.ResultOf[inspect.Analyzer].(*inspector.Inspector)
	in.WithStack([]ast.Node{(*ast.CallExpr)(nil), (*ast.Ident)(nil)}, func(n ast.Node, push bool, stack []ast.Node) bool {
		if !push {
			return true
		}
		if call, ok := n.(*ast.CallExpr); ok {
			c.unit(call)
			if c.isNew(call) {
				locks = append(locks, lock{call, useOf(stack)})
			}

			return true
		}
		id := n.(*ast.Ident)
		if v, ok := pass.TypesInfo.Defs[id].(*types.Var); ok {
			if call := value(id, stack[len(stack)-2]); call != nil && c.isNew(call) {
				c.made[v] = call
			} else if call != nil {
				fn := c.callee(call)
				c.restored[v] = fn != nil && fn.Pkg() != nil && fn.Pkg().Path()+"." == cache && fn.Name() == "RestoreLock"
			}
		} else if v, ok := pass.TypesInfo.Uses[id].(*types.Var); ok && jobtype.Spell(v.Type()) == "*"+cache+"AtomicLock" {
			if c.uses[v] == nil {
				read = append(read, v)
			}
			c.uses[v] = append(c.uses[v], useOf(stack))
		}

		return true
	})
	variables := map[*ast.CallExpr]*types.Var{}
	for v, call := range c.made {
		variables[call] = v
	}
	for _, l := range locks {
		uses := []use{l.use}
		if v := variables[l.made]; v != nil {
			uses = c.uses[v]
		} else if l.use.method == "Release" {
			c.report(l.use.call, unowned)
		}
		if slices.ContainsFunc(uses, func(u use) bool { return !slices.Contains(idle, u.method) }) {
			c.brief(l.made, lifetimes[c.callee(l.made).FullName()])
		}
	}
	for _, v := range read {
		c.check(v, c.uses[v])
	}
}

// report reports words at n, but not in a test.
func (c checker) report(n analysis.Range, words string, args ...any) {
	if !dispatch.InTest(c.pass, n.Pos()) {
		c.pass.ReportRangef(n, words, args...)
	}
}

// callee is the function that call calls by its name, or nil.
func (c checker) callee(call *ast.CallExpr) *types.Func {
	return typeutil.StaticCallee(c.pass.TypesInfo, call)
}

// isNew reports whether call makes a lock with an owner of its own.
func (c checker) isNew(call *ast.CallExpr) bool {
	fn := c.callee(call)

	return fn != nil && (fn.FullName() == cache+"Lock" || fn.FullName() == "(*go.laravel.com/cache.Cache).Lock")
}

// value is the call that id, which parent declares, starts with, or nil.
func value(id *ast.Ident, parent ast.Node) *ast.CallExpr {
	var names, values []ast.Expr
	switch parent := parent.(type) {
	case *ast.AssignStmt:
		names, values = parent.Lhs, parent.Rhs
	case *ast.ValueSpec:
		values = parent.Values
		for _, name := range parent.Names {
			names = append(names, name)
		}
	}
	i := slices.Index(names, ast.Expr(id))
	if i < 0 || len(names) != len(values) {
		return nil
	}
	call, _ := ast.Unparen(values[i]).(*ast.CallExpr)

	return call
}

// useOf tells how the last node of stack, a lock, is used.
func useOf(stack []ast.Node) use {
	i := outer(stack, len(stack)-1)
	selector, ok := stack[i-1].(*ast.SelectorExpr)
	if !ok {
		return use{}
	}
	i = outer(stack, i-1)
	call, ok := stack[i-1].(*ast.CallExpr)
	if !ok || call.Fun != stack[i] {
		return use{}
	}

	return use{selector.Sel.Name, call, stack[outer(stack, i-1)-1]}
}

// outer is the place in stack of the outermost parentheses around the node at i, or i.
func outer(stack []ast.Node, i int) int {
	for {
		if _, ok := stack[i-1].(*ast.ParenExpr); !ok {
			return i
		}
		i--
	}
}

// unit reports a wait of call that has no unit, and a lifetime that a held lock is
// given.
func (c checker) unit(call *ast.CallExpr) {
	fn := c.callee(call)
	if fn == nil {
		return
	}
	if at, ok := waits[fn.FullName()]; ok {
		if short := c.short(call, at); short > 0 {
			c.report(call.Args[at], impatient, short, fn.Name())
		}
	} else if fn.FullName() == held+"RefreshFor" {
		c.brief(call, lifetimes[fn.FullName()])
	}
}

// brief reports the lifetime at a place in the arguments of call when it has no unit.
func (c checker) brief(call *ast.CallExpr, at int) {
	if short := c.short(call, at); short > 0 {
		c.report(call.Args[at], expired, short)
	}
}

// short is the argument of call at a place when it is a constant without a unit, or 0. One that names a time.Duration has a unit, as 5*time.Second does, and one
// of a millisecond or more is a number of nanoseconds on purpose.
func (c checker) short(call *ast.CallExpr, at int) time.Duration {
	// One call may give all the arguments.
	if at >= len(call.Args) {
		return 0
	}
	value := c.pass.TypesInfo.Types[call.Args[at]].Value
	if value == nil {
		return 0
	}
	unit := false
	ast.Inspect(call.Args[at], func(n ast.Node) bool {
		id, ok := n.(*ast.Ident)
		if !ok {
			return true
		}
		constant, ok := c.pass.TypesInfo.Uses[id].(*types.Const)
		unit = unit || ok && jobtype.Spell(constant.Type()) == "time.Duration"

		return true
	})
	n, _ := constant.Int64Val(constant.ToInt(value))
	if unit || time.Duration(n) >= time.Millisecond {
		return 0
	}

	return time.Duration(n)
}

// check reports what is wrong with the uses of the lock v, when each of them is known.
func (c checker) check(v *types.Var, uses []use) {
	var took, released []use
	for _, u := range uses {
		switch {
		case u.method == "Release":
			released = append(released, u)
		case slices.Contains(takers, u.method):
			took = append(took, u)
		case u.method != "IsLocked" && u.method != "ForceRelease":
			return
		}
	}
	if len(took) == 0 && c.made[v] != nil && v.Parent() != c.pass.Pkg.Scope() {
		for _, u := range released {
			c.report(u.call, unowned)
		}
	}
	if len(took) != 1 || len(released) == 0 || c.restored[v] {
		return
	}
	switch _, alone := took[0].around.(*ast.ExprStmt); {
	case took[0].method == "Acquire" && (alone || dropsFirst(took[0].around)):
		c.report(took[0].call, unread)
	case took[0].method == "Block" && alone:
		c.report(took[0].call, unreadWait)
	}
}

// dropsFirst reports whether n assigns the first of the two results of an Acquire to
// nothing, and keeps the second. Code that drops both says that it goes on.
func dropsFirst(n ast.Node) bool {
	assign, ok := n.(*ast.AssignStmt)
	if !ok {
		return false
	}
	blank := func(e ast.Expr) bool {
		id, ok := e.(*ast.Ident)

		return ok && id.Name == "_"
	}

	return blank(assign.Lhs[0]) && !blank(assign.Lhs[1])
}
