// Package parameter finds the callbacks of broadcast channels that read a parameter that
// their pattern doesn't have, as one of orders.{id} that reads "order". What they read
// is always empty, so most refuse every subscriber.
//
// A route may give the request parameters of its own: an application may serve
// (*routing.Channels).Authorize at /{team}/broadcasting/auth. So only the channels of a
// function that is seen to be given to laravel.Routes, or to Registrar.Channels, count.
// The framework serves those at /broadcasting/auth (router.go:52-61). That function is
// most often in another package than the literal, so a fact holds the reports on it.
// Line numbers are those of go.laravel.com v0.5.0.
package parameter

import (
	"cmp"
	"fmt"
	"go/ast"
	"go/types"
	"path/filepath"
	"reflect"
	"slices"
	"strconv"
	"strings"

	"golang.org/x/tools/go/analysis"
	"golang.org/x/tools/go/analysis/passes/inspect"
	"golang.org/x/tools/go/ast/inspector"
	"golang.org/x/tools/go/types/typeutil"

	"github.com/mpyw/laravel-go-lint/internal/event/pattern"
	"github.com/mpyw/laravel-go-lint/internal/route/pathvalue"
	"github.com/mpyw/laravel-go-lint/internal/route/uri"
	"github.com/mpyw/laravel-go-lint/internal/typename"
	"github.com/mpyw/laravel-go-lint/internal/validation/entry"
	"github.com/mpyw/laravel-go-lint/internal/variable"
)

const laravel = "go.laravel.com"

// A Fact holds the reports on the channels that a function registers, if an application
// serves them.
type Fact struct{ Reports []string }

// AFact marks Fact as an analysis fact.
func (*Fact) AFact() {}

// Reports are the reports on a package.
type Reports []analysis.Diagnostic

// Analyzer records the Fact of each function that registers channels, and gives the
// Reports of the package.
var Analyzer = &analysis.Analyzer{
	Name:       "laravelchannels",
	Doc:        "find the callbacks of broadcast channels that read a parameter that their pattern doesn't have",
	Requires:   []*analysis.Analyzer{inspect.Analyzer, pathvalue.Analyzer},
	Run:        func(pass *analysis.Pass) (any, error) { return check(pass), nil },
	FactTypes:  []analysis.Fact{new(Fact)},
	ResultType: reflect.TypeFor[Reports](),
}

// Run reports each parameter that a callback reads and its pattern doesn't have, or, for
// a function of another package, where the application is given that function.
func Run(pass *analysis.Pass) {
	for _, d := range pass.ResultOf[Analyzer].(Reports) {
		pass.Report(d)
	}
}

