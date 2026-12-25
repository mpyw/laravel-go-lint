// Package chain reads a search of go.laravel.com/search as a whole: from
// search.Query, through each method of its builder, to the one that runs it.
package chain

import (
	"go/ast"
	"go/token"
	"go/types"
	"slices"

	"golang.org/x/tools/go/analysis"
	"golang.org/x/tools/go/analysis/passes/inspect"
	"golang.org/x/tools/go/ast/inspector"

	"github.com/mpyw/laravel-go-lint/internal/database/call"
	"github.com/mpyw/laravel-go-lint/internal/variable"
)

// builder is the receiver of the methods of search.Builder.
const builder = "(*go.laravel.com/search.Builder[T])"

// terminals are the methods of search.Builder that run a search, which are those
// that take a context. TestTerminalsAreTheFrameworks reads the framework's source for
// them.
var terminals = map[string]bool{"Get": true, "Raw": true, "First": true, "Keys": true, "Paginate": true, "SimplePaginate": true}

// A Chain is a search that runs, whose methods are all known.
type Chain struct {
	// Run is the call that runs it, and Model the type that it searches.
	Run   call.Call
	Model types.Type
	// Terms is what search.Query is given.
	Terms ast.Expr
	// Steps are the methods that the builder is given, in order.
	Steps []Step
	// File is the file that the search is in.
	File *ast.File
}

// A Step is a method of the builder that a search is given.
type Step struct {
	Name string
	// At is the method's name in the code, and Args what it is given, which is
	// nil for a method expression that When calls.
	At   ast.Expr
	Args []ast.Expr
	// When is the call of When that the step depends on, or nil.
	When *ast.CallExpr
	// Shared reports that the builder with this step is in a variable that has other
	// uses.
	Shared bool
}

// With reports whether a search that has the step other has s too: s depends on no
// condition, or on that of other.
func (s Step) With(other Step) bool {
	return s.When == nil || s.When == other.When
}

// All gives each search of the package whose every method is known.
func All(pass *analysis.Pass) []Chain {
	var out []Chain
	in := pass.ResultOf[inspect.Analyzer].(*inspector.Inspector)
	for cur := range in.Root().Preorder((*ast.File)(nil)) {
		file := cur.Node().(*ast.File)
		for cur := range cur.Preorder((*ast.CallExpr)(nil)) {
			run := call.Of(pass.TypesInfo, cur.Node().(*ast.CallExpr))
			if run.Owner != builder || !terminals[run.Name] {
				continue
			}
			c := Chain{Run: run, Model: run.Model(), File: file}
			if (&reader{info: pass.TypesInfo, chain: &c}).read(run.Receiver) {
				out = append(out, c)
			}
		}
	}

	return out
}

// A reader reads the steps of a chain.
type reader struct {
	info  *types.Info
	chain *Chain
	// when is the call of When whose function is read, and base its parameter.
	when *ast.CallExpr
	base *types.Var
}

// read adds the steps of e, a builder, and reports whether it knows them all.
func (r *reader) read(e ast.Expr) bool {
	switch e := ast.Unparen(e).(type) {
	case *ast.Ident:
		v, _ := r.info.Uses[e].(*types.Var)
		if v == r.base {
			return r.base != nil
		}
		value := Value(r.info, r.chain.File, v)
		if value == nil || !r.read(value) {
			return false
		}
		if used(r.info, r.chain.File, v) > 1 {
			for i := range r.chain.Steps {
				r.chain.Steps[i].Shared = true
			}
		}

		return true
	case *ast.CallExpr:
		return r.readCall(e)
	}

	return false
}

func (r *reader) readCall(expr *ast.CallExpr) bool {
	c := call.Of(r.info, expr)
	switch {
	case c.Owner == "go.laravel.com/search" && c.Name == "Query":
		r.chain.Terms = c.Args[0]

		return r.when == nil
	case c.Owner != builder || !r.read(c.Receiver):
		return false
	case c.Name == "When":
		// When(condition()) of two results gives no function to read, and a constant
		// condition makes the step no choice.
		return r.when == nil && len(c.Args) == 2 && r.info.Types[c.Args[0]].Value == nil && r.readWhen(expr, c.Args[1])
	}
	r.chain.Steps = append(r.chain.Steps, Step{Name: c.Name, At: c.Selector, Args: c.Args, When: r.when})

	return true
}

// readWhen adds the steps of fn, the function that when is given: a method of the
// builder, or a literal that returns its parameter's.
func (r *reader) readWhen(when *ast.CallExpr, fn ast.Expr) bool {
	inner := &reader{info: r.info, chain: r.chain, when: when}
	switch fn := ast.Unparen(fn).(type) {
	case *ast.SelectorExpr:
		method := r.info.Selections[fn]
		if method == nil || method.Kind() != types.MethodExpr {
			return false
		}
		r.chain.Steps = append(r.chain.Steps, Step{Name: fn.Sel.Name, At: fn.Sel, When: when})

		return true
	case *ast.FuncLit:
		names := fn.Type.Params.List[0].Names
		if len(fn.Body.List) != 1 || len(names) == 0 {
			return false
		}
		ret, ok := fn.Body.List[0].(*ast.ReturnStmt)
		if !ok || len(ret.Results) != 1 {
			return false
		}
		inner.base, _ = r.info.Defs[names[0]].(*types.Var)

		return inner.read(ret.Results[0])
	}

	return false
}

// Value is what the local variable v of file always holds, or nil when that isn't
// known: v has other values, or gets its own from a call of several results.
func Value(info *types.Info, file *ast.File, v *types.Var) ast.Expr {
	value, at := Source(info, file, v)
	if at != 0 {
		return nil
	}

	return value
}

// Source is the expression that the local variable v of file gets its only value from,
// and v's place among the results of a call that gives several, counting from 1, or 0.
// The expression is nil when it isn't known.
func Source(info *types.Info, file *ast.File, v *types.Var) (value ast.Expr, at int) {
	// Another file may change a variable of the package.
	if v == nil || v.Parent() == v.Pkg().Scope() || variable.Changed(info, file, v) {
		return nil, 0
	}
	find := func(names []*ast.Ident, values []ast.Expr) {
		i := slices.IndexFunc(names, func(id *ast.Ident) bool { return id != nil && info.Defs[id] == v })
		switch {
		case i < 0 || len(values) == 0:
		case len(values) == len(names):
			value = values[i]
		default:
			value, at = values[0], i+1
		}
	}
	ast.Inspect(file, func(n ast.Node) bool {
		switch n := n.(type) {
		case *ast.AssignStmt:
			if n.Tok != token.DEFINE {
				break
			}
			names := make([]*ast.Ident, len(n.Lhs))
			for i, name := range n.Lhs {
				names[i] = name.(*ast.Ident)
			}
			find(names, n.Rhs)
		case *ast.ValueSpec:
			find(n.Names, n.Values)
		}

		return value == nil
	})

	return value, at
}

// used counts the uses of v in file.
func used(info *types.Info, file *ast.File, v *types.Var) int {
	n := 0
	ast.Inspect(file, func(node ast.Node) bool {
		if id, ok := node.(*ast.Ident); ok && info.Uses[id] == v {
			n++
		}

		return true
	})

	return n
}
