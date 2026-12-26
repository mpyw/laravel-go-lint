// Package replaced reports the option of a search of go.laravel.com/search that replaces
// the filter that the engine builds of the search's Where methods. An option has the place
// of the framework's parameter of its name (search/meilisearch/meilisearch.go:136,
// search/typesense/typesense.go:193-195), so the conditions are never sent. Line numbers
// are those of go.laravel.com v0.5.0.
package replaced

import (
	"fmt"
	"go/ast"
	"go/constant"
	"regexp"
	"slices"
	"strings"

	"golang.org/x/tools/go/analysis"

	"github.com/mpyw/laravel-go-lint/internal/search/chain"
)

// filters are the parameters that hold the filter of an engine that keeps an index. An
// engine ignores an option of another's name, so each report names the engine.
var filters = map[string]string{"filter": "Meilisearch", "filter_by": "Typesense"}

// A condition of each option, and what joins two, that a Where method says too.
var conditions = map[string]struct{ and, one *regexp.Regexp }{
	"filter": {
		and: regexp.MustCompile(`(?i)\s+AND\s+`),
		one: regexp.MustCompile(`^\s*\w+\s*(=|!=|<=?|>=?)\s*("[^"\\]*"|'[^'\\]*'|-?[\w.]+)\s*$`),
	},
	"filter_by": {
		and: regexp.MustCompile(`&&`),
		one: regexp.MustCompile("^\\s*\\w+:(=|!=|<=?|>=?)\\s*(`[^`]*`|-?[\\w.]+)\\s*$"),
	},
}

// Run reports each filter option of a search that a Where method filters whenever the
// option is given.
func Run(pass *analysis.Pass, chains []chain.Chain) {
	for _, c := range chains {
		for i, option := range c.Steps {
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
				if !ok || engine == "" || slices.ContainsFunc(c.Steps[i+1:], func(later chain.Step) bool {
					return later.With(option) && maySet(pass, later, key)
				}) {
					continue
				}
				report(pass, c, option, pair, key, engine)
			}
		}
	}
}

// maySet reports whether step may set the option called key, in the place of one before it
// (search/query.go:197-206).
func maySet(pass *analysis.Pass, step chain.Step, key string) bool {
	if step.Name != "Options" {
		return false
	}
	literal, ok := ast.Unparen(step.Args[0]).(*ast.CompositeLit)

	return !ok || slices.ContainsFunc(literal.Elts, func(element ast.Expr) bool {
		set, ok := stringOf(pass, element.(*ast.KeyValueExpr).Key)

		return !ok || set == key
	})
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
	what, them, each := "the condition on "+columns[0], "it", "the condition"
	if len(columns) > 1 {
		what, them, each = "the conditions on "+strings.Join(columns, " and "), "them", "each condition"
	}
	pass.ReportRangef(pair.Key, "%s ignores %s, since the option %q replaces %s: %s", engine, what, key, them, fix(key, filter, each, constantFilter))
}

// fix is what to do about the option called key. A Where method escapes its value, so its
// condition stays one, and it joins the others. each names what the option lacks.
func fix(key, filter, each string, constantFilter bool) string {
	if !constantFilter || strings.TrimSpace(filter) == "" {
		// It is nil, or says nothing to keep.
		return "remove the option"
	}
	says := conditions[key]
	if slices.ContainsFunc(says.and.Split(filter, -1), func(one string) bool { return !says.one.MatchString(one) }) {
		return "put the option in parentheses, and add " + map[string]string{"filter": "AND", "filter_by": "&&"}[key] + " and " + each + ", its value escaped"
	}

	return fmt.Sprintf("write the conditions of %q as Where calls, and remove the option", key)
}

// stringOf is the string that e is, when it is a constant.
func stringOf(pass *analysis.Pass, e ast.Expr) (string, bool) {
	value := pass.TypesInfo.Types[e].Value
	if value == nil || value.Kind() != constant.String {
		return "", false
	}

	return constant.StringVal(value), true
}
