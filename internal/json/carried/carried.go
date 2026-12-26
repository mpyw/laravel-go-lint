// Package carried reports the values of log.WithHidden that a queued job or a workflow
// can't carry. A push of a job stores the hidden values of its context as JSON beside the
// job (marshal, queue/payload.go:109), and the start of a workflow does so too
// (encodeContext, workflow/advance.go:390). A value that nothing stores is right, so only
// one that is certain to reach such a call has a report. Line numbers are those of
// go.laravel.com v0.5.0.
package carried

import (
	"go/ast"
	"go/constant"
	"go/token"
	"go/types"
	"slices"

	"golang.org/x/tools/go/analysis"
	"golang.org/x/tools/go/analysis/passes/inspect"
	"golang.org/x/tools/go/ast/edge"
	"golang.org/x/tools/go/ast/inspector"
	"golang.org/x/tools/go/types/typeutil"

	"github.com/mpyw/laravel-go-lint/internal/json/stored"
	"github.com/mpyw/laravel-go-lint/internal/queue/dispatch"
	"github.com/mpyw/laravel-go-lint/internal/validation/entry"
	"github.com/mpyw/laravel-go-lint/internal/variable"
)

const (
	log     = "go.laravel.com/log"
	push    = "go.laravel.com/queue.Dispatch"
	start   = "go.laravel.com/workflow."
	pending = "(*go.laravel.com/workflow.PendingStart)."
)

// acts are the functions that store the context of their first argument, with what they do.
// The sync connection runs a job at once, and stores nothing, so the first words name the
// worker. A chain of queue.OnConnection may name that connection, and isn't read.
var acts = map[string]string{
	push:                  "dispatch to a worker with the hidden value %s",
	start + "Start":       "start of a workflow with the hidden value %s",
	start + "StartOnce":   "start of a workflow with the hidden value %s",
	pending + "Start":     "start of a workflow with the hidden value %s",
	pending + "StartOnce": "start of a workflow with the hidden value %s",
}

// wrappers are the functions that give the context of their first argument with something
// added that is no hidden value, or without something else.
var wrappers = map[string]bool{
	log + ".With":                    true,
	log + ".Without":                 true,
	"go.laravel.com/lang.WithLocale": true,
	"context.WithCancel":             true,
	"context.WithCancelCause":        true,
	"context.WithDeadline":           true,
	"context.WithDeadlineCause":      true,
	"context.WithTimeout":            true,
	"context.WithTimeoutCause":       true,
	"context.WithValue":              true,
	"context.WithoutCancel":          true,
}

// Run reports each hidden value that a call in the same function is certain to store.
func Run(pass *analysis.Pass) {
	if !slices.ContainsFunc(pass.Pkg.Imports(), func(pkg *types.Package) bool { return pkg.Path() == log }) {
		return
	}
	reported := map[ast.Expr]bool{}
	in := pass.ResultOf[inspect.Analyzer].(*inspector.Inspector)
	for cur := range in.Root().Preorder((*ast.CallExpr)(nil)) {
		call := cur.Node().(*ast.CallExpr)
		fn := typeutil.StaticCallee(pass.TypesInfo, call)
		if fn == nil || acts[fn.FullName()] == "" {
			continue
		}
		// A test may record the jobs with a fake, which stores none.
		if fn.FullName() == push && dispatch.InTest(pass, call.Pos()) {
			continue
		}
		for _, value := range hidden(pass.TypesInfo, entry.Args(pass.TypesInfo, call)[0], cur) {
			if !reported[value] {
				reported[value] = true
				stored.Given(pass, value, stored.Value{Act: acts[fn.FullName()]})
			}
		}
	}
}

// hidden returns the hidden values that the context e, in the code at cur, is certain to
// carry. A later value of the same key replaces an earlier one.
func hidden(info *types.Info, e ast.Expr, cur inspector.Cursor) (values []ast.Expr) {
	var replaced []string
	for {
		switch at := ast.Unparen(e).(type) {
		case *ast.Ident:
			v, ok := info.Uses[at].(*types.Var)
			if !ok {
				return values
			}
			if e, cur = last(info, v, cur); e == nil {
				return values
			}
		case *ast.CallExpr:
			fn := typeutil.StaticCallee(info, at)
			if fn == nil || len(at.Args) == 0 {
				return values
			}
			switch name := fn.FullName(); {
			case wrappers[name]:
			case name == log+".WithHidden" && len(at.Args) == 3:
				keys, known := constants(info, at.Args[1:2])
				if len(replaced) == 0 || known && !slices.Contains(replaced, keys[0]) {
					values = append(values, at.Args[2])
				}
				// The key may be that of any value that was added before.
				if !known {
					return values
				}
				replaced = append(replaced, keys...)
			case name == log+".WithoutHidden":
				keys, known := constants(info, at.Args[1:])
				if !known {
					return values
				}
				replaced = append(replaced, keys...)
			default:
				return values
			}
			e = at.Args[0]
		default:
			return values
		}
	}
}

