// Package unread reports the options of a job that only matter to one that runs again,
// when the options allow a single try. The framework says nothing. Line numbers are
// those of go.laravel.com v0.7.0.
//
// A worker asks the job for its options once in each run (options, queue/worker.go:120).
// On the first error, it fails a job with a single try for good (outOfRetries, :259)
// before it reads the Backoff (:222), and whatever MaxErrors says (:263).
package unread

import (
	"go/ast"
	"go/constant"
	"go/token"
	"go/types"

	"golang.org/x/tools/go/analysis"

	"github.com/mpyw/laravel-go-lint/internal/queue/dispatch"
	"github.com/mpyw/laravel-go-lint/internal/queue/jobtype"
	"github.com/mpyw/laravel-go-lint/internal/queue/release"
	"github.com/mpyw/laravel-go-lint/internal/typename"
)

// Backoff is the report on a wait before a retry of what has a single try, with %s for what
// says so. Package placement reports those of an email with it.
const Backoff = "this Backoff is never used, since %s a single try: set Tries to 2 or more"

const (
	options   = "these options allow"
	maxErrors = "this MaxErrors does nothing, since these options allow a single try: set Tries to %s or more"
)

// Run reports these options in each literal that a JobOptions method returns. A package
// that calls the method itself may change what it returns. A method in told has a report
// with the same fix, of package release.
func Run(pass *analysis.Pass, told map[*types.Func]bool) {
	for _, file := range pass.Files {
		for _, decl := range file.Decls {
			method, ok := decl.(*ast.FuncDecl)
			if !ok || method.Recv == nil || method.Name.Name != "JobOptions" || method.Body == nil || dispatch.InTest(pass, method.Pos()) {
				continue
			}
			fn := pass.TypesInfo.Defs[method.Name].(*types.Func)
			results := fn.Signature().Results()
			if told[fn] || results.Len() != 1 || !typename.Is(results.At(0).Type(), "go.laravel.com/queue.Options") || jobtype.Called(pass, fn) {
				continue
			}
			ast.Inspect(method.Body, func(n ast.Node) bool {
				if result, ok := n.(*ast.ReturnStmt); ok && len(result.Results) == 1 {
					if literal, ok := ast.Unparen(result.Results[0]).(*ast.CompositeLit); ok {
						check(pass, literal)
					}
				}
				_, nested := n.(*ast.FuncLit)

				return !nested
			})
		}
	}
}

// check reports each field of literal, a queue.Options, that does nothing.
func check(pass *analysis.Pass, literal *ast.CompositeLit) {
	fields := map[string]*ast.KeyValueExpr{}
	for _, element := range literal.Elts {
		field, ok := element.(*ast.KeyValueExpr)
		if !ok || !release.Single(field.Key.(*ast.Ident).Name, pass.TypesInfo.Types[field.Value].Value) {
			return
		}
		fields[field.Key.(*ast.Ident).Name] = field
	}
	if field := fields["Backoff"]; field != nil && !IsEmpty(pass.TypesInfo, field.Value) {
		pass.ReportRangef(field, Backoff, options)
	}
	if field := fields["MaxErrors"]; field != nil {
		// One error is what a single try allows.
		value := pass.TypesInfo.Types[field.Value].Value
		if value != nil && constant.Compare(value, token.GTR, constant.MakeInt64(1)) {
			pass.ReportRangef(field, maxErrors, value.ExactString())
		}
	}
}

// IsEmpty reports whether e is a nil slice, or the literal of an empty one.
func IsEmpty(info *types.Info, e ast.Expr) bool {
	literal, ok := ast.Unparen(e).(*ast.CompositeLit)

	return ok && len(literal.Elts) == 0 || info.Types[e].IsNil()
}
