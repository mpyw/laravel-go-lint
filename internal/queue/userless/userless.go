// Package userless reports a job that reads the logged-in user from the context of
// its own Handle or Failed. A job has no user on any connection, sync too: the
// context of a run is without the guard (queues.go:94), so auth.ID is "" (auth/auth.go:99),
// and ai.OwnerFromContext gives an empty Owner, whose ownership nothing checks
// (ai/conversation.go:235). Nothing fails. Line numbers are those of go.laravel.com
// v0.5.0. auth.User and auth.Check panic there, with a message that says why.
package userless

import (
	"go/ast"
	"go/types"

	"golang.org/x/tools/go/analysis"
	"golang.org/x/tools/go/types/typeutil"

	"github.com/mpyw/laravel-go-lint/internal/queue/dispatch"
	"github.com/mpyw/laravel-go-lint/internal/queue/jobtype"
	"github.com/mpyw/laravel-go-lint/internal/queue/optional"
	"github.com/mpyw/laravel-go-lint/internal/variable"
)

// reads are the functions that read the user of a context and give an empty value
// without one, by their full names, with what each report says.
var reads = map[string]string{
	"go.laravel.com/auth.ID": "auth.ID is empty here, since a job runs without the user who dispatched it: " +
		"store the user's ID in a field of %s",
	"go.laravel.com/ai.OwnerFromContext": "ai.OwnerFromContext gives an Owner without a user here, since a job runs without the user who dispatched it, " +
		"and ai checks no owner for such an Owner: store the user's ID in a field of %s, and give that to ai.OwnerFor",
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
				jobtype.Spell(options.Signature().Results().At(0).Type()) == "go.laravel.com/queue.Options" {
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
// is given the method's own context, as it came.
func check(pass *analysis.Pass, method *ast.FuncDecl, name string) {
	params := method.Type.Params.List
	// Both take the context first (queue/job.go:319).
	if len(params) == 0 || len(params[0].Names) == 0 {
		return
	}
	ctx, ok := pass.TypesInfo.Defs[params[0].Names[0]].(*types.Var)
	if !ok || jobtype.Spell(ctx.Type()) != "context.Context" || variable.Changed(pass.TypesInfo, method.Body, ctx) {
		return
	}
	ast.Inspect(method.Body, func(n ast.Node) bool {
		call, ok := n.(*ast.CallExpr)
		if !ok || len(call.Args) != 1 {
			return true
		}
		fn := typeutil.StaticCallee(pass.TypesInfo, call)
		if fn == nil {
			return true
		}
		words, reading := reads[fn.FullName()]
		id, isName := ast.Unparen(call.Args[0]).(*ast.Ident)
		if reading && isName && pass.TypesInfo.Uses[id] == ctx {
			pass.ReportRangef(call, words, name)
		}

		return true
	})
}
