// Package userless reports a job that reads the logged-in user, or a scope of its token,
// from the context of its own Handle or Failed. A job has no user on any connection, sync
// too: the context of a run is without the guard (queues.go:94), so auth.ID is "" (auth/auth.go:115),
// and ai.OwnerFromContext gives an empty Owner, whose ownership nothing checks
// (ai/conversation.go:241). auth.TokenCan is false for any scope (auth/scopes.go:36).
// Nothing fails. Line numbers are those of go.laravel.com v0.7.0. auth.User and auth.Check
// panic there, with a message that says why. auth.TokenCanFor is true there, and asks of a
// user that it is given, so it has no report.
package userless

import (
	"cmp"
	"go/ast"
	"go/token"
	"go/types"
	"slices"

	"golang.org/x/tools/go/analysis"
	"golang.org/x/tools/go/types/typeutil"

	"github.com/mpyw/laravel-go-lint/internal/queue/dispatch"
	"github.com/mpyw/laravel-go-lint/internal/queue/jobtype"
	"github.com/mpyw/laravel-go-lint/internal/queue/optional"
	"github.com/mpyw/laravel-go-lint/internal/typename"
	"github.com/mpyw/laravel-go-lint/internal/variable"
)

// reads are the functions that read the user of a context and give an empty value
// without one, by their full names, with what each report says.
var reads = map[string]string{
	"go.laravel.com/auth.ID": "auth.ID is empty here, since a job runs without the user who dispatched it: " +
		"store the user's ID in a field of %s",
	owner: "this Owner has no user, so ai %[2]s, since a job runs without the user who dispatched it: " +
		"store the user's ID in a field of %[1]s, and pass that to ai.OwnerFor",
	can: "auth.TokenCan is always false here, since a job runs without the user who dispatched it: " +
		"call it before the dispatch, and store the answer in a field of %s",
}

const (
	can   = "go.laravel.com/auth.TokenCan"
	owner = "go.laravel.com/ai.OwnerFromContext"

	unchecked = "doesn't check whose conversation it is"
	// anyUse is of an Owner that goes to a variable, or to Conversation or ForUser, which
	// may read or start one. ForUser reads one when the chain has a Continue too.
	anyUse = "can read anyone's conversation with it, or store one without its user"
)

// owned says what each function of ai does with an Owner without a user (ai/agent.go:415,
// :769, :794, and ai/conversation.go:233 to :331). No other function of ai with
// one of these names takes an Owner.
var owned = map[string]string{
	"ListFor":        "lists no conversation",
	"Continue":       unchecked,
	"Delete":         unchecked,
	"Find":           unchecked,
	"Messages":       unchecked,
	"RecentMessages": unchecked,
	"Resume":         unchecked,
}

// Run reports those reads in the Handle and Failed methods of the package's jobs. A
// type is known to be a job when the package dispatches or lists it, among jobs, or
// when it has JobOptions.
func Run(pass *analysis.Pass, jobs []dispatch.Value) {
	declared := map[*types.TypeName]types.Type{}
	add := func(t types.Type) {
		if !jobtype.IsJob(t) && !jobtype.IsJob(jobtype.Addressed(t)) {
			return
		}
		if pointer, ok := types.Unalias(t).(*types.Pointer); ok {
			t = pointer.Elem()
		}
		if named, ok := types.Unalias(t).(*types.Named); ok && named.Obj().Pkg() == pass.Pkg {
			declared[named.Obj()] = named
		}
	}
	for _, job := range jobs {
		add(job.Type)
	}
	for _, name := range pass.Pkg.Scope().Names() {
		if object, ok := pass.Pkg.Scope().Lookup(name).(*types.TypeName); ok {
			if options := jobtype.Method(jobtype.Addressed(object.Type()), "JobOptions"); options != nil && options.Signature().Results().Len() == 1 &&
				typename.Is(options.Signature().Results().At(0).Type(), "go.laravel.com/queue.Options") {
				add(object.Type())
			}
		}
	}
	seen := map[*ast.FuncDecl]bool{}
	for _, name := range pass.Pkg.Scope().Names() {
		object, ok := pass.Pkg.Scope().Lookup(name).(*types.TypeName)
		if !ok || declared[object] == nil {
			continue
		}
		every := jobtype.Addressed(declared[object])
		// A middleware of the job's own may give the context a user.
		if jobtype.Method(every, "Middleware") != nil {
			continue
		}
		for _, method := range []string{jobtype.Handle, jobtype.Failed} {
			fn := jobtype.Method(every, method)
			if fn == nil {
				continue
			}
			decl := optional.Declared(pass, fn.Origin())
			if decl == nil || seen[decl] || dispatch.InTest(pass, decl.Pos()) || jobtype.Called(pass, fn.Origin()) {
				continue
			}
			seen[decl] = true
			check(pass, decl, object.Name())
		}
	}
}

