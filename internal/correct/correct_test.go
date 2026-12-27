// Package correct_test writes the fixtures again in forms that say the same,
// and demands that no analyzer reports more of them than of the fixtures, and
// that none panics. A form moves an expression into a variable, a field, a map,
// a channel, or a function, which a compound assignment or a write of its own
// may fill, after another value of the same type. So a check that reads the
// value that a variable starts with, or half of what reaches a call, reports
// code that is right.
package correct_test

import (
	"cmp"
	"fmt"
	"go/ast"
	"go/constant"
	"go/token"
	"go/types"
	"maps"
	"path/filepath"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"testing"

	"golang.org/x/tools/go/analysis"
	"golang.org/x/tools/go/packages"
	"golang.org/x/tools/go/types/typeutil"

	"github.com/mpyw/laravel-go-lint/analyzers"
	"github.com/mpyw/laravel-go-lint/backgroundctx"
	"github.com/mpyw/laravel-go-lint/dbtransaction"
	"github.com/mpyw/laravel-go-lint/internal/oddcode"
	"github.com/mpyw/laravel-go-lint/internal/oddcode/change"
	"github.com/mpyw/laravel-go-lint/internal/oddcode/once"
	"github.com/mpyw/laravel-go-lint/internal/oddcode/rewrite"
	"github.com/mpyw/laravel-go-lint/internal/random"
	"github.com/mpyw/laravel-go-lint/middlewarestack"
	"github.com/mpyw/laravel-go-lint/routetable"
	"github.com/mpyw/laravel-go-lint/slackaction"
)

// A site is an expression of a fixture that a form can move.
type site struct {
	expr ast.Expr
	// stmt is the statement of a block that holds it, which declarations can
	// come before, or nil.
	stmt ast.Stmt
}

// A fixture is a package with the places that the forms change, and what the
// analyzers say of it.
type fixture struct {
	rewrite *rewrite.Rewrite
	sites   []site
	// values are the constants of the package by the kind of their type, which
	// a variable may start with.
	values  map[types.BasicKind][]string
	reports map[place]int
	words   map[place]string
	// broken are the lines of the functions that have a report, which aren't
	// code that is right.
	broken map[line]bool
	// wrong says of each site whether its line is broken, and forms gives the
	// places of the forms that it can take.
	wrong []bool
	forms [][]int
}

// A place is where an analyzer reports.
type place struct {
	analyzer, file string
	line           int
}

// A line is one of a file.
type line struct {
	file   string
	number int
}

// An edit moves one site into a form.
type edit struct{ site, form, value int }

// A variant is the fixture of a case, and its edits.
type variant struct {
	fixture int
	// wrong is for the edits of the lines that have a report. They show that
	// the forms reach what an analyzer reads, since its report goes with some.
	// A report may move then, so only a case without them may have no new one.
	wrong bool
	edits []edit
}

// A form writes the value of an expression in another way. old is a value that
// the variable holds first. It gives the statements that go before the
// expression's, and what stands where the expression stood.
type form struct {
	name string
	// stmt is for a form that needs statements before the expression's.
	stmt bool
	// kinds are the types that it is for: all, when 0.
	info types.BasicInfo
	// write gives text in which $v is a name of this site, $T the type, $e the
	// expression, and $o the old value.
	before, after string
	// compound is for a form that changes a number where it is, by nothing: a
	// field of a literal, or what an assignment assigns.
	compound string
	// often is how many times as often as another one a site draws the form,
	// for one that few sites can take: once, when 0.
	often int
}

var forms = []form{
	{name: "parentheses", after: "($e)"},
	{name: "a generic function", after: "odd($e)"},
	{name: "a function that is called at once", after: "func() $T { return $e }()"},
	{name: "a map", after: "map[int]$T{0: $e}[0]"},
	{name: "a field", after: "(struct{ F $T }{$e}).F"},
	{name: "a conversion", after: "($T)($e)"},
	{name: "a parameter", after: "func($vP $T) $T { return $vP }($e)"},
	{name: "a variable", stmt: true, before: "var $v $T = $e; ", after: "$v"},
	{name: "a later assignment", stmt: true, before: "var $v $T; $v = $e; ", after: "$v"},
	{name: "an assignment over another value", stmt: true, before: "var $v $T = $o; $v = $e; ", after: "$v"},
	{name: "one of several assignments", stmt: true, before: "var $v $T = $o; var $vN int; $v, $vN = $e, $vN; ", after: "$v"},
	{name: "two values of a map", stmt: true, before: "$vM := map[int]$T{0: $e}; var $v $T = $o; var $vB bool; $v, $vB = $vM[0]; _ = $vB; ", after: "$v"},
	{name: "two values of an assertion", stmt: true, before: "var $vA any = $e; var $v $T = $o; var $vB bool; $v, $vB = $vA.($T); _ = $vB; ", after: "$v"},
	{name: "two values of a channel", stmt: true, before: "$vC := make(chan $T, 1); $vC <- $e; var $v $T = $o; var $vB bool; $v, $vB = <-$vC; _ = $vB; ", after: "$v"},
	{name: "a write through a pointer", stmt: true, before: "var $v $T = $o; $vP := &$v; *$vP = $e; ", after: "$v"},
	{name: "a write of a function", stmt: true, before: "var $v $T = $o; func() { $v = $e }(); ", after: "$v"},
	{name: "a range", stmt: true, before: "var $v $T = $o; for _, $v = range []$T{$e} { }; ", after: "$v"},
	{name: "a select", stmt: true, before: "$vC := make(chan $T, 1); $vC <- $e; var $v $T = $o; select { case $v = <-$vC: }; ", after: "$v"},
	{name: "a variable of an alias", stmt: true, before: "type $vA = $T; var $v $vA = $e; ", after: "$v"},
	{name: "a named type and back", stmt: true, info: types.IsNumeric | types.IsString | types.IsBoolean, before: "type $vN $T; var $v $vN = $vN($e); ", after: "$T($v)"},
	{name: "a switch", stmt: true, before: "var $v $T = $o; switch { default: $v = $e }; ", after: "$v"},
	{name: "a branch", stmt: true, before: "var $v $T = $o; if len(\"\") == 0 { $v = $e }; ", after: "$v"},
	{name: "a field that is set later", stmt: true, before: "var $vS struct{ F $T }; $vS.F = $o; $vS.F = $e; ", after: "$vS.F"},
	{name: "a new pointer", stmt: true, before: "$vP := new($T); *$vP = $e; ", after: "*$vP"},
	{name: "a product with 1", often: 4, stmt: true, info: types.IsNumeric, before: "var $v $T = $e; $v *= 1; ", after: "$v"},
	{name: "a sum with 0", often: 4, stmt: true, info: types.IsNumeric, before: "var $v $T = $e; $v += 0; ", after: "$v"},
	{name: "a sum from 0", often: 4, stmt: true, info: types.IsNumeric, before: "var $v $T = $o; $v = 0; $v += $e; ", after: "$v"},
	{name: "a text put together", stmt: true, info: types.IsString, before: "var $v $T = $o; $v = \"\"; $v += $e; ", after: "$v"},
	{name: "fields of a literal that are multiplied by 1", often: 20, compound: "$v.$F *= 1; ", after: "func() $T { $v := $e; $compounds; return $v }()"},
	{name: "what is assigned, multiplied by 1", often: 20, stmt: true, compound: "; $l *= 1"},
	{name: "what is assigned, added 0 to", often: 20, stmt: true, compound: "; $l += 0"},
	{name: "a variable of the package", after: "$vG", before: "var $vG $T = $e"},
	{name: "a variable of the package that init sets", after: "$vG", before: "var $vG $T = $o\nfunc init() { $vG = $e }"},
}

