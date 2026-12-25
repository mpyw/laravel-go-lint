// Package shadow finds the broadcast channels whose callback never decides, since an
// earlier pattern of their kind matches each of their names, as orders.{order} before
// orders.latest. The framework stops at the first pattern that matches
// (routing/channels.go:280), so the callback of the earlier one decides who may join. Two
// channels of one kind and one pattern stop the boot (routing/channels.go:140).
//
// An earlier channel counts only when it is certain to be registered whenever the later
// one is. A Fact holds what a function registers, so that the two may be in different
// functions and packages. The channels of an application's packages come first, in the
// order of Options.Packages, and then its own (router.go:52-60, package.go:754).
// Line numbers are those of go.laravel.com v0.5.0.
package shadow

import (
	"fmt"
	"go/ast"
	"go/token"
	"go/types"
	"path/filepath"
	"reflect"
	"slices"
	"strings"

	"golang.org/x/tools/go/analysis"
	"golang.org/x/tools/go/analysis/passes/inspect"
	"golang.org/x/tools/go/ast/inspector"
	"golang.org/x/tools/go/types/typeutil"

	"github.com/mpyw/laravel-go-lint/internal/event/pattern"
	"github.com/mpyw/laravel-go-lint/internal/route/pathvalue"
	"github.com/mpyw/laravel-go-lint/internal/validation/entry"
	"github.com/mpyw/laravel-go-lint/internal/variable"
)

// A Channel is a channel that a function registers.
type Channel struct {
	Private bool
	Pattern string
	// Callback names the callback, or is "" for one without a name.
	Callback string
	// At is the file and the line of the registration.
	At string
	// Sure is whether each run of the function that ends registers the channel.
	Sure bool
	// Dead is whether an earlier channel of the function matches first, which has a
	// report of its own.
	Dead bool
	// here is whether the function that is being read registers the channel itself. A
	// report gives the place of any other.
	here bool
}

// A Fact holds the channels that a function registers on the *routing.Channels or the
// *laravel.Registrar that it is given first, in their order.
type Fact struct{ Channels []Channel }

// AFact marks Fact as an analysis fact.
func (*Fact) AFact() {}

// Reports are the reports on a package.
type Reports []analysis.Diagnostic

// Analyzer records the Fact of each function that registers channels, and gives the
// Reports of the package.
var Analyzer = &analysis.Analyzer{
	Name:       "laravelchannelorder",
	Doc:        "find the broadcast channels whose names an earlier one always matches first",
	Requires:   []*analysis.Analyzer{inspect.Analyzer},
	Run:        func(pass *analysis.Pass) (any, error) { return check(pass), nil },
	FactTypes:  []analysis.Fact{new(Fact)},
	ResultType: reflect.TypeFor[Reports](),
}

// Run reports each channel whose callback an earlier one keeps from deciding.
func Run(pass *analysis.Pass) {
	for _, d := range pass.ResultOf[Analyzer].(Reports) {
		pass.Report(d)
	}
}

const (
	channels  = "go.laravel.com/routing.Channels"
	registrar = "go.laravel.com.Registrar"
	options   = "go.laravel.com.Options"
)

type checker struct {
	pass     *analysis.Pass
	declared map[*types.Func]*ast.FuncDecl
	// known are the channels of each function that was read. One that is being read has
	// none yet, so a function that calls itself ends.
	known   map[ast.Node][]Channel
	reports Reports
}