// check reports each read in method, a Handle or Failed of the job called name, that
// is given the method's own context, as it came. It reports none when the method may
// ask whether a read is empty, since it then knows what to do without a user.
func check(pass *analysis.Pass, method *ast.FuncDecl, name string) {
	params := method.Type.Params.List
	// Both take the context first (queue/job.go:353).
	if len(params) == 0 || len(params[0].Names) == 0 {
		return
	}
	ctx, ok := pass.TypesInfo.Defs[params[0].Names[0]].(*types.Var)
	if !ok || !typename.Is(ctx.Type(), "context.Context") || variable.Changed(pass.TypesInfo, method.Body, ctx) {
		return
	}
	if asks(pass.TypesInfo, method.Body) {
		return
	}
	refusals := refusing(pass.TypesInfo, method)
	// uses has what ai does with each argument of a call of it.
	uses := map[ast.Expr]string{}
	ast.Inspect(method.Body, func(n ast.Node) bool {
		call, ok := n.(*ast.CallExpr)
		if !ok {
			return true
		}
		fn := typeutil.StaticCallee(pass.TypesInfo, call)
		if fn == nil {
			return true
		}
		if use := owned[fn.Name()]; use != "" && fn.Pkg() != nil && fn.Pkg().Path() == "go.laravel.com/ai" {
			for _, arg := range call.Args {
				uses[ast.Unparen(arg)] = use
			}
		}
		words, reading := reads[fn.FullName()]
		if !reading || fn.FullName() == can && !refusals[call] {
			return true
		}
		id, isName := ast.Unparen(call.Args[0]).(*ast.Ident)
		if isName && pass.TypesInfo.Uses[id] == ctx {
			args := []any{name}
			if fn.FullName() == owner {
				args = append(args, cmp.Or(uses[call], anyUse))
			}
			pass.ReportRangef(call, words, args...)
		}

		return true
	})
}

// asks reports whether body may ask whether what a read gives is empty: it compares a
// text or an ai.Owner with a value that may be empty, takes the length of a text,
// switches on one, or gives one to cmp.Or. It doesn't ask whether the text is the
// read's, since a read may get there in more ways than the analyzer can follow.
func asks(info *types.Info, body *ast.BlockStmt) bool {
	found := false
	ast.Inspect(body, func(n ast.Node) bool {
		switch n := n.(type) {
		case *ast.BinaryExpr:
			compares := n.Op == token.EQL || n.Op == token.NEQ
			found = found || compares && given(info, n.X) && !filled(info, n.X) && !filled(info, n.Y)
		case *ast.SwitchStmt:
			found = found || n.Tag != nil && given(info, n.Tag)
		case *ast.CallExpr:
			switch fn := typeutil.Callee(info, n).(type) {
			case *types.Builtin:
				found = found || fn.Name() == "len" && given(info, n.Args[0])
			case *types.Func:
				found = found || fn.FullName() == "cmp.Or" && slices.ContainsFunc(n.Args, func(e ast.Expr) bool { return given(info, e) })
			}
		}

		return !found
	})

	return found
}

// given reports whether e has a type that a read may give: a text, or an ai.Owner.
func given(info *types.Info, e ast.Expr) bool {
	t := info.TypeOf(e)
	basic, ok := t.Underlying().(*types.Basic)

	return ok && basic.Info()&types.IsString != 0 || typename.Is(t, "go.laravel.com/ai.Owner")
}

// filled reports whether e is a constant text that isn't empty.
func filled(info *types.Info, e ast.Expr) bool {
	value := info.Types[e].Value

	return value != nil && value.ExactString() != `""`
}