// assigns says that a form changes what a statement assigns.
func (f form) assigns() bool { return f.stmt && f.compound != "" }

// ofPackage says that a form declares what goes at the end of the file.
func (f form) ofPackage() bool { return !f.stmt && f.before != "" }

// sitesOf finds the expressions of a package that a form can move.
func sitesOf(pkg *packages.Package) []site {
	var sites []site
	// A variable that is declared without a value holds nothing until
	// something writes it, which == takes for a question of its own.
	unset := map[types.Object]bool{}
	for _, file := range pkg.Syntax {
		ast.Inspect(file, func(n ast.Node) bool {
			if spec, ok := n.(*ast.ValueSpec); ok && len(spec.Values) == 0 {
				for _, name := range spec.Names {
					unset[pkg.TypesInfo.Defs[name]] = true
				}
			}

			return true
		})
	}
	for _, file := range pkg.Syntax {
		var stack []ast.Node
		ast.Inspect(file, func(n ast.Node) bool {
			if n == nil {
				stack = stack[:len(stack)-1]
				return true
			}
			stack = append(stack, n)
			e, ok := n.(ast.Expr)
			if id, isName := e.(*ast.Ident); ok && isName && unset[pkg.TypesInfo.Uses[id]] {
				return true
			}
			if !ok || !movable(pkg, e, stack) || evidence(pkg, e, stack) {
				return true
			}
			sites = append(sites, site{e, statementOf(stack)})

			return true
		})
	}

	return sites
}

// isChained says whether a method is called on an expression, the last node of stack.
func isChained(e ast.Expr, stack []ast.Node) bool {
	sel, ok := stack[len(stack)-2].(*ast.SelectorExpr)

	return ok && sel.X == e && len(stack) > 2 && isCall(stack[len(stack)-3])
}

func isCall(n ast.Node) bool {
	_, ok := n.(*ast.CallExpr)

	return ok
}

