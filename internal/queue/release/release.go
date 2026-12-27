// Package release reports a job that asks to run again with queue.Release, and never
// does, since its options allow a single try. The framework says nothing where the job
// asks. Line numbers are those of go.laravel.com v0.6.0.
//
// Each run of a job is a try, and so is one that ends in a release. A worker fails a
// job before it runs once it has had more tries than Tries, which is 1 when it isn't
// set, unless the job has a RetryFor (exhausted, queue/worker.go:154, and tries,
// queue/job.go:161). It reads both from the job's JobOptions alone: no connection,
// flag, or setting changes them. The sync connection runs a job once, and drops a
// release (runOnce, queue/worker.go:595).
package release

import (
	"go/ast"
	"go/constant"
	"go/token"
	"go/types"
	"strings"

	"golang.org/x/tools/go/analysis"
	"golang.org/x/tools/go/types/typeutil"

	"github.com/mpyw/laravel-go-lint/internal/model/schema"
	"github.com/mpyw/laravel-go-lint/internal/queue/dispatch"
	"github.com/mpyw/laravel-go-lint/internal/queue/jobtype"
	"github.com/mpyw/laravel-go-lint/internal/queue/optional"
)

const (
	options    = "JobOptions"
	middleware = "Middleware"

	never = "%s never runs again after "

	// low and none are the cause and the fix, for a job that has a JobOptions method and
	// for one that has none. The report is at the release, so none names the type to change.
	// embedded is low for a job that only embeds the type that declares the method.
	low      = ", since its JobOptions method allows a single try: set RetryFor there, such as time.Hour"
	embedded = ", since its JobOptions method allows a single try: set RetryFor in that of %s, such as time.Hour"
	none     = ", since a job has a single try by default: declare JobOptions() queue.Options on %s, and return a RetryFor, such as time.Hour"
)

// Run reports the first release of each Handle method and of each middleware that a
// job with a single try runs, once for all the jobs that share it. The package must
// declare the method or the middleware. A test declares such a job to see what a
// release does, so a release in one has no report. It returns the JobOptions methods
// that a report says to change.
func Run(pass *analysis.Pass, jobs []dispatch.Value) (told map[*types.Func]bool) {
	seen, told := map[token.Pos]bool{}, map[*types.Func]bool{}
	for _, job := range jobs {
		if !jobtype.IsJob(job.Type) || !once(pass, job.Type) {
			continue
		}
		at, what := released(pass, job.Type)
		if at == nil || seen[at.Pos()] || dispatch.InTest(pass, at.Pos()) {
			continue
		}
		format, args := never+what+none, []any{job.Type, declared(job.Type)}
		method := jobtype.Method(job.Type, options)
		if method != nil {
			format, args = never+what+low, args[:1]
			if by := jobtype.Declarer(method); declared(by) != declared(pointee(job.Type)) {
				format, args = never+what+embedded, append(args, declared(by))
			}
		}
		if words := schema.TypeWords(format, args...); words != "" {
			seen[at.Pos()] = true
			if method != nil {
				told[method.Origin()] = true
			}
			pass.ReportRangef(at, "%s", words)
		}
	}

	return told
}

// pointee is what t points to, or t.
func pointee(t types.Type) types.Type {
	if pointer, ok := types.Unalias(t).(*types.Pointer); ok {
		return pointer.Elem()
	}

	return t
}

// declared is what a fix calls t, whose methods are those of its declaration: the text
// jobs.Sync[T] for a jobs.Sync[int], and t itself for any other type.
func declared(t types.Type) any {
	star, elem := "", types.Unalias(t)
	if pointer, ok := elem.(*types.Pointer); ok {
		star, elem = "*", types.Unalias(pointer.Elem())
	}
	named, ok := elem.(*types.Named)
	if !ok || named.TypeArgs().Len() == 0 {
		return t
	}
	var params []string
	for param := range named.TypeParams().TypeParams() {
		params = append(params, param.Obj().Name())
	}

	return star + named.Obj().Pkg().Name() + "." + named.Obj().Name() + "[" + strings.Join(params, ", ") + "]"
}