func check(pass *analysis.Pass) Reports {
	// Reading each package that a program is built from would take long.
	if !slices.ContainsFunc(pass.Pkg.Imports(), func(p *types.Package) bool {
		return p.Path() == "go.laravel.com" || p.Path() == "go.laravel.com/routing"
	}) {
		return nil
	}
	c := &checker{pass: pass, declared: map[*types.Func]*ast.FuncDecl{}, known: map[ast.Node][]Channel{}}
	var functions []ast.Node
	var literals []*ast.CompositeLit
	in := pass.ResultOf[inspect.Analyzer].(*inspector.Inspector)
	in.Preorder([]ast.Node{(*ast.FuncDecl)(nil), (*ast.FuncLit)(nil), (*ast.CompositeLit)(nil)}, func(n ast.Node) {
		// A test may show which pattern counts.
		if strings.HasSuffix(pass.Fset.File(n.Pos()).Name(), "_test.go") {
			return
		}
		switch n := n.(type) {
		case *ast.CompositeLit:
			literals = append(literals, n)

			return
		case *ast.FuncDecl:
			c.declared[pass.TypesInfo.Defs[n.Name].(*types.Func)] = n
		}
		functions = append(functions, n)
	})
	for _, fn := range functions {
		c.function(fn)
	}
	for fn, decl := range c.declared {
		if own := c.known[decl]; len(own) > 0 {
			pass.ExportObjectFact(fn, &Fact{own})
		}
	}
	for _, literal := range literals {
		c.application(literal)
	}

	return c.reports
}

// is reports whether t is the type called name, or a pointer to it.
func is(t types.Type, name string) bool {
	t = types.Unalias(t)
	if p, ok := t.(*types.Pointer); ok {
		t = p.Elem()
	}
	named, ok := t.(*types.Named)

	// The name first, since each variable of a package is asked for its type.
	return ok && strings.HasSuffix(name, "."+named.Obj().Name()) && types.TypeString(named, nil) == name
}

// function reads a declared function or a literal once, and returns the channels that it
// registers on what it is given first. It also reads what the function registers on each
// of its other variables.
func (c *checker) function(fn ast.Node) []Channel {
	var signature *ast.FuncType
	var body *ast.BlockStmt
	switch fn := fn.(type) {
	case *ast.FuncDecl:
		signature, body = fn.Type, fn.Body
	case *ast.FuncLit:
		signature, body = fn.Type, fn.Body
	}
	known, ok := c.known[fn]
	if ok || body == nil {
		return known
	}
	c.known[fn] = nil
	given := token.NoPos
	if list := signature.Params.List; len(list) > 0 && len(list[0].Names) > 0 {
		given = list[0].Names[0].Pos()
	}
	for _, part := range []ast.Node{signature, body} {
		ast.Inspect(part, func(n ast.Node) bool {
			if id, ok := n.(*ast.Ident); ok {
				if v, ok := c.pass.TypesInfo.Defs[id].(*types.Var); ok {
					if found := c.table(body, v); v.Pos() == given {
						c.known[fn] = found
					}
				}
			}

			return true
		})
	}

	return c.known[fn]
}

// table reads what body registers on v, a variable of its function, and reports each
// channel whose callback never decides. It returns nil when it can't tell the order.
func (c *checker) table(body *ast.BlockStmt, v *types.Var) []Channel {
	if !is(v.Type(), channels) && !is(v.Type(), registrar) || variable.Changed(c.pass.TypesInfo, body, v) {
		return nil
	}
	jumps := false
	ast.Inspect(body, func(n ast.Node) bool {
		branch, ok := n.(*ast.BranchStmt)
		jumps = jumps || ok && branch.Tok == token.GOTO

		return true
	})
	if jumps {
		return nil
	}
	w := &walk{checker: c, on: v}
	w.block(body)

	return w.found
}

// A walk follows the statements of a function that registers channels on a variable.
type walk struct {
	*checker
	on    *types.Var
	found []Channel
	// earlier are the channels so far. No later statement runs without those that are Sure.
	earlier []Channel
	// left is whether the function may have returned.
	left bool
}