// evidence says whether an expression is a constant that keeps an analyzer
// silent, so that one that hides it may report. The name in a call of the urls
// package is: admin.home, beside a route home, shows that the router of that
// route has a prefix of names. So is what a method such as LongRunning returns:
// one that always says false asks for what happens without it.
func evidence(pkg *packages.Package, e ast.Expr, stack []ast.Node) bool {
	// What says nothing, such as a Backoff without waits, is what an option is
	// without it, and a field that is set to nothing loses no value.
	if nothing(pkg, e) {
		return true
	}
	if ofLock(pkg, e) {
		return true
	}
	// A variable that gets a struct is a copy of it, which == compares with it on
	// purpose.
	switch ast.Unparen(e).(type) {
	case *ast.Ident, *ast.StarExpr:
		_, isStruct := pkg.TypesInfo.TypeOf(e).Underlying().(*types.Struct)
		switch stack[len(stack)-2].(type) {
		case *ast.AssignStmt, *ast.ValueSpec:
			if isStruct {
				return true
			}
		}
	}
	// Nor does numeric report a comparison with that copy, which it knows by
	// the name on each side.
	if up, ok := stack[len(stack)-2].(*ast.BinaryExpr); ok && (up.Op == token.EQL || up.Op == token.NEQ) {
		if _, isStruct := pkg.TypesInfo.TypeOf(e).Underlying().(*types.Struct); isStruct {
			return true
		}
	}
	// It knows a copy in another field of one value by the name of that value.
	if up, ok := stack[len(stack)-2].(*ast.SelectorExpr); ok && len(stack) > 2 {
		_, isStruct := pkg.TypesInfo.TypeOf(up).Underlying().(*types.Struct)
		switch stack[len(stack)-3].(type) {
		case *ast.BinaryExpr, *ast.AssignStmt:
			if isStruct {
				return true
			}
		}
	}
	// A later argument of inertia.Render replaces the props of an earlier one,
	// which the analyzer then leaves alone.
	if up, ok := stack[len(stack)-2].(*ast.CallExpr); ok && slices.Index(up.Args, e) > 1 {
		if callee := typeutil.StaticCallee(pkg.TypesInfo, up); callee != nil && callee.FullName() == "go.laravel.com/inertia.Render" {
			return true
		}
	}
	// Several assertions of one variable name the types that it may hold, so
	// sessionvalue reports none of them.
	if _, ok := stack[len(stack)-2].(*ast.TypeAssertExpr); ok {
		if _, ok := e.(*ast.Ident); ok {
			return true
		}
	}
	// A chain whose result is dropped is left alone when an earlier call of it
	// may panic, since that call may be why it is written. Moved out of the
	// chain, the last one is a dropped result like any other.
	if sel, ok := stack[len(stack)-2].(*ast.SelectorExpr); ok && sel.X == e && len(stack) > 3 {
		if assign, ok := stack[len(stack)-4].(*ast.AssignStmt); ok && types.ExprString(assign.Lhs[0]) == "_" {
			return true
		}
	}
	// An error that a line gives to _ by its name is dropped on purpose, which
	// httpresult then leaves alone.
	if assign, ok := stack[len(stack)-2].(*ast.AssignStmt); ok && len(assign.Lhs) == 1 && types.ExprString(assign.Lhs[0]) == "_" {
		if _, ok := e.(*ast.Ident); ok && types.Identical(pkg.TypesInfo.TypeOf(e), types.Universe.Lookup("error").Type()) {
			return true
		}
	}
	// The same holds for a method value in such a chain, whose call isn't known
	// to be one that may panic.
	if call, ok := stack[len(stack)-2].(*ast.CallExpr); ok && call.Fun == e {
		for _, n := range stack {
			if assign, ok := n.(*ast.AssignStmt); ok && types.ExprString(assign.Lhs[0]) == "_" {
				return true
			}
		}
	}
	// So does a call that may refuse its value in a function that defers another, which may
	// recover from the panic.
	if call, ok := stack[len(stack)-2].(*ast.CallExpr); ok && call.Fun == e || isChained(e, stack) {
		for _, n := range stack {
			if f, ok := n.(*ast.FuncLit); ok && slices.ContainsFunc(f.Body.List, func(s ast.Stmt) bool { _, later := s.(*ast.DeferStmt); return later }) {
				return true
			}
		}
	}
	// userpassword knows which variable a pointer to an error writes only where the
	// pointer gets its address.
	if address, ok := e.(*ast.UnaryExpr); ok && address.Op == token.AND && pkg.TypesInfo.TypeOf(e).String() == "*error" {
		return true
	}
	// A flag in a field of a variable of the package is shared as well, but
	// sharedwrite names only a variable. Held in one, its report is true.
	if sel, ok := e.(*ast.SelectorExpr); ok && strings.HasPrefix(pkg.TypesInfo.TypeOf(e).String(), "*go.laravel.com/feature.Flag[") {
		if id, ok := sel.X.(*ast.Ident); ok && pkg.TypesInfo.Uses[id] != nil && pkg.TypesInfo.Uses[id].Parent() == pkg.Types.Scope() {
			return true
		}
	}
	// A search with a constant condition of When isn't read at all.
	if up, ok := stack[len(stack)-2].(*ast.CallExpr); ok && pkg.TypesInfo.Types[e].Value != nil {
		if sel, ok := up.Fun.(*ast.SelectorExpr); ok && sel.Sel.Name == "When" {
			return true
		}
	}
	// The options of an application hold its lists.
	if pkg.TypesInfo.TypeOf(e).String() == "go.laravel.com.Options" {
		return true
	}
	// What an application lists, such as Workflows, shows which form of a type
	// it knows, so a list that is hidden leaves only the other lists.
	if _, ok := pkg.TypesInfo.TypeOf(e).Underlying().(*types.Slice); ok {
		switch up := stack[len(stack)-2].(type) {
		case *ast.KeyValueExpr:
			return true
		case *ast.CallExpr:
			if callee := typeutil.StaticCallee(pkg.TypesInfo, up); callee != nil && callee.Pkg().Path() == "go.laravel.com" {
				return true
			}
		}
	}
	// An analyzer reads these methods only when they return at once.
	for _, n := range stack {
		if f, ok := n.(*ast.FuncDecl); ok && f.Recv != nil && slices.Contains([]string{"LongRunning", "WithTicks", "JobOptions"}, f.Name.Name) {
			return true
		}
	}
	call, ok := stack[len(stack)-2].(*ast.CallExpr)
	if !ok {
		return false
	}
	callee := typeutil.StaticCallee(pkg.TypesInfo, call)

	// So is the callback of a channel, which is left alone while an earlier channel
	// that takes its names has the callback of the same name.
	if _, ok := e.(*ast.Ident); ok && callee != nil && strings.HasPrefix(callee.FullName(), "(*go.laravel.com/routing.Channels).") {
		return true
	}

	// So is a route or a channel, which no analyzer sees when a method value
	// registers it.
	return callee != nil && (call.Fun == e && callee.Pkg().Path() == "go.laravel.com/routing" ||
		callee.Pkg().Path() == "go.laravel.com/urls" && pkg.TypesInfo.Types[e].Value != nil)
}

// ofLock says whether an expression makes a lock that an analyzer leaves alone
// for how it is made, and can't once that is hidden: one that is restored, whose
// Acquire always fails, so that nobody reads what it gives, or one whose lifetime
// has no unit, when nobody takes it.
func ofLock(pkg *packages.Package, e ast.Expr) bool {
	found := false
	ast.Inspect(e, func(n ast.Node) bool {
		call, ok := n.(*ast.CallExpr)
		if !ok {
			return !found
		}
		switch callee := typeutil.StaticCallee(pkg.TypesInfo, call); {
		case callee == nil:
		case callee.FullName() == "go.laravel.com/cache.RestoreLock":
			found = true
		case callee.FullName() == "go.laravel.com/cache.Lock":
			_, bare := call.Args[len(call.Args)-1].(*ast.BasicLit)
			found = found || bare
		}

		return !found
	})

	return found
}

// nothing says whether an expression is written out as a zero value, or as an
// empty one, such as the path ".".
func nothing(pkg *packages.Package, e ast.Expr) bool {
	tv := pkg.TypesInfo.Types[e]
	if v := tv.Value; v != nil {
		return v.String() == "0" || v.String() == "false" || v.String() == `""` || v.String() == `"."`
	}
	lit, ok := ast.Unparen(e).(*ast.CompositeLit)
	if !ok {
		return types.ExprString(e) == "nil"
	}

	return !slices.ContainsFunc(lit.Elts, func(e ast.Expr) bool {
		if pair, ok := e.(*ast.KeyValueExpr); ok {
			e = pair.Value
		}

		return !nothing(pkg, e)
	})
}

