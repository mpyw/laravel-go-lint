// Package subagent reports an agent that ai.AgentTool makes a tool of, and that has a
// tool that needs an approval. Line numbers are those of go.laravel.com v0.5.0.
//
// A run that reaches such a tool pauses, and returns a response with a token, no error,
// and an Output that is the zero value of its type (ai/loop.go:618). AgentTool gives only
// the Output on (ai/tool.go:361), so the parent model reads an empty answer, or one such as
// {"Refunded":false}, which looks real. The token is gone, and the tool never runs.
package subagent

import (
	"go/ast"
	"go/constant"
	"go/token"
	"go/types"
	"slices"
	"strings"

	"golang.org/x/tools/go/analysis"
	"golang.org/x/tools/go/analysis/passes/inspect"
	"golang.org/x/tools/go/ast/inspector"
	"golang.org/x/tools/go/types/typeutil"

	"github.com/mpyw/laravel-go-lint/internal/variable"
)

const pkg = "go.laravel.com/ai"

// Run reports each sub-agent whose tool needs an approval.
func Run(pass *analysis.Pass) {
	in := pass.ResultOf[inspect.Analyzer].(*inspector.Inspector)
	r := reader{pass: pass}
	in.Preorder([]ast.Node{(*ast.CallExpr)(nil)}, func(n ast.Node) {
		call := n.(*ast.CallExpr)
		fn := typeutil.StaticCallee(pass.TypesInfo, call)
		if fn == nil || fn.Origin().FullName() != pkg+".AgentTool" || len(call.Args) != 3 {
			return
		}
		tools, ok := r.tools(call.Args[2])
		if !ok {
			return
		}
		for i, tool := range tools {
			if r.needs(tool) && r.stays(tool, tools[i+1:]) {
				pass.ReportRangef(call.Args[2], "%s", r.words(tool))

				return
			}
		}
	})
}

// words is the report of a sub-agent that has tool. The fix keeps the approval: without
// it, the tool would run and nobody would be asked.
func (r *reader) words(tool ast.Expr) string {
	name, needs, give := "a tool that needs approval", "", "that tool"
	if v, ok := r.base(tool).(*types.Var); ok {
		name, needs = v.Name(), v.Name()+" needs approval and "
		// A literal in it is shortened to its type.
		if written := types.ExprString(tool); !strings.Contains(written, "literal)") && !strings.Contains(written, "…") {
			give = written
		}
	}

	return "this sub-agent gives an empty or zero answer once it calls " + name + ", which never runs, since " + needs + "AgentTool drops the pause that asks for it: keep NeedsApproval, and give " + give + " to the agent that the handler runs"
}

type reader struct {
	pass *analysis.Pass
	// Seen are the variables whose values are being read, so that a cycle ends.
	seen []*types.Var
}

// written is the expression that e is written as: e itself, or the value that a
// variable of the package starts with and nothing changes. It returns nil for a
// variable that it can't tell, such as an exported one, which another package may change,
// and for a variable that it is already reading.
func (r *reader) written(e ast.Expr) (ast.Expr, *types.Var) {
	id, ok := ast.Unparen(e).(*ast.Ident)
	if !ok {
		return ast.Unparen(e), nil
	}
	info := r.pass.TypesInfo
	v, ok := info.Uses[id].(*types.Var)
	if !ok || v.Exported() || slices.Contains(r.seen, v) {
		return nil, nil
	}
	var value ast.Expr
	for _, file := range r.pass.Files {
		if variable.Changed(info, file, v) {
			return nil, nil
		}
		for _, decl := range file.Decls {
			gen, ok := decl.(*ast.GenDecl)
			if !ok || gen.Tok != token.VAR {
				continue
			}
			for _, spec := range gen.Specs {
				spec := spec.(*ast.ValueSpec)
				for i, name := range spec.Names {
					if info.Defs[name] == v && len(spec.Values) == len(spec.Names) {
						value = ast.Unparen(spec.Values[i])
					}
				}
			}
		}
	}

	return value, v
}

// method reads e as a call of a method of ai on a value, and returns the method, the
// value, and the arguments.
func (r *reader) method(e ast.Expr) (name string, on ast.Expr, args *ast.CallExpr, ok bool) {
	call, ok := e.(*ast.CallExpr)
	if !ok {
		return "", nil, nil, false
	}
	fun := ast.Unparen(call.Fun)
	// A generic method, as Definition.Output, has its type arguments after it.
	if index, isIndex := fun.(*ast.IndexExpr); isIndex {
		fun = index.X
	}
	sel, ok := fun.(*ast.SelectorExpr)
	if !ok {
		return "", nil, nil, false
	}
	s := r.pass.TypesInfo.Selections[sel]
	if s == nil || s.Kind() != types.MethodVal || s.Obj().Pkg() == nil || s.Obj().Pkg().Path() != pkg {
		return "", nil, nil, false
	}

	return sel.Sel.Name, sel.X, call, true
}