func check(pass *analysis.Pass) (reports Reports) {
	// Where a package sets a parameter, a callback may read one that no pattern has.
	if pass.ResultOf[pathvalue.Analyzer].(bool) || !pathvalue.Imports(pathvalue.Imported(pass), laravel, laravel+"/routing") {
		return nil
	}
	c := &checker{info: pass.TypesInfo, uses: map[*types.Func]int{}, declared: map[*types.Func]*ast.FuncDecl{}}
	for id, obj := range c.info.Uses {
		if fn, ok := obj.(*types.Func); ok && !pathvalue.InTest(pass, id) {
			c.uses[fn]++
		}
	}
	served := map[*types.Func][]ast.Expr{}
	in := pass.ResultOf[inspect.Analyzer].(*inspector.Inspector)
	in.Preorder([]ast.Node{(*ast.FuncDecl)(nil), (*ast.CompositeLit)(nil), (*ast.CallExpr)(nil)}, func(n ast.Node) {
		// A test may serve the channels in a way of its own, and call a callback.
		if pathvalue.InTest(pass, n) {
			return
		}
		if decl, ok := n.(*ast.FuncDecl); ok {
			c.declared[c.info.Defs[decl.Name].(*types.Func)] = decl

			return
		}
		if given := c.given(n); given != nil {
			if fn := c.function(given); fn != nil {
				served[fn] = append(served[fn], given)
			}
			if literal, ok := ast.Unparen(given).(*ast.FuncLit); ok {
				c.literals = append(c.literals, literal)
			}
		}
	})
	for _, literal := range c.literals {
		reports = append(reports, here(c.channels(literal.Type, literal.Body))...)
	}
	for fn, places := range served {
		// A function that the package calls itself, too, may register the channels of
		// a route of its own.
		if c.declared[fn] != nil || len(places) != c.uses[fn] {
			continue
		}
		var fact Fact
		if pass.ImportObjectFact(fn, &fact) {
			for _, words := range fact.Reports {
				reports = append(reports, analysis.Diagnostic{Pos: places[0].Pos(), End: places[0].End(), Message: words})
			}
		}
	}
	for fn, decl := range c.declared {
		if decl.Body == nil || len(served[fn]) != c.uses[fn] {
			continue
		}
		own := c.channels(decl.Type, decl.Body)
		if len(served[fn]) > 0 {
			reports = append(reports, here(own)...)
		} else if len(own) > 0 {
			fact := &Fact{}
			said := map[[2]string]bool{}
			for _, l := range own {
				// The reports have one place, so one for each parameter is enough.
				if said[[2]string{l.pattern, l.name}] {
					continue
				}
				said[[2]string{l.pattern, l.name}] = true
				at := pass.Fset.Position(l.call.Pos())
				fact.Reports = append(fact.Reports, l.words(fmt.Sprintf(" at %s/%s:%d", pass.Pkg.Path(), filepath.Base(at.Filename), at.Line)))
			}
			pass.ExportObjectFact(fn, fact)
		}
	}
	slices.SortFunc(reports, func(a, b analysis.Diagnostic) int {
		return cmp.Or(cmp.Compare(a.Pos, b.Pos), cmp.Compare(a.Message, b.Message))
	})

	return reports
}

type checker struct {
	info *types.Info
	// uses counts the uses of each function in the package.
	uses     map[*types.Func]int
	declared map[*types.Func]*ast.FuncDecl
	literals []*ast.FuncLit
}

// given returns what n gives an application to register its channels: the field Channels
// of a laravel.Routes, or the argument of (*laravel.Registrar).Channels.
func (c *checker) given(n ast.Node) ast.Expr {
	switch n := n.(type) {
	case *ast.CompositeLit:
		if !typename.Is(c.info.TypeOf(n), laravel+".Routes") {
			return nil
		}
		for _, e := range n.Elts {
			if pair, ok := e.(*ast.KeyValueExpr); ok && pair.Key.(*ast.Ident).Name == "Channels" {
				return pair.Value
			}
		}
	case *ast.CallExpr:
		if fn := typeutil.StaticCallee(c.info, n); fn != nil && fn.FullName() == "(*"+laravel+".Registrar).Channels" {
			// One call may give all the arguments of a method expression.
			if args := entry.Args(c.info, n); len(args) > 0 {
				return args[0]
			}
		}
	}

	return nil
}

// function returns the function, and not a method, that e names, or nil.
func (c *checker) function(e ast.Expr) *types.Func {
	var id *ast.Ident
	switch e := ast.Unparen(e).(type) {
	case *ast.Ident:
		id = e
	case *ast.SelectorExpr:
		id = e.Sel
	}
	fn, ok := c.info.Uses[id].(*types.Func)
	if !ok || fn.Signature().Recv() != nil {
		return nil
	}

	return fn
}

// parameter returns the first parameter of a function, or nil when it has no name, or may
// be changed.
func (c *checker) parameter(fn *ast.FuncType, body *ast.BlockStmt) *types.Var {
	if len(fn.Params.List) == 0 || len(fn.Params.List[0].Names) == 0 {
		return nil
	}
	v := c.info.Defs[fn.Params.List[0].Names[0]].(*types.Var)
	if variable.Changed(c.info, body, v) {
		return nil
	}

	return v
}

// is reports whether e is the variable v.
func (c *checker) is(e ast.Expr, v *types.Var) bool {
	id, ok := ast.Unparen(e).(*ast.Ident)

	return ok && c.info.Uses[id] == v
}