// movable says whether an expression is a value that stands where another
// expression of its type can.
func movable(pkg *packages.Package, e ast.Expr, stack []ast.Node) bool {
	tv, ok := pkg.TypesInfo.Types[e]
	if !ok || !tv.IsValue() {
		return false
	}
	if basic, ok := tv.Type.(*types.Basic); ok && (basic.Kind() == types.UntypedNil || basic.Kind() == types.Invalid) {
		return false
	}
	if _, ok := tv.Type.(*types.Tuple); ok {
		return false
	}
	if pkg.Fset.Position(e.Pos()).Line != pkg.Fset.Position(e.End()).Line {
		return false
	}
	switch up := stack[len(stack)-2].(type) {
	case *ast.CallExpr:
		// A method value, which is called later.
		sel, method := e.(*ast.SelectorExpr)

		return e != up.Fun || method && pkg.TypesInfo.Selections[sel] != nil && pkg.TypesInfo.Selections[sel].Kind() == types.MethodVal
	case *ast.SelectorExpr:
		// The receiver of a method. One with a pointer method has to stay
		// where it is, so that the method changes it.
		sel := pkg.TypesInfo.Selections[up]
		if sel == nil || up.X != e {
			return false
		}
		if _, pointer := tv.Type.Underlying().(*types.Pointer); pointer || types.IsInterface(tv.Type) {
			return true
		}
		method, ok := sel.Obj().(*types.Func)
		if !ok {
			return false
		}
		_, pointer := method.Signature().Recv().Type().(*types.Pointer)

		return !pointer
	case *ast.CompositeLit:
		return e != up.Type
	case *ast.KeyValueExpr:
		return up.Value == e
	case *ast.AssignStmt:
		return slices.Contains(up.Rhs, e)
	case *ast.ReturnStmt:
		return true
	case *ast.ValueSpec:
		return slices.Contains(up.Values, e)
	case *ast.TypeAssertExpr:
		return up.X == e
	case *ast.BinaryExpr:
		return true
	case *ast.IndexExpr:
		return up.Index == e
	case *ast.UnaryExpr:
		return up.Op != token.AND
	case *ast.IfStmt:
		return up.Cond == e
	case *ast.SwitchStmt:
		return up.Tag == e
	}

	return false
}

// local says whether an expression uses a name that a function declares
// outside of it.
func local(pkg *packages.Package, e ast.Expr) bool {
	found := false
	ast.Inspect(e, func(n ast.Node) bool {
		if id, ok := n.(*ast.Ident); ok {
			o := pkg.TypesInfo.Uses[id]
			found = found || o != nil && o.Parent() != nil && o.Parent() != types.Universe && o.Parent() != pkg.Types.Scope() &&
				(o.Pos() < e.Pos() || e.End() <= o.Pos()) && !isPackageName(o)
		}

		return !found
	})

	return found
}

func isPackageName(o types.Object) bool {
	_, ok := o.(*types.PkgName)

	return ok
}

// statementOf gives the statement of a block that runs the last node of the
// stack once, when declarations can come before it, or nil.
func statementOf(stack []ast.Node) ast.Stmt {
	for i := len(stack) - 2; i > 0; i-- {
		// What an if declares first isn't there before it.
		if n, ok := stack[i].(*ast.IfStmt); ok && n.Init != nil {
			return nil
		}
		switch n := stack[i].(type) {
		case *ast.FuncLit, *ast.ForStmt, *ast.RangeStmt, *ast.CaseClause, *ast.CommClause:
			return nil
		case *ast.BinaryExpr:
			// What is on the right of && may not run, and may not be able to.
			if n.Op == token.LAND || n.Op == token.LOR {
				return nil
			}
		case ast.Stmt:
			switch stack[i-1].(type) {
			case *ast.BlockStmt, *ast.CaseClause, *ast.CommClause:
			default:
				continue
			}
			switch n.(type) {
			case *ast.ExprStmt, *ast.AssignStmt, *ast.ReturnStmt, *ast.DeferStmt, *ast.GoStmt, *ast.IfStmt, *ast.SwitchStmt:
				return n
			}

			return nil
		}
	}

	return nil
}

// valuesOf gives the constants of a package by the kind of their type.
func valuesOf(pkg *packages.Package) map[types.BasicKind][]string {
	seen := map[types.BasicKind]map[string]bool{}
	for _, tv := range pkg.TypesInfo.Types {
		if tv.Value == nil {
			continue
		}
		basic, ok := tv.Type.Underlying().(*types.Basic)
		if !ok {
			continue
		}
		var text string
		switch kind := kindOf(basic); tv.Value.Kind() {
		case constant.String:
			text = strconv.Quote(constant.StringVal(tv.Value))
			put(seen, kind, text)
		case constant.Int:
			put(seen, kind, tv.Value.ExactString())
		case constant.Bool:
			put(seen, kind, tv.Value.String())
		}
	}
	values := map[types.BasicKind][]string{}
	for kind, texts := range seen {
		values[kind] = slices.Sorted(maps.Keys(texts))
	}

	return values
}

func put(seen map[types.BasicKind]map[string]bool, kind types.BasicKind, text string) {
	if seen[kind] == nil {
		seen[kind] = map[string]bool{}
	}
	seen[kind][text] = true
}

// kindOf is the kind of a typed or an untyped basic type.
func kindOf(basic *types.Basic) types.BasicKind {
	return types.Default(basic).(*types.Basic).Kind()
}

// oldValue gives a value of the type of a site that a variable can hold first.
func (f *fixture) oldValue(t types.Type, spelled string, n int) string {
	if t.String() == "context.Context" {
		return []string{"nil", "context.Background()", "context.TODO()"}[n%3]
	}
	if basic, ok := t.Underlying().(*types.Basic); ok {
		values := f.values[kindOf(basic)]
		if n%(len(values)+1) > 0 {
			return values[n%(len(values)+1)-1]
		}
	}

	return "*new(" + spelled + ")"
}