func (w *walk) block(block *ast.BlockStmt) {
	for _, stmt := range block.List {
		switch stmt := stmt.(type) {
		case *ast.BlockStmt:
			w.block(stmt)

			continue
		case *ast.ExprStmt:
			if call, ok := ast.Unparen(stmt.X).(*ast.CallExpr); ok && w.call(call, true) {
				continue
			}
		}
		// What is in any other statement may not run, or may run later.
		ast.Inspect(stmt, func(n ast.Node) bool {
			switch n := n.(type) {
			case *ast.CallExpr:
				w.call(n, false)
			case *ast.ReturnStmt:
				w.left = true
			}

			return true
		})
	}
}

// call adds the channels that a call registers, and reports whether there are any.
func (w *walk) call(call *ast.CallExpr, certain bool) bool {
	at, added := w.registered(call)
	w.compare(at, w.earlier, added, true)
	for _, ch := range added {
		ch.Sure = ch.Sure && certain
		w.earlier = append(w.earlier, ch)
		ch.Sure = ch.Sure && !w.left
		w.found = append(w.found, ch)
	}

	return len(added) > 0
}

// registered returns the channels that a call registers on the variable of the walk, and
// where a report on them goes.
func (w *walk) registered(call *ast.CallExpr) (at ast.Expr, added []Channel) {
	info := w.pass.TypesInfo
	fn := typeutil.StaticCallee(info, call)
	args := entry.Args(info, call)
	if fn == nil || len(args) == 0 {
		return nil, nil
	}
	if r, ok := pattern.Of(info, call); ok {
		if !w.is(pathvalue.Receiver(call)) || !r.Constant || r.Problem() != "" {
			return nil, nil
		}
		place := w.pass.Fset.Position(call.Pos())

		return r.Pattern, []Channel{{
			Private: r.Private, Pattern: r.Text, Callback: w.callback(r.Callback), Sure: true, here: true,
			At: fmt.Sprintf("%s/%s:%d", w.pass.Pkg.Path(), filepath.Base(place.Filename), place.Line),
		}}
	}
	if fn.FullName() == "(*"+registrar+").Channels" && w.is(pathvalue.Receiver(call)) {
		return call, elsewhere(w.given(args[0]))
	}
	if w.is(args[0]) {
		return call, elsewhere(w.of(fn))
	}

	return nil, nil
}

// is reports whether e is the variable of the walk.
func (w *walk) is(e ast.Expr) bool {
	id, ok := ast.Unparen(e).(*ast.Ident)

	return ok && w.pass.TypesInfo.Uses[id] == w.on
}

// callback names a callback, so that two uses of one have the same name.
func (c *checker) callback(e ast.Expr) string {
	switch e := ast.Unparen(e).(type) {
	case *ast.Ident, *ast.SelectorExpr, *ast.IndexExpr:
		return c.pass.Pkg.Path() + "." + types.ExprString(e)
	}

	return ""
}

// given returns the channels that e registers, a function that an application calls.
func (c *checker) given(e ast.Expr) []Channel {
	switch e := ast.Unparen(e).(type) {
	case *ast.FuncLit:
		return c.function(e)
	case *ast.Ident:
		return c.of(c.pass.TypesInfo.Uses[e])
	case *ast.SelectorExpr:
		return c.of(c.pass.TypesInfo.Uses[e.Sel])
	}

	return nil
}

// of returns the channels that obj registers, when it is a function.
func (c *checker) of(obj types.Object) []Channel {
	fn, ok := obj.(*types.Func)
	if !ok {
		return nil
	}
	fn = fn.Origin()
	if decl := c.declared[fn]; decl != nil {
		return c.function(decl)
	}
	var fact Fact
	c.pass.ImportObjectFact(fn, &fact)

	return fact.Channels
}

// elsewhere returns a copy of the channels of another function than the one at hand.
func elsewhere(channels []Channel) []Channel {
	channels = slices.Clone(channels)
	for i := range channels {
		channels[i].here = false
	}

	return channels
}