// once reports whether the options of a job of type t are known to allow one try: it
// has no JobOptions method, or one that does nothing but return a literal with no
// RetryFor and no Tries above 1. There is none when only a pointer to t has the
// method, since such a job never runs: package optional reports that.
func once(pass *analysis.Pass, t types.Type) bool {
	method := jobtype.Method(t, options)
	if method == nil {
		return jobtype.PointerSignature(t, options) == ""
	}
	if jobtype.Signature(t, options) != "() go.laravel.com/queue.Options" {
		return false
	}
	literal := optional.Returned(pass, method.Origin())
	if literal == nil {
		return false
	}
	for _, element := range literal.Elts {
		field, ok := element.(*ast.KeyValueExpr)
		if !ok || !Single(field.Key.(*ast.Ident).Name, pass.TypesInfo.Types[field.Value].Value) {
			return false
		}
	}

	return true
}

// Single reports whether a job is known to have a single try with value, or nil when
// it isn't a constant, in the field of queue.Options called field.
func Single(field string, value constant.Value) bool {
	switch field {
	case "Tries":
		return value != nil && constant.Compare(value, token.LEQ, constant.MakeInt64(1))
	case "RetryFor":
		// One below zero sets no limit at all.
		return value != nil && constant.Sign(value) == 0
	}

	return true
}

// released finds where a job of type t releases itself, and gives the words
// for that place. A middleware gets the error of what it wraps, and may run it again or
// return another. So only a release of the first middleware is certain to reach the
// worker, or one of Handle when the job has no middleware.
func released(pass *analysis.Pass, t types.Type) (at ast.Node, what string) {
	if method := jobtype.Method(t, middleware); method != nil {
		if jobtype.Signature(t, middleware) != "() []go.laravel.com/queue.Middleware" {
			return nil, ""
		}
		literal := optional.Returned(pass, method.Origin())
		if literal == nil || len(literal.Elts) == 0 || releaseOf(pass.TypesInfo, functionOf(pass, literal.Elts[0])) == nil {
			return nil, ""
		}

		return literal.Elts[0], "this middleware releases it"
	}
	handle := optional.Declared(pass, jobtype.Method(t, jobtype.Handle).Origin())
	if handle == nil || jobtype.PointerSignature(t, middleware) != "" {
		return nil, ""
	}
	if release := releaseOf(pass.TypesInfo, &ast.FuncLit{Type: handle.Type, Body: handle.Body}); release != nil {
		return release, "this release"
	}

	return nil, ""
}

// functionOf gives the function that e is, or nil when it isn't known: a literal, a
// function of the package, or what a call of one gives that does nothing but return a
// literal, as in WaitFor(j.UserID).
func functionOf(pass *analysis.Pass, e ast.Expr) *ast.FuncLit {
	e = ast.Unparen(e)
	call, called := e.(*ast.CallExpr)
	if called {
		e = ast.Unparen(call.Fun)
	}
	switch e := e.(type) {
	case *ast.FuncLit:
		return e
	case *ast.Ident:
		function, _ := pass.TypesInfo.Uses[e].(*types.Func)
		decl := optional.Declared(pass, function)
		if decl == nil {
			return nil
		}
		if !called {
			return &ast.FuncLit{Type: decl.Type, Body: decl.Body}
		}
		if result, ok := decl.Body.List[0].(*ast.ReturnStmt); ok && len(result.Results) == 1 {
			literal, _ := ast.Unparen(result.Results[0]).(*ast.FuncLit)

			return literal
		}
	}

	return nil
}

// releaseOf gives the first queue.Release that function returns itself, or nil. A
// deferred function may set another error when the result has a name.
func releaseOf(info *types.Info, function *ast.FuncLit) *ast.CallExpr {
	if function == nil {
		return nil
	}
	var release *ast.CallExpr
	deferred := false
	ast.Inspect(function.Body, func(n ast.Node) bool {
		switch n := n.(type) {
		case *ast.FuncLit:
			return false
		case *ast.DeferStmt:
			deferred = true
		case *ast.ReturnStmt:
			if release != nil || len(n.Results) != 1 {
				return true
			}
			if call, ok := ast.Unparen(n.Results[0]).(*ast.CallExpr); ok {
				if fn := typeutil.StaticCallee(info, call); fn != nil && fn.FullName() == "go.laravel.com/queue.Release" {
					release = call
				}
			}
		}

		return true
	})
	if deferred && function.Type.Results.List[0].Names != nil {
		return nil
	}

	return release
}