// takes says whether a form can move a site.
func (f *fixture) takes(s site, form form) bool {
	r := f.rewrite
	if form.stmt && (s.stmt == nil || r.Fset.Position(s.stmt.Pos()).Line != r.Fset.Position(s.expr.Pos()).Line) {
		return false
	}
	t := types.Default(r.TypesInfo.TypeOf(s.expr))
	if basic, ok := t.Underlying().(*types.Basic); form.info != 0 && (!ok || basic.Info()&form.info == 0) {
		return false
	}
	// At the end of the file, a name of a function stands for what the package
	// declares, if for anything. A call would run at another time.
	if form.ofPackage() && (local(r.Package, s.expr) || calls(s.expr)) {
		return false
	}
	// A struct written again has fields of its own, which a report on one moves
	// to.
	if strings.Contains(t.String(), "struct{") && strings.Contains(form.before+form.after, "$T") {
		return false
	}
	if form.assigns() {
		return assigned(r.Package, s) != nil
	}

	return form.compound == "" || numbers(r.Package, s.expr) != nil
}

// formsOf gives the forms that can move a site, by their places, each as often as
// it is to be drawn.
func (f *fixture) formsOf(s site) []int {
	var all []int
	for i, form := range forms {
		if f.takes(s, form) {
			all = append(all, slices.Repeat([]int{i}, max(form.often, 1))...)
		}
	}

	return all
}

// apply makes the edits of a variant, and gives it with the edits that it
// compiles with, or nil when none does.
func (f *fixture) apply(edits []edit) (*rewrite.Variant, []edit) {
	r := f.rewrite
	r.Restart()
	var begun []edit
	for _, e := range edits {
		s, form := f.sites[e.site], forms[e.form]
		// An edit inside another would be written twice, where its statements
		// hold the text of the other.
		if slices.ContainsFunc(begun, func(e edit) bool {
			other := f.sites[e.site].expr

			return other.Pos() < s.expr.End() && s.expr.Pos() < other.End()
		}) {
			continue
		}
		begun = append(begun, e)
		var node ast.Node = s.expr
		if form.stmt {
			node = s.stmt
		}
		r.Begin(node)
		if form.assigns() {
			r.After(s.stmt, strings.ReplaceAll(form.compound, "$l", r.Text(assigned(r.Package, s))))
			continue
		}
		t := types.Default(r.TypesInfo.TypeOf(s.expr))
		spelled := r.Spell(s.expr, t)
		old := f.oldValue(t, spelled, e.value)
		if strings.HasPrefix(old, "context.") {
			old = r.Spell(s.expr, t)
			old = strings.TrimSuffix(old, "Context") + []string{"", "Background()", "TODO()"}[e.value%3]
		}
		text := strings.NewReplacer("$T", spelled, "$e", r.Text(s.expr), "$o", old, "$v", fmt.Sprintf("odd%d", e.site))
		var compounds strings.Builder
		if form.compound != "" {
			for _, field := range numbers(r.Package, s.expr) {
				compounds.WriteString(text.Replace(strings.ReplaceAll(form.compound, "$F", field)))
			}
		}
		after := strings.ReplaceAll(form.after, "$compounds; ", compounds.String())
		r.Replace(s.expr, text.Replace(after))
		switch {
		case form.stmt:
			r.Before(s.stmt, text.Replace(form.before))
		case form.ofPackage():
			r.Declare(s.expr, text.Replace(form.before))
		}
	}
	v := r.Check("forms")
	if v == nil {
		return nil, nil
	}
	var kept []edit
	for i, e := range begun {
		if r.Kept(i) {
			kept = append(kept, e)
		}
	}

	return v, kept
}

// assigned gives what the statement of a site assigns its value to, when that
// is a number that a compound assignment can write where it is.
func assigned(pkg *packages.Package, s site) ast.Expr {
	assign, ok := s.stmt.(*ast.AssignStmt)
	if !ok || len(assign.Lhs) != 1 || len(assign.Rhs) != 1 || assign.Rhs[0] != s.expr || types.ExprString(assign.Lhs[0]) == "_" {
		return nil
	}
	t := pkg.TypesInfo.TypeOf(assign.Lhs[0])
	if t == nil {
		return nil
	}
	if basic, ok := t.Underlying().(*types.Basic); !ok || basic.Info()&types.IsNumeric == 0 {
		return nil
	}

	return assign.Lhs[0]
}

// numbers gives the fields that a literal of a struct, or its address, sets to a
// number.
func numbers(pkg *packages.Package, e ast.Expr) []string {
	if address, ok := e.(*ast.UnaryExpr); ok && address.Op == token.AND {
		e = address.X
	}
	lit, ok := e.(*ast.CompositeLit)
	if !ok {
		return nil
	}
	if _, ok := pkg.TypesInfo.TypeOf(lit).Underlying().(*types.Struct); !ok {
		return nil
	}
	var fields []string
	for _, element := range lit.Elts {
		pair, ok := element.(*ast.KeyValueExpr)
		if !ok {
			return nil
		}
		if basic, ok := pkg.TypesInfo.TypeOf(pair.Value).Underlying().(*types.Basic); ok && basic.Info()&types.IsNumeric != 0 {
			fields = append(fields, types.ExprString(pair.Key))
		}
	}

	return fields
}

// calls reports whether e calls anything, outside the functions that it holds.
func calls(e ast.Expr) bool {
	found := false
	ast.Inspect(e, func(n ast.Node) bool {
		switch n.(type) {
		case *ast.FuncLit:
			return false
		case *ast.CallExpr:
			found = true
		}

		return !found
	})

	return found
}

