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
	"go/constant"
	"go/types"
	"reflect"
	"slices"

	"go.laravel.com/str"
	"golang.org/x/tools/go/analysis"
	"golang.org/x/tools/go/analysis/passes/inspect"
	"golang.org/x/tools/go/ast/inspector"
	"golang.org/x/tools/go/types/typeutil"

	"github.com/mpyw/laravel-go-lint/internal/event/pattern"
	"github.com/mpyw/laravel-go-lint/internal/model/schema"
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
	Requires:   []*analysis.Analyzer{inspect.Analyzer},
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
	c := &checker{info: pass.TypesInfo, uses: map[*types.Func]int{}, declared: map[*types.Func]*ast.FuncDecl{}}
	if !c.reads(pass.Pkg) {
		return nil
	}
	served := map[*types.Func][]ast.Expr{}
	in := pass.ResultOf[inspect.Analyzer].(*inspector.Inspector)
	in.Preorder([]ast.Node{(*ast.FuncDecl)(nil), (*ast.CompositeLit)(nil), (*ast.CallExpr)(nil)}, func(n ast.Node) {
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
		reports = append(reports, c.channels(literal.Type, literal.Body)...)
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
			reports = append(reports, own...)
		} else if len(own) > 0 {
			fact := &Fact{}
			for _, d := range own {
				fact.Reports = append(fact.Reports, d.Message)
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

// reads counts the uses of the package's functions. It returns false for a package that
// has no channels, and for one that sets a parameter itself, so that a callback may read
// one that no pattern has.
func (c *checker) reads(pkg *types.Package) bool {
	if !slices.ContainsFunc(pkg.Imports(), func(p *types.Package) bool { return p.Path() == laravel || p.Path() == laravel+"/routing" }) {
		return false
	}
	for _, obj := range c.info.Uses {
		fn, ok := obj.(*types.Func)
		if !ok {
			continue
		}
		if fn.FullName() == "(*net/http.Request).SetPathValue" {
			return false
		}
		c.uses[fn]++
	}

	return true
}

// given returns what n gives an application to register its channels: the field Channels
// of a laravel.Routes, or the argument of (*laravel.Registrar).Channels.
func (c *checker) given(n ast.Node) ast.Expr {
	switch n := n.(type) {
	case *ast.CompositeLit:
		if types.TypeString(types.Unalias(c.info.TypeOf(n)), nil) != laravel+".Routes" {
			return nil
		}
		for _, e := range n.Elts {
			if pair, ok := e.(*ast.KeyValueExpr); ok && pair.Key.(*ast.Ident).Name == "Channels" {
				return pair.Value
			}
		}
	case *ast.CallExpr:
		if fn := typeutil.StaticCallee(c.info, n); fn != nil && fn.FullName() == "(*"+laravel+".Registrar).Channels" {
			return entry.Args(c.info, n)[0]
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

// channels gives the reports on the channels that a function registers on the
// *routing.Channels that it is given.
//
// A callback that is a function of the package may serve many patterns, and handle the
// parameter that some lack. So it counts only when each of its uses is a registration
// here, and none of the patterns has the parameter.
func (c *checker) channels(fn *ast.FuncType, body *ast.BlockStmt) (reports []analysis.Diagnostic) {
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
		if !ok || !r.Constant || r.Problem() != "" || !c.is(receiver(call), channel) {
			return true
		}
		if literal, ok := ast.Unparen(r.Callback).(*ast.FuncLit); ok {
			reports = append(reports, c.callback(literal.Type, literal.Body, r.Text)...)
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
			reports = append(reports, c.callback(decl.Type, decl.Body, shared[fn]...)...)
		}
	}

	return reports
}

// receiver returns what a method is called on, or its type for a method expression's
// call.
func receiver(call *ast.CallExpr) ast.Expr {
	fun := ast.Unparen(call.Fun)
	if index, ok := fun.(*ast.IndexExpr); ok {
		fun = ast.Unparen(index.X)
	}

	return fun.(*ast.SelectorExpr).X
}

// callback gives a report on each parameter that a callback reads from its request and
// that none of its patterns has.
func (c *checker) callback(fn *ast.FuncType, body *ast.BlockStmt, patterns ...string) (reports []analysis.Diagnostic) {
	request := c.parameter(fn, body)
	if request == nil {
		return nil
	}
	ast.Inspect(body, func(n ast.Node) bool {
		call, ok := n.(*ast.CallExpr)
		if !ok {
			return true
		}
		name := c.read(call, request)
		if name == "" || slices.ContainsFunc(patterns, func(p string) bool { return slices.Contains(pattern.Parameters(p), name) }) {
			return true
		}
		reports = append(reports, analysis.Diagnostic{
			Pos: call.Pos(), End: call.End(),
			Message: fmt.Sprintf("the callback of the channel %s reads the parameter %q, which the pattern doesn't have, so it is always empty", patterns[0], name),
		})

		return true
	})

	return reports
}

// readers are the functions that read a parameter of a request, with the place of its
// name among the arguments. The request is the receiver when that is 0, and the first
// argument otherwise. TestReadersAreTheFrameworks reads the framework's source for them.
var readers = map[string]int{
	"(*net/http.Request).PathValue":                  0,
	"(*go.laravel.com/web.Request).PathInt":          0,
	"go.laravel.com/model.FromRoute":                 1,
	"go.laravel.com/model.FromRouteBy":               1,
	"(*go.laravel.com/model.Builder[T]).FromRoute":   1,
	"(*go.laravel.com/model.Builder[T]).FromRouteBy": 1,
}

// read returns the name of the parameter that call reads from request, or "".
func (c *checker) read(call *ast.CallExpr, request *types.Var) string {
	fn := typeutil.StaticCallee(c.info, call)
	if fn == nil {
		return ""
	}
	at, ok := readers[fn.Origin().FullName()]
	if !ok {
		return ""
	}
	args := entry.Args(c.info, call)
	var from ast.Expr
	if at == 0 {
		from = receiver(call)
	} else {
		from = args[0]
	}
	switch {
	case !c.is(from, request):
		return ""
	case len(args) == at:
		// The first result of a FromRoute is the model.
		return parameterOf(c.info.TypeOf(call).(*types.Tuple).At(0).Type())
	case fn.Name() == "FromRoute" && len(args) > at+1:
		// It panics for two names.
		return ""
	}
	if value := c.info.Types[args[at]].Value; value != nil {
		return constant.StringVal(value)
	}

	return ""
}

// parameterOf returns the name of the parameter that FromRoute reads for a model that
// isn't told one (model/route.go:95), or "" when the framework may not get that far. What
// the model's TableName and RouteKeyName return makes no difference to the name.
func parameterOf(t types.Type) string {
	if schema.HasTypeParam(t) {
		return ""
	}
	m := schema.NewReader(func(*types.Func) (string, bool) { return "id", true }).Read(t)
	if !m.Usable() {
		return ""
	}

	return str.Snake(m.Name)
}
