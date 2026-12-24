// Package list reports the values that a program lists in laravel.Options.Searchable
// and that go.laravel.com/search refuses, which stops the boot.
package list

import (
	"go/ast"
	"go/types"

	"golang.org/x/tools/go/analysis"
	"golang.org/x/tools/go/analysis/passes/inspect"
	"golang.org/x/tools/go/ast/inspector"
	"golang.org/x/tools/go/types/typeutil"

	"github.com/mpyw/laravel-go-lint/internal/hint"
	"github.com/mpyw/laravel-go-lint/internal/model/schema"
	"github.com/mpyw/laravel-go-lint/internal/model/tables"
	"github.com/mpyw/laravel-go-lint/internal/queue/jobtype"
	"github.com/mpyw/laravel-go-lint/internal/search/declared"
)

// Run reports each listed value that is no struct, and the problems of each model,
// once: at the first value of its type in the package. The report is at the value,
// not at the tag or the method: the framework checks only the models that are listed,
// and most programs declare them in another package than the list.
func Run(pass *analysis.Pass) {
	reader := schema.NewReader(pass.ResultOf[tables.Analyzer].(tables.Tables).Lookup)
	var seen typeutil.Map
	in := pass.ResultOf[inspect.Analyzer].(*inspector.Inspector)
	for cur := range in.Root().Preorder((*ast.CompositeLit)(nil)) {
		for _, value := range values(pass.TypesInfo, cur.Node().(*ast.CompositeLit)) {
			t := pass.TypesInfo.TypeOf(value)
			if types.IsInterface(t) || seen.At(t) != nil {
				continue
			}
			for _, problem := range problems(reader, t) {
				pass.ReportRangef(value, "%s", hint.Add(problem.Words, problem.Hint))
			}
			if _, ok := t.Underlying().(*types.Struct); ok {
				seen.Set(t, true)
			}
		}
	}
}

// problems returns the errors of the framework on a listed value of type t.
func problems(reader *schema.Reader, t types.Type) []declared.Problem {
	if _, ok := t.Underlying().(*types.Struct); !ok {
		words := schema.TypeWords("laravel.Options.Searchable lists %v, which isn't a model: list a zero value of each model type, such as models.Post{}", t)
		if words == "" {
			return nil
		}

		return []declared.Problem{{Words: words}}
	}
	if model := declared.Read(reader, t); model != nil {
		return model.Problems
	}

	return nil
}

// values returns the values that lit, when it is a laravel.Options, lists as
// searchable.
func values(info *types.Info, lit *ast.CompositeLit) []ast.Expr {
	if jobtype.Spell(info.TypeOf(lit)) != "go.laravel.com.Options" {
		return nil
	}
	var out []ast.Expr
	for _, element := range lit.Elts {
		field, ok := element.(*ast.KeyValueExpr)
		if !ok || field.Key.(*ast.Ident).Name != "Searchable" {
			continue
		}
		list, ok := ast.Unparen(field.Value).(*ast.CompositeLit)
		if !ok {
			continue
		}
		for _, value := range list.Elts {
			if indexed, ok := value.(*ast.KeyValueExpr); ok {
				value = indexed.Value
			}
			out = append(out, value)
		}
	}

	return out
}
