// Package approval reports an agent that ai.AgentTool is given and that has a tool which
// always needs a human's approval. A sub-agent can't pause, so each call of that tool fails,
// and only the parent agent is told. Line numbers are those of go.laravel.com at 37b0a07c.
package approval

import (
	"go/ast"
	"go/types"
	"slices"

	"golang.org/x/tools/go/analysis"
	"golang.org/x/tools/go/analysis/passes/inspect"
	"golang.org/x/tools/go/ast/inspector"

	"github.com/mpyw/laravel-go-lint/internal/database/call"
	"github.com/mpyw/laravel-go-lint/internal/variable"
)

// The package, and the receivers of its methods that are read.
const (
	pkg          = "go.laravel.com/ai"
	definition   = "(" + pkg + ".Definition[T])"
	functionTool = "(" + pkg + ".FunctionTool[In])"
	dynamicTool  = "(" + pkg + ".DynamicTool)"
)

// keeps are the methods of an agent that leave its tools as they are. PrepareStep,
// OnStepStart, and Use aren't here: their functions are given each step before its tools are
// read, and may replace them (ai/loop.go:454, :460, :473).
var keeps = []string{
	"CacheInstructions", "CacheToolDefinitions", "Failover", "Header", "Instructions",
	"MaxConversationMessages", "MaxOutputTokens", "MaxSteps", "Model", "OnStart", "OnStepFinish",
	"OnToolFinish", "OnToolStart", "Option", "Output", "Provider", "Reasoning", "RepairToolCall",
	"RepairUnknownTools", "Schema", "Seed", "StopSequences", "StopWhen", "Temperature", "Timeout",
	"ToolChoice", "ToolConcurrency", "TopP",
}

// named are the functions of ai that are given the name of their tool first, and fixed those
// that name it themselves.
var named = []string{"AgentTool", "Client", "Dynamic", "Function", "SimilaritySearchUsing"}

var fixed = map[string]string{
	"CodeExecution": "code_execution", "FileSearch": "file_search", "SimilaritySearch": "similarity_search",
	"WebFetch": "web_fetch", "WebSearch": "web_search",
}

// A tool is what is certain of a tool.
type tool struct {
	// Name is "" when the code doesn't show it.
	name string
	// Asks is whether each call of the tool is certain to need an approval.
	asks bool
}

type reader struct {
	pass *analysis.Pass
	root inspector.Cursor
}

// Run reports each such tool at the AgentTool.
func Run(pass *analysis.Pass) {
	r := reader{pass, pass.ResultOf[inspect.Analyzer].(*inspector.Inspector).Root()}
	for c := range r.root.Preorder((*ast.CallExpr)(nil)) {
		expr := c.Node().(*ast.CallExpr)
		made := call.Of(pass.TypesInfo, expr)
		if made.Owner != pkg || made.Name != "AgentTool" {
			continue
		}
		// There is none when the arguments are one call of several results.
		name := r.tool(expr).name
		if name == "" {
			continue
		}
		tools, _ := r.tools(made.Args[2])
		for _, t := range tools {
			if t.asks && t.name != "" {
				pass.ReportRangef(expr, "%q can never run its tool %q, since the tool needs an approval and a sub-agent can't wait for one: move %q to the parent agent", name, t.name, t.name)
			}
		}
	}
}

// tools are the tools of the agent that e gives, in their order. It is false when something
// may give the agent others.
func (r reader) tools(e ast.Expr) ([]tool, bool) {
	c := r.call(e)
	switch {
	case c.Owner == pkg && (c.Name == "Agent" || c.Name == "AgentOf"):
		return nil, true
	case c.Owner == pkg && c.Name == "WithOutput":
		return r.tools(c.Args[0])
	case c.Owner == definition && slices.Contains(keeps, c.Name):
		return r.tools(c.Receiver)
	case c.Owner == definition && c.Name == "Tools":
		tools, ok := r.tools(c.Receiver)
		if !ok {
			return nil, false
		}
		before := len(tools)
		for _, arg := range c.Args {
			t := r.tool(arg)
			// The last tool of a name takes the place of the others (ai/loop.go:1189). One
			// whose name isn't known, such as a spread list, may do so for those of an
			// earlier Tools. Nobody writes two of one name in a single list.
			for i := range tools {
				if tools[i].name == t.name || t.name == "" && i < before {
					tools[i].asks = false
				}
			}
			tools = append(tools, t)
		}

		return tools, true
	}

	return nil, false
}

// tool reads the tool that e gives.
func (r reader) tool(e ast.Expr) tool {
	c := r.call(e)
	switch {
	case c.Owner == functionTool || c.Owner == dynamicTool:
		t := r.tool(c.Receiver)
		// NeedsApprovalWhen takes the place of NeedsApproval, and the other way round
		// (ai/tool.go:159, :170, :214, :221).
		t.asks = c.Name == "NeedsApproval" || t.asks && c.Name != "NeedsApprovalWhen"

		return t
	case c.Owner == pkg && slices.Contains(named, c.Name):
		name, _ := variable.Text(r.pass.TypesInfo, c.Args[0])

		return tool{name: name}
	case c.Owner == pkg:
		return tool{name: fixed[c.Name]}
	}

	return tool{}
}

// call is the call that gave the value of e, which may be in a variable that the package sets
// once. It has no Owner when e is anything else.
func (r reader) call(e ast.Expr) call.Call {
	for {
		switch x := ast.Unparen(e).(type) {
		case *ast.CallExpr:
			return call.Of(r.pass.TypesInfo, x)
		case *ast.Ident:
			e = r.value(x)
		default:
			return call.Call{}
		}
	}
}

// value is what the variable that id names is declared with, or nil when it isn't declared
// with a value of its own, or when code of the package may change it.
func (r reader) value(id *ast.Ident) ast.Expr {
	info := r.pass.TypesInfo
	v, ok := info.Uses[id].(*types.Var)
	if !ok || slices.ContainsFunc(r.pass.Files, func(f *ast.File) bool { return variable.Changed(info, f, v) }) {
		return nil
	}
	for c := range r.root.Preorder((*ast.Ident)(nil)) {
		if info.Defs[c.Node().(*ast.Ident)] != v {
			continue
		}
		_, i := c.ParentEdge()
		switch parent := c.Parent().Node().(type) {
		case *ast.AssignStmt:
			if len(parent.Lhs) == len(parent.Rhs) {
				return parent.Rhs[i]
			}
		case *ast.ValueSpec:
			if len(parent.Names) == len(parent.Values) {
				return parent.Values[i]
			}
		}
	}

	return nil
}
