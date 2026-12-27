// Package chain reports the settings of go.laravel.com/ai that have no effect because
// of what else the method chain holds. Line numbers are those of go.laravel.com v0.7.0.
//
// It reads one method chain, as it is written. A setting that is made in one statement
// and undone in another may be meant, as an override of a prompt on its agent is.
package chain

import (
	"go/ast"
	"go/constant"
	"go/types"
	"slices"
	"strings"

	"golang.org/x/tools/go/analysis"
	"golang.org/x/tools/go/analysis/passes/inspect"
	"golang.org/x/tools/go/ast/inspector"
	"golang.org/x/tools/go/types/typeutil"
)

const pkg = "go.laravel.com/ai"

// A call is a call of a method of ai, on the value that the method is selected on.
type call struct {
	expr *ast.CallExpr
	sel  *ast.SelectorExpr
	// Of is the name of the type that declares the method, such as Pending.
	of string
}

func (c call) name() string { return c.sel.Sel.Name }

// method reads e as a call of a method of ai.
func method(info *types.Info, e ast.Expr) (call, bool) {
	expr, ok := ast.Unparen(e).(*ast.CallExpr)
	if !ok {
		return call{}, false
	}
	sel, ok := ast.Unparen(expr.Fun).(*ast.SelectorExpr)
	if !ok {
		// A generic method, as Pending.Output, has its type arguments after it.
		index, isIndex := ast.Unparen(expr.Fun).(*ast.IndexExpr)
		if !isIndex {
			return call{}, false
		}
		if sel, ok = index.X.(*ast.SelectorExpr); !ok {
			return call{}, false
		}
	}
	s := info.Selections[sel]
	if s == nil || s.Kind() != types.MethodVal {
		return call{}, false
	}
	fn := s.Obj().(*types.Func).Origin()
	if fn.Pkg() == nil || fn.Pkg().Path() != pkg {
		return call{}, false
	}
	recv := fn.Signature().Recv().Type()
	if p, ok := recv.(*types.Pointer); ok {
		recv = p.Elem()
	}
	of := ""
	if named, ok := recv.(*types.Named); ok {
		of = named.Obj().Name()
	}

	return call{expr, sel, of}, true
}

// Run reports the settings of each chain.
func Run(pass *analysis.Pass) {
	in := pass.ResultOf[inspect.Analyzer].(*inspector.Inspector)
	in.Preorder([]ast.Node{(*ast.CallExpr)(nil)}, func(n ast.Node) {
		c, ok := method(pass.TypesInfo, n.(*ast.CallExpr))
		if !ok {
			return
		}
		switch c.name() {
		case "Provider", "Failover":
			provider(pass, c)
		case "Run", "Stream":
			stored(pass, c)
			steps(pass, c)
		case "Response", "Vercel":
			unsent(pass, c)
		}
	})
}

// previous is the call of a method that gave the value that c is called on, when both
// calls have a value of one type: no Prompt, and no other change of the type, stands
// between them.
func previous(info *types.Info, c call) (call, bool) {
	before, ok := method(info, c.sel.X)
	if !ok || !types.Identical(info.TypeOf(before.expr), info.TypeOf(c.sel.X)) || !types.Identical(info.TypeOf(before.expr), info.TypeOf(before.sel.X)) {
		return call{}, false
	}

	return before, true
}

// provider reports the nearest Provider or Failover before c, the other of the two, that
// c undoes. Failover is Provider of a list (ai/agent.go:170, :528), so each takes the
// place of the other.
func provider(pass *analysis.Pass, c call) {
	before := c
	for {
		var ok bool
		if before, ok = previous(pass.TypesInfo, before); !ok {
			return
		}
		if before.name() == "Provider" || before.name() == "Failover" {
			break
		}
	}
	switch {
	case before.name() == c.name():
	case c.name() == "Provider":
		first := types.ExprString(c.expr.Args[0])
		// A literal in it is shortened.
		if strings.Contains(first, "literal)") || strings.Contains(first, "…") {
			first = "its provider"
		}
		pass.Report(analysis.Diagnostic{
			Pos: before.sel.Sel.Pos(), End: before.expr.End(),
			Message: "this Failover is never used, since the Provider after it replaces it: put " + first + " first in the list, and remove Provider",
		})
	default:
		lost(pass, before, c)
	}
}

