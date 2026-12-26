// Package mailed reports the transport options of an email that is queued and that JSON
// can't hold. The queue stores the email as JSON (QueueEmail, mail/queue.go:105), and each
// option in it (MarshalJSON, mail/email.go:142). An email that is sent at once is never
// encoded, and its option is right, so the report is at the call that queues it. The Build
// method that makes the email is mostly in another package, so a fact on it tells of the
// option. Line numbers are those of go.laravel.com v0.5.0.
package mailed

import (
	"cmp"
	"go/ast"
	"go/token"
	"go/types"
	"reflect"
	"strings"

	"golang.org/x/tools/go/analysis"
	"golang.org/x/tools/go/analysis/passes/inspect"
	"golang.org/x/tools/go/ast/inspector"

	"github.com/mpyw/laravel-go-lint/internal/json/stored"
	"github.com/mpyw/laravel-go-lint/internal/model/schema"
	"github.com/mpyw/laravel-go-lint/internal/queue/jobtype"
	"github.com/mpyw/laravel-go-lint/internal/route/pathvalue"
	"github.com/mpyw/laravel-go-lint/internal/typename"
)

const (
	framework = "go.laravel.com"
	mail      = framework + "/mail"
)

// queuers are the functions that queue the email of their second argument.
var queuers = map[string]bool{
	mail + ".Queue":                     true,
	"(*" + mail + ".Mailer).Queue":      true,
	"(*" + mail + ".Mailer).QueueEmail": true,
}

// A Fact is that of a Build method whose every email has an option that can't be encoded.
type Fact struct {
	// Says is the report of a call that queues the email.
	Says string
}

// AFact marks Fact as an analysis fact.
func (*Fact) AFact() {}

// Reports are the reports on a package.
type Reports []analysis.Diagnostic

// Analyzer records the Fact of each Build method, and gives the Reports of each package.
var Analyzer = &analysis.Analyzer{
	Name:       "laravelmailoptions",
	Doc:        "find the emails with a transport option that JSON can't hold, and those that are queued",
	Requires:   []*analysis.Analyzer{inspect.Analyzer},
	Run:        func(pass *analysis.Pass) (any, error) { return check(pass), nil },
	FactTypes:  []analysis.Fact{new(Fact)},
	ResultType: reflect.TypeFor[Reports](),
}

// Run reports each queued email with an option that can't be encoded.
func Run(pass *analysis.Pass) {
	for _, d := range pass.ResultOf[Analyzer].(Reports) {
		pass.Report(d)
	}
}

func check(pass *analysis.Pass) (reports Reports) {
	if strings.HasPrefix(pass.Pkg.Path()+"/", framework+"/") || !pathvalue.Reaches(pass.Pkg) {
		return nil
	}
	in := pass.ResultOf[inspect.Analyzer].(*inspector.Inspector)
	in.Preorder([]ast.Node{(*ast.FuncDecl)(nil)}, func(n ast.Node) {
		if fn, says := built(pass, n.(*ast.FuncDecl)); says != "" {
			pass.ExportObjectFact(fn, &Fact{says})
		}
	})
	stored.Calls(pass, queuers, func(_ *ast.CallExpr, _ string, args []ast.Expr) {
		if lit := message(pass, args[1]); lit != nil {
			reports = append(reports, option(pass, lit, "email")...)
			return
		}
		var fact Fact
		if build := jobtype.Method(pass.TypesInfo.TypeOf(args[1]), "Build"); build != nil && pass.ImportObjectFact(build.Origin(), &fact) {
			reports = append(reports, analysis.Diagnostic{Pos: args[1].Pos(), End: args[1].End(), Message: fact.Says})
		}
	})

	return reports
}

// built returns the Build method that decl declares, and the report of an email of it that
// is queued, or "" when the method may return one that can be encoded, as one with a named
// result may once a deferred call has changed it.
func built(pass *analysis.Pass, decl *ast.FuncDecl) (fn *types.Func, says string) {
	if decl.Name.Name != "Build" || decl.Recv == nil || decl.Body == nil {
		return nil, ""
	}
	fn = pass.TypesInfo.Defs[decl.Name].(*types.Func)
	// A type parameter of the receiver has no name in another package.
	name := cmp.Or(schema.TypeWords("%s", jobtype.Declarer(fn)), "email")
	if jobtype.Signature(fn.Signature().Recv().Type(), "Build") != "(context.Context) "+mail+".Message" {
		return nil, ""
	}
	certain := true
	ast.Inspect(decl.Body, func(n ast.Node) bool {
		switch n := n.(type) {
		case *ast.FuncLit:
			return false
		case *ast.DeferStmt:
			certain = certain && fn.Signature().Results().At(0).Name() == ""
		case *ast.ReturnStmt:
			var found []analysis.Diagnostic
			if len(n.Results) == 1 {
				if lit := message(pass, n.Results[0]); lit != nil {
					found = option(pass, lit, name)
				}
			}
			if len(found) == 0 {
				certain = false
			} else if says == "" {
				says = found[0].Message
			}
		}

		return certain
	})
	if !certain {
		return nil, ""
	}

	return fn, says
}

// message returns the literal of a mail.Message or a mail.Email that e is, or is the
// address of, or nil.
func message(pass *analysis.Pass, e ast.Expr) *ast.CompositeLit {
	e = ast.Unparen(e)
	if address, ok := e.(*ast.UnaryExpr); ok && address.Op == token.AND {
		e = ast.Unparen(address.X)
	}
	lit, ok := e.(*ast.CompositeLit)
	if !ok || !typename.Is(pass.TypesInfo.TypeOf(lit), mail+".Message") && !typename.Is(pass.TypesInfo.TypeOf(lit), mail+".Email") {
		return nil
	}

	return lit
}

// option returns the report of each option of lit that can't be encoded. The email is what
// the report says is queued.
func option(pass *analysis.Pass, lit *ast.CompositeLit, email string) (found []analysis.Diagnostic) {
	collect := *pass
	collect.Report = func(d analysis.Diagnostic) { found = append(found, d) }
	for _, element := range lit.Elts {
		field, ok := element.(*ast.KeyValueExpr)
		if !ok || field.Key.(*ast.Ident).Name != "Options" {
			continue
		}
		list, ok := ast.Unparen(field.Value).(*ast.CompositeLit)
		if !ok {
			continue
		}
		for _, element := range list.Elts {
			if entry, ok := element.(*ast.KeyValueExpr); ok {
				element = entry.Value
			}
			stored.Given(&collect, element, stored.Value{Act: "queued " + email + " with the option %s"})
		}
	}

	return found
}