// load gives the fixtures, with what the analyzers say of each.
func load(t *testing.T) []*fixture {
	t.Helper()
	pkgs, err := packages.Load(&packages.Config{Mode: packages.LoadAllSyntax, Dir: "../../testdata"}, "./...")
	if err != nil {
		t.Fatal(err)
	}
	pkgs = slices.DeleteFunc(pkgs, func(p *packages.Package) bool {
		return strings.HasSuffix(p.PkgPath, "/oracle") || strings.HasSuffix(p.PkgPath, "/oddcode")
	})
	if packages.PrintErrors(pkgs) > 0 || len(pkgs) < 100 {
		t.Fatalf("found %d packages of fixtures that build", len(pkgs))
	}
	slices.SortFunc(pkgs, func(a, b *packages.Package) int { return cmp.Compare(a.PkgPath, b.PkgPath) })
	known := rewrite.Importer{}
	packages.Visit(pkgs, func(p *packages.Package) bool {
		known[p.PkgPath] = p.Types

		return true
	}, nil)
	fixtures := make([]*fixture, len(pkgs))
	for i, pkg := range pkgs {
		r, err := rewrite.New(pkg, known)
		if err != nil {
			t.Fatal(err)
		}
		fixtures[i] = &fixture{rewrite: r, sites: sitesOf(pkg), values: valuesOf(pkg)}
	}
	reports, words := reportsOf(t, pkgs, func(_ int, _ string, line int) int { return line }, func(_ int, p oddcode.Panic) {
		t.Fatalf("%s panics on %s: %s", p.Analyzer, p.Pkg.Path(), p.Words)
	})
	for i, reports := range reports {
		f := fixtures[i]
		f.reports, f.words = reports, words[i]
		f.broken = brokenLines(f.rewrite.Package, reports)
		f.wrong, f.forms = make([]bool, len(f.sites)), make([][]int, len(f.sites))
		for j, s := range f.sites {
			at := f.rewrite.Fset.Position(s.expr.Pos())
			f.wrong[j], f.forms[j] = f.broken[line{at.Filename, at.Line}], f.formsOf(s)
		}
	}

	return fixtures
}

// brokenLines gives the lines of each function that a report is in, and of each
// report outside of one. What a report hides in such a function, such as the
// next panic of the same boot, may show once a form hides the first.
func brokenLines(pkg *packages.Package, reports map[place]int) map[line]bool {
	broken := map[line]bool{}
	for at := range reports {
		broken[line{at.file, at.line}] = true
	}
	for _, file := range pkg.Syntax {
		ast.Inspect(file, func(n ast.Node) bool {
			switch n.(type) {
			case *ast.FuncDecl, *ast.FuncLit:
			default:
				return true
			}
			from, to := pkg.Fset.Position(n.Pos()), pkg.Fset.Position(n.End())
			// The smallest function around a report is the one that is broken.
			for at := range reports {
				if at.file != from.Filename || at.line < from.Line || at.line > to.Line || functionWithin(pkg, n, at) {
					continue
				}
				for l := from.Line; l <= to.Line; l++ {
					broken[line{from.Filename, l}] = true
				}
			}

			return true
		})
	}

	return broken
}

// functionWithin says whether a function inside n has the line of a report.
func functionWithin(pkg *packages.Package, n ast.Node, at place) bool {
	found := false
	ast.Inspect(n, func(m ast.Node) bool {
		if lit, ok := m.(*ast.FuncLit); ok && m != n {
			found = found || pkg.Fset.Position(lit.Pos()).Line <= at.line && at.line <= pkg.Fset.Position(lit.End()).Line
		}

		return !found
	})

	return found
}

// reportsOf runs the analyzers on the packages, and gives the reports of each,
// with what they say.
func reportsOf(t *testing.T, pkgs []*packages.Package, home func(pkg int, file string, line int) int, panicked func(int, oddcode.Panic)) ([]map[place]int, []map[place]string) {
	t.Helper()
	graph, panics, err := oddcode.Analyze(checked, pkgs)
	if err != nil {
		t.Fatal(err)
	}
	at := map[*types.Package]int{}
	reports := make([]map[place]int, len(pkgs))
	words := make([]map[place]string, len(pkgs))
	for i, pkg := range pkgs {
		at[pkg.Types], reports[i], words[i] = i, map[place]int{}, map[place]string{}
	}
	for _, p := range panics {
		panicked(at[p.Pkg], p)
	}
	for _, act := range graph.Roots {
		i := at[act.Package.Types]
		for _, d := range act.Diagnostics {
			pos := act.Package.Fset.Position(d.Pos)
			key := place{act.Analyzer.Name, pos.Filename, pos.Line}
			if !slices.Contains(act.Package.GoFiles, pos.Filename) {
				// A place that comes from a fact is there only where one process runs all packages.
				t.Errorf("%s reports on %s in a file of another package, %s: %s", act.Analyzer.Name, act.Package.PkgPath, pos, d.Message)

				continue
			}
			key.line = home(i, pos.Filename, pos.Line)
			reports[i][key]++
			words[i][key] += "\n" + d.Message
		}
	}

	return reports, words
}

// causes are the causes of the reports that words holds, one for each line.
func causes(words string) []string {
	var all []string
	for _, message := range strings.Split(strings.TrimPrefix(words, "\n"), "\n") {
		if at := strings.LastIndex(message, ": "); at >= 0 {
			message = message[:at]
		}
		all = append(all, varies.ReplaceAllString(message, ""))
	}

	return all
}

// countBySaid counts the causes of the reports of a package.
func countBySaid(words map[place]string) map[string]int {
	count := map[string]int{}
	for at, said := range words {
		for _, c := range causes(said) {
			count[at.analyzer+" "+c]++
		}
	}

	return count
}

// varies finds what a form may change of a report: the places that it names,
// and the hint of ours.
var varies = regexp.MustCompile(`\.go:\d+| \([^()]*(\([^()]*\))?[^()]*\)$`)

// moved finds what a form declares at the end of a file.
var moved = regexp.MustCompile(`^(?:var|func init\(\) \{) odd(\d+)G`)

// read gives the analyzers the text of the variants where they read a file of
// one, as dbtransaction does for its comments. It gives what undoes that.
func read(written map[*types.Package]map[string]string) (undo func()) {
	var undone []func()
	for _, a := range checked {
		run := a.Run
		a.Run = func(pass *analysis.Pass) (any, error) {
			if files, ok := written[pass.Pkg]; ok {
				disk := pass.ReadFile
				pass.ReadFile = func(name string) ([]byte, error) {
					if text, ok := files[name]; ok {
						return []byte(text), nil
					}

					return disk(name)
				}
			}

			return run(pass)
		}
		undone = append(undone, func() { a.Run = run })
	}

	return func() {
		for _, undo := range undone {
			undo()
		}
	}
}

