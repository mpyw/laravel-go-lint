// Package markup reports the text of others that becomes a part of Slack markup.
//
// slack.Markdown is sent as it is, while slack.Markdownf escapes each argument that isn't
// Markdown already (slack/text.go:9-54). Line numbers are those of go.laravel.com v0.5.0.
//
// A conversion of a text alone may be markup on purpose, such as a template that someone
// writes, so only a text that is joined to others counts: one of a request, or a field of
// a model that holds what a person is called or typed.
package markup

import (
	"go/ast"
	"go/constant"
	"go/token"
	"go/types"
	"regexp"
	"slices"

	"golang.org/x/tools/go/analysis"
	"golang.org/x/tools/go/analysis/passes/inspect"
	"golang.org/x/tools/go/ast/inspector"
	"golang.org/x/tools/go/types/typeutil"

	"github.com/mpyw/laravel-go-lint/internal/auth/credential"
	"github.com/mpyw/laravel-go-lint/internal/model/schema"
	"github.com/mpyw/laravel-go-lint/internal/queue/dispatch"
	"github.com/mpyw/laravel-go-lint/internal/web/input"
)

const (
	fromRequest = "%s comes from the request, and Slack reads it as markup, such as <!channel> or a link, since slack.Markdown sends its text as it is: build the text with slack.Markdownf, which escapes each argument"
	ofModel     = "Slack reads %s as markup, such as <!channel> or a link, since slack.Markdown sends its text as it is: build the text with slack.Markdownf, which escapes each argument"
)

var (
	// typed matches the names of the fields that hold what a person is called or typed.
	typed = regexp.MustCompile(`(Name|Title|Email|Subject|Comment|Note|Reason|Description|Address|Phone|Nickname|Company|Bio)$`)
	// meant matches the names of the fields and inputs that hold markup on purpose.
	meant = regexp.MustCompile(`(?i)markdown|markup|mrkdwn|slack|mention|emoji|format|template|body|content|message|text|snippet|code`)
)

// Run reports each such text. It reads no test.
func Run(pass *analysis.Pass, facts *credential.Facts) {
	in := pass.ResultOf[inspect.Analyzer].(*inspector.Inspector)
	reader := schema.NewReader(func(*types.Func) (string, bool) { return "", false })
	functions := map[ast.Node]*input.Function{}
	in.WithStack([]ast.Node{(*ast.CallExpr)(nil)}, func(n ast.Node, push bool, stack []ast.Node) bool {
		if !push || dispatch.InTest(pass, n.Pos()) {
			return push
		}
		call := n.(*ast.CallExpr)
		if !converts(pass.TypesInfo, call) || !joins(pass.TypesInfo, call.Args[0]) {
			return true
		}
		root := stack[1]
		if decl, ok := root.(*ast.FuncDecl); ok && meant.MatchString(decl.Name.Name) {
			return true
		}
		f := functions[root]
		if f == nil {
			f = input.Of(pass, facts, root, func(c *ast.CallExpr, _ int) bool { return converts(pass.TypesInfo, c) })
			functions[root] = f
		}
		for _, piece := range f.Pieces(call.Args[0]) {
			if piece.Known {
				continue
			}
			var words string
			if piece.Input != nil {
				if !meant.MatchString(piece.Input.Name) && f.Unchecked(piece.Input, call) {
					words = fromRequest
				}
			} else if ofPerson(pass, reader, root, piece.Expr) {
				words = ofModel
			}
			if words != "" {
				pass.ReportRangef(piece.Expr, words, types.ExprString(piece.Expr))
			}
		}

		return true
	})
}

// converts reports whether call is a conversion to slack.Markdown.
func converts(info *types.Info, call *ast.CallExpr) bool {
	t := info.Types[call.Fun]

	return t.IsType() && types.TypeString(types.Unalias(t.Type), nil) == "go.laravel.com/slack.Markdown"
}

// joins reports whether e is written as one text joined to others.
func joins(info *types.Info, e ast.Expr) bool {
	switch e := ast.Unparen(e).(type) {
	case *ast.BinaryExpr:
		return e.Op == token.ADD && info.Types[e].Value == nil
	case *ast.CallExpr:
		fn := typeutil.StaticCallee(info, e)

		return fn != nil && fn.FullName() == "fmt.Sprintf"
	}

	return false
}

// ofPerson reports whether e is a field of a model that holds what a person is called or
// typed, and that nothing in the function around it sets.
func ofPerson(pass *analysis.Pass, reader *schema.Reader, root ast.Node, e ast.Expr) bool {
	info := pass.TypesInfo
	sel, ok := ast.Unparen(e).(*ast.SelectorExpr)
	if !ok {
		return false
	}
	selection := info.Selections[sel]
	if selection == nil || selection.Kind() != types.FieldVal || !typed.MatchString(sel.Sel.Name) || meant.MatchString(sel.Sel.Name) || !free(selection.Type()) {
		return false
	}
	t := selection.Recv()
	if pointer, ok := t.Underlying().(*types.Pointer); ok {
		t = pointer.Elem()
	}
	if model := reader.Read(t); model == nil || !model.Usable() {
		return false
	}
	set := false
	ast.Inspect(root, func(n ast.Node) bool {
		if assign, ok := n.(*ast.AssignStmt); ok {
			set = set || slices.ContainsFunc(assign.Lhs, func(lhs ast.Expr) bool {
				other, ok := ast.Unparen(lhs).(*ast.SelectorExpr)

				return ok && info.Uses[other.Sel] == selection.Obj()
			})
		}

		return !set
	})

	return !set
}

// free reports whether a value of t may be any text: a string, or a type of one without
// constants or a method that writes it in another way.
func free(t types.Type) bool {
	t = types.Unalias(t)
	basic, ok := t.Underlying().(*types.Basic)
	if !ok || basic.Info()&types.IsString == 0 {
		return false
	}
	named, ok := t.(*types.Named)
	if !ok {
		return true
	}
	pkg := named.Obj().Pkg()
	if method, _, _ := types.LookupFieldOrMethod(named, true, pkg, "String"); method != nil || pkg == nil {
		return false
	}
	if pkg.Path() == "go.laravel.com/slack" {
		return false
	}

	return !slices.ContainsFunc(pkg.Scope().Names(), func(name string) bool {
		c, ok := pkg.Scope().Lookup(name).(*types.Const)

		return ok && c.Val().Kind() == constant.String && types.Identical(c.Type(), named)
	})
}
