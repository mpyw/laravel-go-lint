// Package rank reports the searches of go.laravel.com/search whose options for the
// ranking, such as Semantic and MinSimilarity, contradict each other or the terms.
package rank

import (
	"fmt"
	"go/ast"
	"go/constant"
	"go/token"
	"go/types"
	"slices"
	"strings"

	"golang.org/x/tools/go/analysis"
	"golang.org/x/tools/go/types/typeutil"

	"github.com/mpyw/laravel-go-lint/internal/hint"
	"github.com/mpyw/laravel-go-lint/internal/model/schema"
	"github.com/mpyw/laravel-go-lint/internal/model/tables"
	"github.com/mpyw/laravel-go-lint/internal/queue/jobtype"
	"github.com/mpyw/laravel-go-lint/internal/search/chain"
	"github.com/mpyw/laravel-go-lint/internal/search/declared"
)

// modes are the methods that make a search rank by meaning, with the framework's names
// of the searches.
var modes = map[string]string{"Semantic": "semantic", "Hybrid": "hybrid"}

// orders are the methods that sort a search, with the column of a call without one.
var orders = map[string]string{"OrderBy": "", "OrderByDesc": "", "Latest": "created_at", "Oldest": "created_at"}

// Run reports each search that fails for its options, always or on one side of the
// condition of a When (checkMode, search/semantic.go:111). As searchquery's reports of
// columns, it doesn't ask whether the program lists the model.
func Run(pass *analysis.Pass, chains []chain.Chain) {
	schemas := schema.NewReader(pass.ResultOf[tables.Analyzer].(tables.Tables).Lookup)
	reported := map[token.Pos]bool{}
	for _, c := range chains {
		if model := declared.Read(schemas, c.Model); model == nil || !model.Runs() {
			continue
		}
		s := search{Chain: c, info: pass.TypesInfo}
		s.report = func(at ast.Expr, fix, format string, args ...any) {
			// Two methods may run the search of one variable.
			if words := schema.TypeWords(format, args...); words != "" && !reported[at.Pos()] {
				reported[at.Pos()] = true
				pass.ReportRangef(at, "%s", hint.Add(words, fix))
			}
		}
		for _, step := range c.Steps {
			if modes[step.Name] != "" {
				s.ranked = append(s.ranked, step)
			}
		}
		s.checkOptions()
		s.checkOrder()
		s.checkTerms()
	}
}

type search struct {
	chain.Chain
	info   *types.Info
	report func(at ast.Expr, fix, format string, args ...any)
	// ranked are the steps that set the search's mode.
	ranked []chain.Step
}

// mode is the framework's name of a search with the step with, when one of the steps
// that set the mode is certain to be there too, or "". The last one counts, so the name
// is known when all give the same, or when the last depends on nothing.
func (s *search) mode(with chain.Step) string {
	if !slices.ContainsFunc(s.ranked, func(r chain.Step) bool { return r.With(with) || with.With(r) }) {
		return ""
	}
	last := s.ranked[len(s.ranked)-1]
	if last.When != nil && slices.ContainsFunc(s.ranked, func(r chain.Step) bool { return r.Name != last.Name }) {
		return ""
	}

	return modes[last.Name]
}

// checkOptions reports a MinSimilarity or Weights without the mode that it is for.
func (s *search) checkOptions() {
	for _, step := range s.Steps {
		if step.Name != "MinSimilarity" && step.Name != "Weights" {
			continue
		}
		if step.Name == "Weights" && s.mode(step) == "semantic" {
			s.report(step.At, "", "Weights weighs a hybrid search's text and semantic rankings, but the search of `%s` is a semantic search; call Hybrid in place of Semantic, or remove Weights", s.Model)
			continue
		}
		fix := ""
		if len(s.ranked) > 0 {
			// The search is one of text when the one condition is false.
			when := s.ranked[0].When
			if step.When != nil || when == nil || slices.ContainsFunc(s.ranked, func(r chain.Step) bool { return r.When != when }) {
				continue
			}
			fix = fmt.Sprintf("call %s where %s is called, in the function given to When", step.Name, s.ranked[len(s.ranked)-1].Name)
		}
		if step.Name == "Weights" {
			s.report(step.At, fix, "Weights weighs a hybrid search's text and semantic rankings, but the search of `%s` is a text search; call Hybrid, or remove Weights", s.Model)
			continue
		}
		s.report(step.At, fix, "MinSimilarity sets the least similarity of a semantic or hybrid search, but the search of `%s` is a text search; call Semantic or Hybrid, or remove MinSimilarity", s.Model)
	}
}

