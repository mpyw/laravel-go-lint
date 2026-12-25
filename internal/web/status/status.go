// Package status reports a constant status of an error response that the
// framework answers as a 500. It keeps the status of an error only from 400 to
// 599 (web/error.go:306-319), so web.Abort(http.StatusFound), web.Errorf(200,
// ...), and a StatusCode method that returns 302 all answer with a 500. Line
// numbers are those of go.laravel.com v0.5.0.
package status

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

	"github.com/mpyw/laravel-go-lint/internal/queue/jobtype"
)

// words says what keeps a status. Its verbs are what answers, and the status.
const words = "%s answers with a 500, not a %d, since the framework keeps a status from 400 to 599 alone: %s such a status"

// makers are the functions that make an error of the status that their first
// argument gives.
var makers = map[string]string{
	"go.laravel.com/web.Abort":  "web.Abort",
	"go.laravel.com/web.Abortf": "web.Abortf",
	"go.laravel.com/web.Errorf": "the error of web.Errorf",
}

// Run reports each constant status that the framework doesn't keep: an
// argument of a call, and what a StatusCode method of an error returns. A test
// may give any status to see what is answered.
func Run(pass *analysis.Pass) {
	in := pass.ResultOf[inspect.Analyzer].(*inspector.Inspector)
	in.Preorder([]ast.Node{(*ast.CallExpr)(nil), (*ast.FuncDecl)(nil)}, func(n ast.Node) {
		if strings.HasSuffix(pass.Fset.Position(n.Pos()).Filename, "_test.go") {
			return
		}
		switch n := n.(type) {
		case *ast.CallExpr:
			call(pass, n)
		case *ast.FuncDecl:
			method(pass, n)
		}
	})
}

// call reports a call of one of makers with a status that isn't kept.
func call(pass *analysis.Pass, call *ast.CallExpr) {
	fn := typeutil.StaticCallee(pass.TypesInfo, call)
	if fn == nil || makers[fn.FullName()] == "" {
		return
	}
	if status, ok := dropped(pass.TypesInfo, call.Args[0]); ok {
		pass.ReportRangef(call.Args[0], words, makers[fn.FullName()], status, "give it")
	}
}

// dropped is the constant status e, when the framework doesn't keep it.
func dropped(info *types.Info, e ast.Expr) (int64, bool) {
	value := info.Types[e].Value
	if value == nil || value.Kind() != constant.Int {
		return 0, false
	}
	status, _ := constant.Int64Val(value)

	return status, status < 400 || status >= 600
}

// method reports a StatusCode method that does nothing but return a status that
// isn't kept, of an error that the framework renders by its status. An error
// with a Respond method renders itself (web/error.go:473-480). Zero is left
// alone, since a method may give it to say that there is no status. Another
// package than a web one may have a StatusCode of its own meaning.
func method(pass *analysis.Pass, decl *ast.FuncDecl) {
	if decl.Name.Name != "StatusCode" || decl.Recv == nil || decl.Body == nil ||
		!slices.ContainsFunc(pass.Pkg.Imports(), func(p *types.Package) bool { return p.Path() == "go.laravel.com/web" }) {
		return
	}
	if len(decl.Body.List) == 0 {
		return
	}
	result, ok := decl.Body.List[0].(*ast.ReturnStmt)
	if !ok || len(result.Results) != 1 {
		return
	}
	status, ok := dropped(pass.TypesInfo, result.Results[0])
	if !ok || status == 0 {
		return
	}
	fn := pass.TypesInfo.Defs[decl.Name].(*types.Func)
	recv := fn.Signature().Recv().Type()
	if pointer, ok := recv.(*types.Pointer); ok {
		recv = pointer.Elem()
	}
	pointer := types.NewPointer(recv)
	if jobtype.Signature(pointer, "StatusCode") != "() int" || jobtype.Signature(pointer, "Error") != "() string" ||
		jobtype.Signature(pointer, "Respond") == "(*go.laravel.com/web.Request) *go.laravel.com/web.Response" {
		return
	}
	pass.ReportRangef(result.Results[0], words, "this error", status, "return")
}