// refusing gives the calls in method whose answer false is a mistake when they are of
// auth.TokenCan: each decides an if alone, so that the code leaves out what the scope allows,
// or refuses to go on. Any other call may have another answer beside it, for a job without
// a user, and isn't here. Nor is one when method reads the token, or a bool that the job has
// or that its method gives, which may be the answer of the one who dispatched it.
func refusing(info *types.Info, method *ast.FuncDecl) map[*ast.CallExpr]bool {
	if answered(info, method) {
		return nil
	}
	// alone has the calls and the names of variables that decide an if alone.
	alone := map[ast.Expr]bool{}
	later := map[*ast.IfStmt]bool{}
	ast.Inspect(method.Body, func(n ast.Node) bool {
		if n, ok := n.(*ast.IfStmt); ok {
			if other, ok := n.Else.(*ast.IfStmt); ok {
				later[other] = true
			}
			ends, asks := shape(n.Body)
			decide(n.Cond, true, n.Else == nil && !later[n] && !ends, ends && !asks, alone)
		}

		return true
	})
	calls := map[*ast.CallExpr]bool{}
	for e := range alone {
		if call, ok := e.(*ast.CallExpr); ok {
			calls[call] = true
		}
	}
	// hold adds the call e of auth.TokenCan that gives name its value, when each use of name
	// decides an if.
	hold := func(name *ast.Ident, e ast.Expr) {
		call, isCall := ast.Unparen(e).(*ast.CallExpr)
		v := info.Defs[name]
		if !isCall || v == nil {
			return
		}
		if fn := typeutil.StaticCallee(info, call); fn == nil || fn.FullName() != can {
			return
		}
		used, other := false, false
		for id, object := range info.Uses {
			if object == v {
				used = true
				other = other || !alone[id]
			}
		}
		if used && !other {
			calls[call] = true
		}
	}
	ast.Inspect(method.Body, func(n ast.Node) bool {
		switch n := n.(type) {
		case *ast.AssignStmt:
			if name, ok := n.Lhs[0].(*ast.Ident); ok && len(n.Lhs) == 1 {
				hold(name, n.Rhs[0])
			}
		case *ast.ValueSpec:
			if len(n.Names) == 1 && len(n.Values) == 1 {
				hold(n.Names[0], n.Values[0])
			}
		}

		return true
	})

	return calls
}

// shape reports whether body ends by leaving the code around it, and whether it asks
// anything itself.
func shape(body *ast.BlockStmt) (ends, asks bool) {
	if len(body.List) > 0 {
		switch body.List[len(body.List)-1].(type) {
		case *ast.ReturnStmt, *ast.BranchStmt:
			ends = true
		}
	}
	ast.Inspect(body, func(n ast.Node) bool {
		switch n.(type) {
		case *ast.IfStmt, *ast.SwitchStmt:
			asks = true
		}

		return !asks
	})

	return ends, asks
}

// decide adds to alone each call and name in the condition e whose answer false decides it.
// The asked is whether the condition asks for e, and not for the opposite. The holds and
// fails are whether one that is asked for, or for its opposite, counts: beside an
// "or", another answer can stand in for one that is asked for, and beside an "and" for
// one whose opposite is.
func decide(e ast.Expr, asked, holds, fails bool, alone map[ast.Expr]bool) {
	e = ast.Unparen(e)
	switch n := e.(type) {
	case *ast.UnaryExpr:
		if n.Op == token.NOT {
			decide(n.X, !asked, holds, fails, alone)
		}
	case *ast.BinaryExpr:
		if n.Op != token.LOR && n.Op != token.LAND {
			return
		}
		either := (n.Op == token.LOR) == asked
		for _, side := range []ast.Expr{n.X, n.Y} {
			decide(side, asked, holds && !either, fails && either, alone)
		}
	case *ast.CallExpr, *ast.Ident:
		if asked && holds || !asked && fails {
			alone[e] = true
		}
	}
}

// answered reports whether method calls auth.CurrentToken, reads a bool of its job, or
// calls a method of it that gives one.
func answered(info *types.Info, method *ast.FuncDecl) bool {
	var job types.Object
	if names := method.Recv.List[0].Names; len(names) > 0 {
		job = info.Defs[names[0]]
	}
	found := false
	ast.Inspect(method.Body, func(n ast.Node) bool {
		switch n := n.(type) {
		case *ast.SelectorExpr:
			t := info.TypeOf(n)
			if sig, ok := t.(*types.Signature); ok && sig.Results().Len() == 1 {
				t = sig.Results().At(0).Type()
			}
			base, ok := ast.Unparen(n.X).(*ast.Ident)
			basic, isBasic := t.Underlying().(*types.Basic)
			found = found || ok && job != nil && info.Uses[base] == job && isBasic && basic.Info()&types.IsBoolean != 0
		case *ast.CallExpr:
			fn := typeutil.StaticCallee(info, n)
			found = found || fn != nil && fn.FullName() == "go.laravel.com/auth.CurrentToken"
		}

		return !found
	})

	return found
}