// application compares the channels of the packages in a laravel.Options with each other,
// and with those of its routes.
func (c *checker) application(literal *ast.CompositeLit) {
	if !is(c.pass.TypesInfo.TypeOf(literal), options) {
		return
	}
	var earlier []Channel
	add := func(at ast.Expr, added []Channel) {
		added = elsewhere(added)
		c.compare(at, earlier, added, false)
		earlier = append(earlier, added...)
	}
	if packages, ok := field(literal, "Packages").(*ast.CompositeLit); ok {
		for _, e := range packages.Elts {
			// An element with an index has no type.
			if t := c.pass.TypesInfo.TypeOf(e); t != nil {
				register, _, _ := types.LookupFieldOrMethod(t, true, c.pass.Pkg, "Register")
				add(e, c.of(register))
			}
		}
	}
	if routes, ok := field(literal, "Routes").(*ast.CompositeLit); ok {
		if given := field(routes, "Channels"); given != nil {
			add(given, c.given(given))
		}
	}
}

// field returns the value of the field called name in a literal, or nil.
func field(literal *ast.CompositeLit, name string) ast.Expr {
	for _, e := range literal.Elts {
		if pair, ok := e.(*ast.KeyValueExpr); ok && pair.Key.(*ast.Ident).Name == name {
			return ast.Unparen(pair.Value)
		}
	}

	return nil
}

// compare reports each of added that one of earlier keeps from deciding, and marks it as
// Dead. Only a channel that is Sure does so for certain. An application can't register a
// channel before those of its packages, so there none is movable.
func (c *checker) compare(at ast.Expr, earlier, added []Channel, movable bool) {
	twice := false
	for i := range added {
		later := &added[i]
		same := func(e Channel) bool { return e.Sure && e.Private == later.Private && e.Pattern == later.Pattern }
		takes := func(e Channel) bool { return e.Private == later.Private && covers(e.Pattern, later.Pattern) }
		first := func(e Channel) bool { return e.Sure && takes(e) }
		if slices.ContainsFunc(earlier, same) {
			// The framework panics for the first one of a call, and registers no other.
			if !twice {
				c.report(at, fmt.Sprintf("the broadcast channel %s is registered twice", later.Pattern))
			}
			twice, later.Dead = true, true
		}
		place := slices.IndexFunc(earlier, first)
		if place < 0 || later.Dead {
			continue
		}
		later.Dead = true
		e := earlier[place]
		// One callback for both decides all the same.
		if e.Callback != "" && e.Callback == later.Callback {
			continue
		}
		kind := "presence"
		if later.Private {
			kind = "private"
		}
		words := fmt.Sprintf("the callback of the %s channel %s%s is never asked who may join, since %s%s is registered before it and matches each of its names", kind, later.Pattern, later.place(), e.Pattern, e.place())
		// One that may be there before both decides when it is, wherever later goes.
		if !slices.ContainsFunc(earlier[:place], takes) {
			words += fmt.Sprintf(", so the callback of %s decides", e.Pattern)
			// Of two patterns with the same names, either may be the one that is meant.
			if movable && !covers(later.Pattern, e.Pattern) {
				words += fmt.Sprintf(": register %s before %s", later.Pattern, e.Pattern)
			}
		}
		c.report(at, words)
	}
}

func (c *checker) report(at ast.Expr, words string) {
	c.reports = append(c.reports, analysis.Diagnostic{Pos: at.Pos(), End: at.End(), Message: words})
}

// place says where a channel is registered, unless that is in the function at hand.
func (ch Channel) place() string {
	if ch.here {
		return ""
	}

	return " at " + ch.At
}

// covers reports whether the pattern a matches each name that b matches. A parameter
// matches any part that isn't empty, and a text only itself (routing/channels.go:293).
func covers(a, b string) bool {
	as, bs := strings.Split(a, "."), strings.Split(b, ".")

	return len(as) == len(bs) && !slices.ContainsFunc(as, func(part string) bool {
		other := bs[0]
		bs = bs[1:]

		return !strings.HasPrefix(part, "{") && part != other
	})
}