// external is dbtransaction, which is txbypass under a name of ours. It reports
// each use of the context around a transaction, such as one that a function
// gives back to db.Outside, so what a form says to it is for its own tests.
// backgroundctx leaves out what dbtransaction reports, so it isn't asked
// either where dbtransaction has a report.
var external = dbtransaction.Analyzer.Name

// ordered is the fixture whose silence is about other routes than the one that a
// form changes: a route that an earlier panic of the same boot hides.
const ordered = "example.com/app/route/conflict"

// checked are the analyzers that the test runs.
var checked = analyzers.All

// batch is how many sites the variants have that the analyzers get at once: those
// of about 400 packages, as in internal/oddcode. More would take 6 GB of memory. A
// case that is made smaller has many variants of one package, which may be large.
const batch = 80_000

// A checker runs the analyzers on the variants, and counts what they show.
type checker struct {
	fixtures []*fixture
	// made are the edits of each form, edited those of correct lines of the
	// fixtures of each analyzer, and lost the reports of it that a form hid.
	// They count the edits that a variant compiles with.
	made, edited, lost map[string]int
}

func (k *checker) check(t *testing.T, cases []variant, fail random.Fail) {
	t.Helper()
	cases = slices.Clone(cases)
	var pkgs []*packages.Package
	var of []int
	var variants []*rewrite.Variant
	for i, c := range cases {
		v, kept := k.fixtures[c.fixture].apply(c.edits)
		if v == nil {
			continue
		}
		// What a case has made is what it is asked about.
		cases[i].edits = kept
		pkgs, of, variants = append(pkgs, v.Package), append(of, i), append(variants, v)
	}
	if len(pkgs) == 0 {
		return
	}
	failed := map[int]bool{}
	// What a form declares at the end of a file counts on the line that it
	// was taken from.
	home := func(at int, file string, line int) int {
		f := k.fixtures[cases[of[at]].fixture]
		lines := strings.Split(variants[at].Files[file], "\n")
		if m := moved.FindStringSubmatch(lines[min(line, len(lines))-1]); m != nil {
			n, err := strconv.Atoi(m[1])
			if err != nil {
				t.Fatal(err)
			}

			return f.rewrite.Fset.Position(f.sites[n].expr.Pos()).Line
		}

		return line
	}
	written := map[*types.Package]map[string]string{}
	for i, v := range variants {
		written[pkgs[i].Types] = v.Files
	}
	defer read(written)()
	reports, words := reportsOf(t, pkgs, home, func(at int, p oddcode.Panic) {
		failed[at] = true
		fail(of[at], "%s panics on %s: %s\n%s", p.Analyzer, p.Pkg.Path(), p.Words, source(variants[at]))
	})
	for j, got := range reports {
		if failed[j] {
			continue
		}
		f := k.fixtures[cases[of[j]].fixture]
		said, now := countBySaid(f.words), countBySaid(words[j])
		shared := false
		for at := range f.reports {
			shared = shared || at.analyzer == external
		}
		for at, n := range got {
			// A report that moves, as that on a type that is reported once
			// does, says what the fixture says elsewhere.
			if !cases[of[j]].wrong && at.analyzer != external && (f.rewrite.PkgPath != ordered || at.analyzer != routetable.Analyzer.Name) && (!shared || at.analyzer != backgroundctx.Analyzer.Name) && !f.broken[line{at.file, at.line}] && slices.ContainsFunc(causes(words[j][at]), func(c string) bool { return now[at.analyzer+" "+c] > said[at.analyzer+" "+c] }) {
				fail(of[j], "%s reports %d times where it reports %d times in the fixture, with %s:%s\n%s",
					at.analyzer, n, f.reports[at], f.named(cases[of[j]].edits), words[j][at], around(variants[j], at))
			}
		}
		counted := map[string]bool{}
		for at, n := range f.reports {
			switch {
			case cases[of[j]].wrong:
				k.lost[at.analyzer] += max(n-got[at], 0)
			case !counted[at.analyzer]:
				counted[at.analyzer] = true
				k.edited[at.analyzer] += len(cases[of[j]].edits)
			}
		}
		for _, e := range cases[of[j]].edits {
			k.made[forms[e.form].name]++
		}
	}
}

// TestNoAnalyzerReportsAnotherForm writes the fixtures in other forms, which say
// the same, and demands no report that the fixtures don't have, and no panic.
//
// -rapid.seed looks at other forms. A run takes the seeds that follow it, one for
// each case, so give seeds that are far apart, such as 1000000 and 2000000.
func TestNoAnalyzerReportsAnotherForm(t *testing.T) {
	if !once.Runs {
		t.Skip("coverage.sh runs the tests of odd code, without -race and the tag leanmodel")
	}
	fixtures := load(t)
	c := checker{fixtures: fixtures, made: map[string]int{}, lost: map[string]int{}, edited: map[string]int{}}
	// Few fixtures assign a number where a compound assignment can follow, so more
	// cases are of those. Some analyzers, such as logattr and servicetype, have few
	// fixtures, so other cases draw an analyzer first.
	var all, assigning []int
	of := map[string][]int{}
	for i, f := range fixtures {
		all = append(all, i)
		if slices.ContainsFunc(f.sites, func(s site) bool { return s.stmt != nil && assigned(f.rewrite.Package, s) != nil }) {
			assigning = append(assigning, i)
		}
		for at := range f.reports {
			if !slices.Contains(of[at.analyzer], i) {
				of[at.analyzer] = append(of[at.analyzer], i)
			}
		}
	}
	reporting := slices.Sorted(maps.Keys(of))
	draw := func(r random.Rand) variant {
		from := all
		switch {
		case r.OneIn(4):
			from = assigning
		case r.OneIn(6):
			from = of[reporting[r.IntN(len(reporting))]]
		}
		v := variant{fixture: from[r.IntN(len(from))], wrong: r.OneIn(3)}
		f := fixtures[v.fixture]
		for i, forms := range f.forms {
			// Each site draws three numbers, whether or not it is edited, so that
			// the case without one edit draws the others as they are.
			edited := r.OneIn(3) && f.wrong[i] == v.wrong
			form, value := 1, 1
			if edited {
				form, value = len(forms), 64
			}
			e := edit{i, r.IntN(form), r.IntN(value)}
			if edited {
				e.form = forms[e.form]
				v.edits = append(v.edits, e)
			}
		}

		return v
	}
	random.Batch(t, 1, 8*len(fixtures), draw, func(cases []variant, fail random.Fail) {
		for from := 0; from < len(cases); {
			to := from
			for sites := 0; to < len(cases) && sites < batch; to++ {
				sites += len(fixtures[cases[to].fixture].sites)
			}
			c.check(t, cases[from:to], func(at int, format string, args ...any) { fail(from+at, format, args...) })
			from = to
		}
	})
	reached := 0
	for _, a := range checked {
		t.Logf("%s: %d edits of correct lines of its fixtures, %d reports of wrong lines that a form hid", a.Name, c.edited[a.Name], c.lost[a.Name])
		if c.lost[a.Name] > 0 {
			reached++
		}
		// The fixtures of slackaction and middlewarestack are a few lines.
		if !t.Failed() && a != slackaction.Analyzer && a != middlewarestack.Analyzer && c.edited[a.Name] < 10 {
			t.Errorf("only %d edits are of correct lines of the fixtures of %s", c.edited[a.Name], a.Name)
		}
	}
	// A form hides a report where it reaches what the analyzer reads. Those that
	// report a declaration, such as modeltag, have nothing for a form to move.
	if !t.Failed() && reached < 22 {
		t.Errorf("the forms reach what only %d analyzers read", reached)
	}
	for _, f := range forms {
		t.Logf("%d edits are of the form %q", c.made[f.name], f.name)
		if !t.Failed() && c.made[f.name] < 50 {
			t.Errorf("only %d edits are of the form %q", c.made[f.name], f.name)
		}
	}
}