// rebuilds are the methods of an agent after which the tools of a step may not be the
// ones that are given to Tools. The hooks of PrepareStep and OnStepStart are given the
// step to change, and its tools are read after them (ai/loop.go:393, :399, :406).
var rebuilds = []string{"OnStepStart", "PrepareStep", "ToolChoice", "Use"}

// tools are the tools of the agent that e is written as, in their order. It reports
// false when they aren't all known, or when a step may have others.
func (r *reader) tools(e ast.Expr) ([]ast.Expr, bool) {
	e, v := r.written(e)
	if v != nil {
		r.seen = append(r.seen, v)
		defer func() { r.seen = r.seen[:len(r.seen)-1] }()
	}
	if name, on, call, ok := r.method(e); ok {
		if slices.Contains(rebuilds, name) {
			return nil, false
		}
		tools, ok := r.tools(on)
		if name == "Tools" {
			// A list that is spread, as list..., is a tool without a known name here.
			tools = append(tools, call.Args...)
		}

		return tools, ok
	}
	switch name, call := r.function(e); name {
	case "Agent", "AgentOf":
		return nil, true
	case "WithOutput":
		// It keeps the tools of the agent that it is given.
		return r.tools(call.Args[0])
	}

	return nil, false
}

// function reads e as a call of a function of ai, and returns its name, or "".
func (r *reader) function(e ast.Expr) (string, *ast.CallExpr) {
	call, ok := e.(*ast.CallExpr)
	if !ok {
		return "", nil
	}
	fn := typeutil.StaticCallee(r.pass.TypesInfo, call)
	if fn == nil || fn.Pkg() == nil || fn.Pkg().Path() != pkg || fn.Signature().Recv() != nil {
		return "", nil
	}

	return fn.Name(), call
}

// stays reports whether each of later is certain to have another name than tool. A later
// tool takes the place of an earlier one of its name (ai/loop.go:1185).
func (r *reader) stays(tool ast.Expr, later []ast.Expr) bool {
	name := r.name(tool)

	return !slices.ContainsFunc(later, func(e ast.Expr) bool {
		other := r.name(e)

		return name == "" || other == "" || other == name
	})
}

// makers are the functions that make a tool of the name that is their first argument. No
// method of a tool changes it.
var makers = []string{"AgentTool", "Client", "Dynamic", "Function"}

// name is the name of the tool that e is written as, or "" when it isn't known.
func (r *reader) name(e ast.Expr) string {
	e, v := r.written(e)
	if v != nil {
		r.seen = append(r.seen, v)
		defer func() { r.seen = r.seen[:len(r.seen)-1] }()
	}
	if _, on, _, ok := r.method(e); ok {
		return r.name(on)
	}
	made, call := r.function(e)
	if !slices.Contains(makers, made) {
		return ""
	}
	value := r.pass.TypesInfo.Types[call.Args[0]].Value
	if value == nil {
		return ""
	}

	return constant.StringVal(value)
}

// base is the variable that the methods of a tool start from, through each variable
// that is made of another, or nil.
func (r *reader) base(e ast.Expr) types.Object {
	var base types.Object
	seen := len(r.seen)
	defer func() { r.seen = r.seen[:seen] }()
	for {
		if _, on, _, ok := r.method(ast.Unparen(e)); ok {
			e = on

			continue
		}
		id, ok := ast.Unparen(e).(*ast.Ident)
		if !ok {
			return base
		}
		base = r.pass.TypesInfo.Uses[id]
		value, v := r.written(e)
		if value == nil {
			return base
		}
		r.seen = append(r.seen, v)
		e = value
	}
}

// needs reports whether the tool that e is written as is certain to need approval. The
// last of NeedsApproval and NeedsApprovalWhen counts (ai/tool.go:154), and the check of
// NeedsApprovalWhen may say no.
func (r *reader) needs(e ast.Expr) bool {
	e, v := r.written(e)
	if v != nil {
		r.seen = append(r.seen, v)
		defer func() { r.seen = r.seen[:len(r.seen)-1] }()
	}
	for {
		name, on, _, ok := r.method(e)
		if !ok {
			return false
		}
		switch name {
		case "NeedsApproval":
			return true
		case "NeedsApprovalWhen":
			return false
		}
		inner, v := r.written(on)
		if v != nil {
			return r.needs(on)
		}
		e = inner
	}
}