// channels gives what the callbacks lack of the channels that a function registers on
// the *routing.Channels that it is given.
//
// A callback that is a function of the package may serve many patterns, and handle the
// parameter that some lack. So it counts only when each of its uses is a registration
// here, and none of the patterns has the parameter.
func (c *checker) channels(fn *ast.FuncType, body *ast.BlockStmt) (lacks []lack) {
	channel := c.parameter(fn, body)
	if channel == nil {
		return nil
	}
	shared := map[*types.Func][]string{}
	var order []*types.Func
	ast.Inspect(body, func(n ast.Node) bool {
		call, ok := n.(*ast.CallExpr)
		if !ok {
			return true
		}
		r, ok := pattern.Of(c.info, call)
		if !ok || !r.Constant || r.Problem() != "" || !c.is(pathvalue.Receiver(call), channel) {
			return true
		}
		if literal, ok := ast.Unparen(r.Callback).(*ast.FuncLit); ok {
			lacks = append(lacks, c.callback(literal.Type, literal.Body, r.Text)...)
		} else if fn := c.function(r.Callback); fn != nil {
			if shared[fn] == nil {
				order = append(order, fn)
			}
			shared[fn] = append(shared[fn], r.Text)
		}

		return true
	})
	for _, fn := range order {
		if decl := c.declared[fn]; decl != nil && decl.Body != nil && !fn.Exported() && len(shared[fn]) == c.uses[fn] {
			lacks = append(lacks, c.callback(decl.Type, decl.Body, shared[fn]...)...)
		}
	}

	return lacks
}

// callback gives each parameter that a callback reads from its request and that none of
// its patterns has.
func (c *checker) callback(fn *ast.FuncType, body *ast.BlockStmt, patterns ...string) (lacks []lack) {
	request := c.parameter(fn, body)
	if request == nil {
		return nil
	}
	reads := false
	ast.Inspect(body, func(n ast.Node) bool {
		call, ok := n.(*ast.CallExpr)
		if !ok {
			return true
		}
		switch read, ok := pathvalue.Of(c.info, call); {
		case !ok || !c.is(read.From, request):
		case slices.ContainsFunc(patterns, func(p string) bool { return slices.Contains(pattern.Parameters(p), read.Name) }):
			reads = true
		default:
			lacks = append(lacks, lack{call: call, pattern: patterns[0], name: read.Name, inferred: read.Inferred})
		}

		return true
	})
	for i := range lacks {
		lacks[i].reads = reads
	}

	return lacks
}

// A lack is a read of a parameter that the callback's pattern doesn't have. It is
// inferred when FromRoute gets the name from its model.
type lack struct {
	call          *ast.CallExpr
	pattern, name string
	inferred      bool
	// reads is whether the callback also reads a parameter that the pattern has. That one
	// has its use, so it isn't the one that was meant.
	reads bool
}

// here gives the reports on reads of the package itself.
func here(lacks []lack) (reports []analysis.Diagnostic) {
	for _, l := range lacks {
		reports = append(reports, analysis.Diagnostic{Pos: l.call.Pos(), End: l.call.End(), Message: l.words("")})
	}

	return reports
}

// words is the report on a read. The place says where it is, when the report isn't there.
func (l lack) words(place string) string {
	var braced, quoted []string
	for _, name := range pattern.Parameters(l.pattern) {
		braced, quoted = append(braced, "{"+name+"}"), append(quoted, strconv.Quote(name))
	}
	read := "read " + strings.Join(quoted, " or ")
	if l.inferred {
		read = "pass " + strings.Join(quoted, " or ") + " to FromRoute"
	}
	has := "only " + strings.Join(braced, " and ")
	var fixes []string
	if len(quoted) == 0 {
		has = "no parameters"
	} else if !l.reads {
		fixes = append(fixes, read)
	}
	switch {
	case !uri.Nameable(l.name):
		// A pattern can't have it.
	case len(quoted) == 1 && !l.reads:
		fixes = append(fixes, fmt.Sprintf("name the parameter {%s} in the pattern", l.name))
	default:
		fixes = append(fixes, fmt.Sprintf("add {%s} to the pattern", l.name))
	}
	fix := ""
	if len(fixes) > 0 {
		fix = ": " + strings.Join(fixes, ", or ")
	}

	return fmt.Sprintf("the callback of the channel %s always gets an empty %q%s, since the pattern has %s%s", l.pattern, l.name, place, has, fix)
}