// TestAliasesChangeNoReport writes the types of the fixtures under other names, as
// type Request = web.Request does, and demands the same reports on the same lines. All
// fixtures are written at once, so that what an analyzer learns of a package that another
// one imports has the aliases too. No type is left out: one that a declaration can't name is
// for declarable in internal/oddcode/change. It writes the fields of embedded structs as
// promoted ones too.
func TestAliasesChangeNoReport(t *testing.T) {
	if !once.Runs {
		t.Skip("coverage.sh runs the tests of odd code, without -race and the tag leanmodel")
	}
	fixtures := load(t)
	for _, c := range change.All {
		if c.Name != change.Alias && c.Name != change.AliasInside && c.Name != change.Promoted {
			continue
		}
		t.Run(c.Name, func(t *testing.T) {
			rewrites := make([]*rewrite.Rewrite, len(fixtures))
			for i, f := range fixtures {
				f.rewrite.Restart()
				c.Make(f.rewrite)
				rewrites[i] = f.rewrite
			}
			var pkgs []*packages.Package
			var of []*fixture
			var variants []*rewrite.Variant
			written := map[*types.Package]map[string]string{}
			places := 0
			for i, v := range rewrite.Together(rewrites, c.Name) {
				if v == nil {
					t.Errorf("%s doesn't build", rewrites[i].PkgPath)
					continue
				}
				places += rewrites[i].Site
				for _, at := range rewrites[i].Dropped() {
					t.Errorf("%s doesn't build with an alias of the type at %s", rewrites[i].PkgPath, at)
				}
				pkgs, of, variants = append(pkgs, v.Package), append(of, fixtures[i]), append(variants, v)
				written[v.Types] = v.Files
			}
			t.Logf("%d types of %d fixtures have an alias", places, len(pkgs))
			defer read(written)()
			reports, words := reportsOf(t, pkgs, func(at int, file string, line int) int {
				return aliased(t, of[at].rewrite, variants[at].Files[file], line)
			}, func(_ int, p oddcode.Panic) {
				t.Errorf("%s panics on %s: %s", p.Analyzer, p.Pkg.Path(), p.Words)
			})
			for i, got := range reports {
				for at, n := range got {
					if n > of[i].reports[at] {
						t.Errorf("a new report of %s:%s\n%s", at.analyzer, words[i][at], around(variants[i], at))
					}
				}
				for at, n := range of[i].reports {
					if n > got[at] {
						t.Errorf("a lost report of %s:%s\n%s", at.analyzer, of[i].words[at], around(variants[i], at))
					}
				}
			}
		})
	}
}

// alias finds the declaration of an alias at the end of a file, with the place of its type
// in the fixture.
var alias = regexp.MustCompile(`^type odd\w+_(\d+) = `)

// aliased gives the line of a fixture that a line of its variant was taken from.
func aliased(t *testing.T, r *rewrite.Rewrite, text string, line int) int {
	lines := strings.Split(text, "\n")
	for i := line; i > 0; i-- {
		m := alias.FindStringSubmatch(lines[i-1])
		if m == nil {
			continue
		}
		pos, err := strconv.Atoi(m[1])
		if err != nil {
			t.Fatal(err)
		}

		return r.Fset.Position(token.Pos(pos)).Line + line - i
	}

	return line
}

// named names the forms of edits.
func (f *fixture) named(edits []edit) string {
	names := make([]string, len(edits))
	for i, e := range edits {
		at := f.rewrite.Fset.Position(f.sites[e.site].expr.Pos())
		names[i] = fmt.Sprintf("%s of %s (%s:%d)", forms[e.form].name, types.ExprString(f.sites[e.site].expr), filepath.Base(at.Filename), at.Line)
	}

	return strings.Join(names, ", ")
}

// source is the source of a variant.
func source(v *rewrite.Variant) string {
	var all strings.Builder
	for _, name := range slices.Sorted(maps.Keys(v.Files)) {
		fmt.Fprintf(&all, "// %s\n%s\n", name, v.Files[name])
	}

	return all.String()
}

// around is the code around a report in a variant.
func around(v *rewrite.Variant, at place) string {
	lines := strings.Split(v.Files[at.file], "\n")
	var all strings.Builder
	fmt.Fprintf(&all, "%s:%d:\n%s", at.file, at.line, strings.Join(lines[max(at.line-3, 0):min(at.line+2, len(lines))], "\n"))
	for _, l := range lines {
		if moved.MatchString(l) {
			all.WriteString("\n" + l)
		}
	}

	return all.String()
}
