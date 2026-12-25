// Package replaced reports the option of a search of go.laravel.com/search that replaces
// the filter that the engine builds of the search's Where methods. An option has the place
// of the framework's parameter of its name (search/meilisearch/meilisearch.go:136,
// search/typesense/typesense.go:193-195), so the conditions are never sent. Line numbers
// are those of go.laravel.com v0.5.0.
package replaced

import (
	"go/ast"
	"go/constant"
	"slices"
	"strconv"
	"strings"

	"golang.org/x/tools/go/analysis"

	"github.com/mpyw/laravel-go-lint/internal/search/chain"
)

// filters are the parameters that hold the filter of an engine that keeps an index. An
// engine ignores an option of another's name, so each report names the engine.
var filters = map[string]string{"filter": "Meilisearch", "filter_by": "Typesense"}

// Run reports each filter option of a search that a Where method filters whenever the
// option is given.
func Run(pass *analysis.Pass, chains []chain.Chain) {
	for _, c := range chains {
		for _, option := range c.Steps {
			if option.Name != "Options" {
				continue
			}
			literal, ok := ast.Unparen(option.Args[0]).(*ast.CompositeLit)
			if !ok {
				continue
			}
			for _, element := range literal.Elts {
				pair := element.(*ast.KeyValueExpr)
				key, ok := stringOf(pass, pair.Key)
				engine := filters[key]
				if !ok || engine == "" {
					continue
				}
				report(pass, c, option, pair, key, engine)
			}
		}
	}
}

// report reports pair when it replaces a condition of the search. A filter that names the
// column of each condition keeps them. A filter that the code makes, and a column that it
// is given, may be anything.
func report(pass *analysis.Pass, c chain.Chain, option chain.Step, pair *ast.KeyValueExpr, key, engine string) {
	filter, constantFilter := stringOf(pass, pair.Value)
	if !constantFilter && !pass.TypesInfo.Types[pair.Value].IsNil() {
		return
	}
	var columns []string
	for _, where := range c.Steps {
		// Without the option, the condition is applied.
		if !strings.HasPrefix(where.Name, "Where") || !option.With(where) {
			continue
		}
		args := where.Args
		// One call of several results may give WhereEqIf all of its arguments.
		if where.Name == "WhereEqIf" && len(args) > 1 {
			if value := pass.TypesInfo.Types[args[0]].Value; value != nil && !constant.BoolVal(value) {
				continue
			}
			args = args[1:]
		}
		column, ok := stringOf(pass, args[0])
		if ok && !strings.Contains(filter, column) && !slices.Contains(columns, column) {
			columns = append(columns, column)
		}
	}
	if len(columns) == 0 {
		return
	}
	what, are, them := "the condition on "+columns[0], "is", "it"
	if len(columns) > 1 {
		what, are, them = "the conditions on "+strings.Join(columns, " and "), "are", "them"
	}
	pass.ReportRangef(pair.Key, "%s %s never sent to %s, since the option %s replaces the filter built of %s: write %s into %s", what, are, engine, strconv.Quote(key), them, them, strconv.Quote(key))
}

// stringOf is the string that e is, when it is a constant.
func stringOf(pass *analysis.Pass, e ast.Expr) (string, bool) {
	value := pass.TypesInfo.Types[e].Value
	if value == nil || value.Kind() != constant.String {
		return "", false
	}

	return constant.StringVal(value), true
}