// constants returns the constant texts of args, and whether each has one.
func constants(info *types.Info, args []ast.Expr) (texts []string, ok bool) {
	for _, arg := range args {
		value := info.Types[arg].Value
		if value == nil {
			return nil, false
		}
		texts = append(texts, constant.StringVal(value))
	}

	return texts, true
}

// last returns the expression that v got its value from when the code at cur runs, and the
// statement that gives it, or nil when that isn't certain. It reads the statements before
// cur in its block, and before the blocks around it, up to the function. A statement among
// them that may change v on some path only ends the search, and so does one around cur,
// such as a loop that changes v later.
func last(info *types.Info, v *types.Var, cur inspector.Cursor) (ast.Expr, inspector.Cursor) {
	if elsewhere(info, v, cur) {
		return nil, cur
	}
	for {
		if _, ok := cur.Node().(ast.Stmt); ok && listed(cur) {
			for before, ok := cur.PrevSibling(); ok && listed(before); before, ok = before.PrevSibling() {
				if value, given := assigned(info, before.Node(), v); given {
					return value, before
				}
				if variable.Changed(info, before.Node(), v) {
					return nil, cur
				}
			}
		}
		cur = cur.Parent()
		switch n := cur.Node().(type) {
		case *ast.BlockStmt:
		case *ast.FuncLit, *ast.FuncDecl, *ast.File:
			return nil, cur
		case ast.Stmt:
			if variable.Changed(info, n, v) {
				return nil, cur
			}
		}
	}
}

// listed reports whether the statement at cur is one of a list, after which the next runs.
func listed(cur inspector.Cursor) bool {
	kind, _ := cur.ParentEdge()

	return slices.Contains([]edge.Kind{edge.BlockStmt_List, edge.CaseClause_Body, edge.CommClause_Body}, kind)
}

// assigned returns the expression that the statement n gives v, or nil when that is one
// result of several that isn't the first, and whether n gives v a value.
func assigned(info *types.Info, n ast.Node, v *types.Var) (value ast.Expr, given bool) {
	pick := func(i int, id ast.Expr, values []ast.Expr) {
		if id, ok := ast.Unparen(id).(*ast.Ident); !ok || info.Defs[id] != v && info.Uses[id] != v {
			return
		}
		given = true
		if i < len(values) {
			value = values[i]
		}
	}
	switch n := n.(type) {
	case *ast.AssignStmt:
		for i, id := range n.Lhs {
			pick(i, id, n.Rhs)
		}
	case *ast.DeclStmt:
		for _, spec := range n.Decl.(*ast.GenDecl).Specs {
			if spec, ok := spec.(*ast.ValueSpec); ok {
				for i, id := range spec.Names {
					pick(i, id, spec.Values)
				}
			}
		}
	}

	return value, given
}

// elsewhere reports whether code out of the order of the statements may change v: a
// function literal, what gets its address, a goto, or another function.
func elsewhere(info *types.Info, v *types.Var, cur inspector.Cursor) bool {
	var body inspector.Cursor
	for body = range cur.Enclosing((*ast.FuncDecl)(nil), (*ast.FuncLit)(nil)) {
	}
	if !body.Valid() || v.Pos() < body.Node().Pos() || v.Pos() >= body.Node().End() {
		return true
	}
	for n := range body.Preorder((*ast.FuncLit)(nil), (*ast.UnaryExpr)(nil), (*ast.BranchStmt)(nil)) {
		switch n := n.Node().(type) {
		case *ast.FuncLit:
			if (v.Pos() < n.Pos() || v.Pos() >= n.End()) && variable.Changed(info, n, v) {
				return true
			}
		case *ast.UnaryExpr:
			if n.Op == token.AND && variable.Changed(info, n, v) {
				return true
			}
		case *ast.BranchStmt:
			if n.Tok == token.GOTO {
				return true
			}
		}
	}

	return false
}