// lost reports a Provider before a Failover whose list is written out, and names other
// providers only.
func lost(pass *analysis.Pass, one, list call) {
	info := pass.TypesInfo
	name, ok := named(info, one.expr.Args[0])
	// A spread list, as targets..., names no provider.
	if !ok || len(list.expr.Args) == 0 {
		return
	}
	if slices.ContainsFunc(list.expr.Args, func(e ast.Expr) bool {
		other, ok := named(info, e)

		return !ok || other == name
	}) {
		return
	}
	pass.Report(analysis.Diagnostic{
		Pos: one.sel.Sel.Pos(), End: one.expr.End(),
		Message: `"` + name + `" is never asked, since the Failover after this Provider replaces it: put ` + types.ExprString(one.expr.Args[0]) + " first in Failover",
	})
}

// named is the name of the provider that e is written to give, by ai.Provider and the
// methods of its target.
func named(info *types.Info, e ast.Expr) (string, bool) {
	if c, ok := method(info, e); ok && c.of == "ProviderTarget" {
		return named(info, c.sel.X)
	}
	expr, ok := ast.Unparen(e).(*ast.CallExpr)
	if !ok {
		return "", false
	}
	fn := typeutil.StaticCallee(info, expr)
	if fn == nil || fn.FullName() != pkg+".Provider" {
		return "", false
	}
	// An empty name stands for the default provider (ai/provider.go:177), whose name the
	// configuration gives.
	v := info.Types[expr.Args[0]].Value
	if v == nil || constant.StringVal(v) == "" {
		return "", false
	}

	return constant.StringVal(v), true
}

// stores are the methods of a prompt that make it store its conversation
// (ai/agent.go:418, :773, :781, :797). Conversation calls one of them.
var stores = []string{"Continue", "Conversation", "ForUser", "Remember"}

// starts are the methods of an agent that give a prompt that stores nothing yet. Its
// Resume stores.
var starts = []string{"ContinueWith", "Messages", "Prompt"}

// stored reports the settings of a stored conversation in a chain that goes from the
// start of a prompt to Run or Stream, and never stores one. Only flushConversation reads
// them, and it returns at once without remember (ai/loop.go:171).
//
// A run that a token resumes makes no conversation, whatever remember says
// (ai/loop.go:96). With Remember or ForUser it would store messages without the ID of one,
// so there is no fix for it.
func stored(pass *analysis.Pass, run call) {
	if run.of != "Pending" {
		return
	}
	info := pass.TypesInfo
	var settings []call
	resumes := false
	for e := run.sel.X; ; {
		c, ok := method(info, e)
		switch {
		case !ok:
			// ai.Prompt and ai.Structured start a prompt without an agent. Any other
			// expression may hold a prompt that stores.
			if !adHoc(info, e) {
				return
			}
		case c.of == "Definition" && slices.Contains(starts, c.name()):
			resumes = resumes || c.name() == "ContinueWith"
		case c.of == "Pending" && !slices.Contains(stores, c.name()):
			if c.name() == "Meta" || c.name() == "ConversationTitle" {
				settings = append(settings, c)
			}
			resumes = resumes || c.name() == "Approvals"
			e = c.sel.X

			continue
		default:
			return
		}
		break
	}
	for _, c := range settings {
		words := c.name() + " is never stored, since this prompt stores no conversation"
		if !resumes {
			words += ": add Remember() or ForUser"
		}
		pass.Report(analysis.Diagnostic{Pos: c.sel.Sel.Pos(), End: c.expr.End(), Message: words})
	}
}

// adHoc reports whether e is a call of ai.Prompt or ai.Structured.
func adHoc(info *types.Info, e ast.Expr) bool {
	expr, ok := ast.Unparen(e).(*ast.CallExpr)
	if !ok {
		return false
	}
	fn := typeutil.StaticCallee(info, expr)

	return fn != nil && fn.Pkg() != nil && fn.Pkg().Path() == pkg && fn.Signature().Recv() == nil && (fn.Name() == "Prompt" || fn.Name() == "Structured")
}

// defaultSteps is the number of steps that a run may take without MaxSteps (ai/agent.go:12).
const defaultSteps = 10