// checkOrder reports the first order of a search that ranks by meaning. The framework
// names the first order's column.
func (s *search) checkOrder() {
	i := slices.IndexFunc(s.Steps, func(step chain.Step) bool { _, ok := orders[step.Name]; return ok })
	if i < 0 {
		return
	}
	step := s.Steps[i]
	column := constant.MakeString(orders[step.Name])
	if len(step.Args) > 0 {
		column = s.info.Types[step.Args[0]].Value
	}
	mode := s.mode(step)
	// Latest and Oldest panic on two columns.
	if mode == "" || column == nil || len(step.Args) > 1 {
		return
	}
	s.report(step.At, "", "a %s search of `%s` ranks its matches by similarity, so it can't also order them by `%s`; remove OrderBy, Latest, or Oldest, or search with text alone", mode, s.Model, constant.StringVal(column))
}

// checkTerms reports the terms of a search that ranks by meaning when they are blank, or
// are what a request may leave out.
func (s *search) checkTerms() {
	mode := s.mode(chain.Step{})
	if mode == "" {
		return
	}
	fix := ""
	if terms := s.info.Types[s.Terms].Value; terms != nil {
		if strings.TrimSpace(constant.StringVal(terms)) != "" {
			return
		}
	} else {
		// A condition may be that there are terms.
		if slices.ContainsFunc(s.ranked, func(r chain.Step) bool { return r.When != nil }) || !s.optional(s.Terms) {
			return
		}
		names := []string{}
		for _, step := range s.Steps {
			if (modes[step.Name] != "" || step.Name == "MinSimilarity" || step.Name == "Weights") && !slices.Contains(names, step.Name) {
				names = append(names, step.Name)
			}
		}
		last := len(names) - 1
		together := names[last]
		if last > 0 {
			together = strings.Join(names[:last], ", ") + " and " + together
		}
		fix = fmt.Sprintf("a request may leave out %s: call %s only when it isn't blank", types.ExprString(s.Terms), together)
	}
	s.report(s.Terms, fix, "a %s search of `%s` compares the meaning of its terms, so it needs terms; run a text search when the terms are empty", mode, s.Model)
}

// optional reports whether e is a text of the request's query string that nothing before
// the search looks at: the field of a struct that (*web.Request).Query gives and that has
// no rules, the Get of its URL's Query, or a variable of one.
func (s *search) optional(e ast.Expr) bool {
	switch e := ast.Unparen(e).(type) {
	case *ast.Ident:
		v, _ := s.info.Uses[e].(*types.Var)
		value := chain.Value(s.info, s.File, v)

		return value != nil && !s.seen(e, "") && s.optional(value)
	case *ast.CallExpr:
		// r.URL.Query().Get("q")
		if !s.calls(e, "(net/url.Values).Get") {
			return false
		}
		query, ok := ast.Unparen(e.Fun.(*ast.SelectorExpr).X).(*ast.CallExpr)
		if !ok || !s.calls(query, "(*net/url.URL).Query") {
			return false
		}
		url, ok := query.Fun.(*ast.SelectorExpr).X.(*ast.SelectorExpr)
		if !ok {
			return false
		}
		request, ok := url.X.(*ast.Ident)

		return ok && !s.seen(request, "")
	case *ast.SelectorExpr:
		x, ok := e.X.(*ast.Ident)
		if !ok {
			return false
		}
		v, _ := s.info.Uses[x].(*types.Var)
		value, at := chain.Source(s.info, s.File, v)
		query, ok := ast.Unparen(value).(*ast.CallExpr)

		return ok && at == 1 && s.calls(query, "(*go.laravel.com/web.Request).Query") &&
			jobtype.Method(types.NewPointer(v.Type()), "Rules") == nil && !s.seen(x, e.Sel.Name)
	}

	return false
}

// calls reports whether e calls the function or method called name, by a selector.
func (s *search) calls(e *ast.CallExpr, name string) bool {
	fun := e.Fun
	if index, ok := fun.(*ast.IndexExpr); ok {
		fun = index.X
	}
	sel, ok := fun.(*ast.SelectorExpr)
	fn, _ := typeutil.Callee(s.info, e).(*types.Func)

	return ok && fn != nil && fn.Origin().FullName() == name && s.info.Selections[sel].Kind() == types.MethodVal
}

// seen reports whether the code before the search uses the variable of id in another
// place than id. When field isn't "", a use of another field doesn't count.
func (s *search) seen(id *ast.Ident, field string) bool {
	found := false
	ast.Inspect(s.File, func(n ast.Node) bool {
		if sel, ok := n.(*ast.SelectorExpr); ok && field != "" && sel.Sel.Name != field {
			if _, ok := s.info.Uses[sel.Sel].(*types.Var); ok {
				_, ok := sel.X.(*ast.Ident)

				return !ok
			}
		}
		use, ok := n.(*ast.Ident)
		found = found || ok && use != id && use.Pos() < s.Terms.Pos() && s.info.Uses[use] == s.info.Uses[id]

		return !found
	})

	return found
}