// steps reports a StepCountIs that asks for more steps than the run may take, in a
// chain that goes from ai.Agent, ai.AgentOf, ai.Prompt, or ai.Structured to Run or
// Stream. The run fails at the step after its limit (ai/loop.go:423), before the
// condition, which is read after a step, can hold.
//
// Any other condition may stop the run first, so there is no report when there is one.
// A chain that starts at a variable may have any limit, and so may a prompt of it.
func steps(pass *analysis.Pass, run call) {
	if run.of != "Pending" {
		return
	}
	info := pass.TypesInfo
	var (
		// limit and repairs are the last MaxSteps and RepairUnknownTools of the chain.
		limit, repairs ast.Expr
		conditions     []ast.Expr
		spread         bool
	)
	for e := run.sel.X; ; {
		c, ok := method(info, e)
		if !ok {
			if !adHoc(info, e) && !agent(info, e) {
				return
			}

			break
		}
		switch {
		case c.name() == "MaxSteps" && limit == nil:
			limit = c.expr.Args[0]
		case c.name() == "RepairUnknownTools" && repairs == nil:
			repairs = c.expr.Args[0]
		case c.name() == "StopWhen":
			conditions = append(conditions, c.expr.Args...)
			spread = spread || c.expr.Ellipsis.IsValid()
		}
		e = c.sel.X
	}
	if spread {
		return
	}
	most := int64(defaultSteps)
	switch {
	case limit != nil:
		n, ok := integer(info, limit)
		if !ok {
			return
		}
		// MaxSteps takes a limit below 1 as 1 (ai/agent.go:202, :559).
		most = max(n, 1)
	case repairs != nil:
		// RepairUnknownTools adds a step to a limit that MaxSteps didn't set
		// (ai/loop.go:38). One that isn't constant may.
		if v := info.Types[repairs].Value; v == nil || constant.BoolVal(v) {
			most++
		}
	}
	var first ast.Expr
	least := int64(0)
	for _, condition := range conditions {
		n, ok := counted(info, condition)
		if !ok {
			return
		}
		if first == nil || n < least {
			first, least = condition, n
		}
	}
	if first == nil || least <= most {
		return
	}
	fix := "add MaxSteps"
	if limit != nil {
		fix = "raise MaxSteps"
	}
	pass.ReportRangef(first, "StepCountIs(%d) never stops this run, since the run fails with *ai.TooManyStepsError when it needs step %d: %s(%d)", least, most+1, fix, least)
}

// integer is the value of a constant integer.
func integer(info *types.Info, e ast.Expr) (int64, bool) {
	v := info.Types[e].Value
	if v == nil {
		return 0, false
	}

	return constant.Int64Val(constant.ToInt(v))
}

// counted is the count of a condition that is written as ai.StepCountIs of a constant.
func counted(info *types.Info, e ast.Expr) (int64, bool) {
	expr, ok := ast.Unparen(e).(*ast.CallExpr)
	if !ok {
		return 0, false
	}
	fn := typeutil.StaticCallee(info, expr)
	if fn == nil || fn.FullName() != pkg+".StepCountIs" {
		return 0, false
	}

	return integer(info, expr.Args[0])
}

// agent reports whether e is a call of ai.Agent or ai.AgentOf.
func agent(info *types.Info, e ast.Expr) bool {
	expr, ok := ast.Unparen(e).(*ast.CallExpr)
	if !ok {
		return false
	}
	fn := typeutil.StaticCallee(info, expr)

	return fn != nil && fn.Pkg() != nil && fn.Pkg().Path() == pkg && fn.Signature().Recv() == nil && (fn.Name() == "Agent" || fn.Name() == "AgentOf")
}

// unsent reports the ThreadID and the RunID of a stream in a chain that goes from the
// Stream of a prompt to Response or Vercel. Only AGUI reads them (ai/stream.go:475).
//
// They change the stream that they are called on (ai/stream.go:440, :447), so a stream
// from a variable or a function may still end in AGUI.
func unsent(pass *analysis.Pass, end call) {
	var ids []call
	c, ok := method(pass.TypesInfo, end.sel.X)
	for ; ok && c.of == "Stream"; c, ok = method(pass.TypesInfo, c.sel.X) {
		if c.name() == "ThreadID" || c.name() == "RunID" {
			ids = append(ids, c)
		}
	}
	// Any other method of ai that gives a stream is the prompt's.
	if !ok {
		return
	}
	for _, c := range ids {
		pass.Report(analysis.Diagnostic{
			Pos: c.sel.Sel.Pos(), End: c.expr.End(),
			Message: c.name() + " is never sent, since only AGUI sends it and this stream ends in " + end.name() + ": remove " + c.name(),
		})
	}
}
