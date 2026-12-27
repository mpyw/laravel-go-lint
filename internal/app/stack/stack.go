// Package stack checks the middleware that an application adds beside a default one, to
// loosen it, and the settings beside them that stop the boot.
package stack

import (
	"go/ast"
	"go/constant"
	"go/token"
	"go/types"
	"maps"
	"reflect"
	"slices"
	"strings"

	"golang.org/x/tools/go/analysis"
	"golang.org/x/tools/go/analysis/passes/inspect"
	"golang.org/x/tools/go/ast/inspector"

	"github.com/mpyw/laravel-go-lint/internal/app/refused"
	"github.com/mpyw/laravel-go-lint/internal/app/removed"
	"github.com/mpyw/laravel-go-lint/internal/hint"
	"github.com/mpyw/laravel-go-lint/internal/program"
	"github.com/mpyw/laravel-go-lint/internal/route/pathvalue"
	"github.com/mpyw/laravel-go-lint/internal/testfile"
)

// loosens are the settings of each default middleware that only loosen it, and the stacks
// that another one added to them runs beside the default one. With StatefulAPI, the last one
// of the web stack runs on API routes in place of the default one where last is set.
var loosens = map[string]struct {
	settings, stacks []string
	last             bool
}{
	"TrimStrings":         {[]string{"Except"}, []string{"Global", "Web", "API"}, false},
	"ConvertEmptyStrings": {[]string{"Except"}, []string{"Global", "Web", "API"}, false},
	"EncryptCookies":      {[]string{"Except"}, []string{"Web"}, true},
	"ValidateCSRFToken":   {[]string{"Except", "AllowSameSite"}, []string{"Web"}, true},
}

// A Fact holds what a package and all those that it imports do with the middleware of an
// application. A driver gives a package only the facts of its direct imports, so each has the
// rest too.
type Fact struct{ Packages []Package }

// AFact marks Fact as an analysis fact.
func (*Fact) AFact() {}

// A Package is what one package does.
type Package struct {
	Path string
	// Others are the middleware that it takes out or adds in code that isn't an
	// application's function.
	Others removed.Set
	// Read is whether it reads laravel.Options.Middleware, whose function it may then call
	// in another one.
	Read bool
	// Given counts the functions that it gives that option, and Assigned is whether it
	// assigns one, which may take the place of another.
	Given    int
	Assigned bool
	// Calls are the functions of a *laravel.Middleware that it names for anything but that
	// option, so that another function may call them after it takes a default one out.
	Calls []string
	// Stateful is whether it names the StatefulAPI of a laravel.Middleware for anything but to
	// set it to false, which it is without that.
	Stateful bool
	Loose    []Loose
	Refused  []Refused
}

// A Refused is a setting of the function Func, or "" for a literal, that stops the boot with
// Words. Field and Place say which it is, and where. In are the functions and variables of the
// package that give an application the function.
type Refused struct {
	Func, Words, Field, Place string
	In                        []string
	at                        token.Pos
}

// A Loose is a middleware that loosens nothing, or several of a type that are added at once.
type Loose struct {
	// Kind is its type, Param the name of the function's parameter, and Place where the
	// first is.
	Kind, Param, Place string
	Settings           []string
	// Others counts those after the first.
	Others int
	// Last is whether one of them runs on API routes, alone, in a program with StatefulAPI.
	Last bool
	// Func is the function that adds them, or "" for a literal.
	Func string
	at   token.Pos
}

// Analyzer records the Fact of each package, and gives its Reports. They are in the program,
// package main, which has all the others below it: only there it is known that no package
// takes the default middleware out.
var Analyzer = &analysis.Analyzer{
	Name:       "laravelstacks",
	Doc:        "find the middleware that applications add beside a default one, and those that packages take out",
	Requires:   []*analysis.Analyzer{inspect.Analyzer},
	FactTypes:  []analysis.Fact{(*Fact)(nil)},
	ResultType: reflect.TypeFor[program.Reports](),
	Run:        func(pass *analysis.Pass) (any, error) { return check(pass), nil },
}

// Run reports each middleware of an application's function that loosens nothing, and each of
// its settings that the boot refuses.
func Run(pass *analysis.Pass) {
	for _, d := range pass.ResultOf[Analyzer].(program.Reports) {
		pass.Report(d)
	}
}

func check(pass *analysis.Pass) (reports program.Reports) {
	// The router takes middleware out of the stack of one route, web declares the stacks, and
	// auth has one of its own for API routes.
	if path := pass.Pkg.Path(); program.ReadsOptions(pass.Pkg) || path == "go.laravel.com/routing" || path == "go.laravel.com/web" || path == "go.laravel.com/auth" {
		return nil
	}
	packages := map[string]Package{}
	for _, f := range program.Facts(pass) {
		for _, p := range f.Fact.(*Fact).Packages {
			packages[p.Path] = p
		}
	}
	// A package that never meets the framework only passes on what its imports say.
	if pathvalue.Reaches(pass.Pkg) {
		if own := read(pass); !reflect.DeepEqual(own, Package{Path: own.Path}) {
			packages[own.Path] = own
		}
	}
	if len(packages) == 0 {
		return nil
	}
	fact := &Fact{slices.SortedFunc(maps.Values(packages), func(a, b Package) int { return strings.Compare(a.Path, b.Path) })}
	pass.ExportPackageFact(fact)
	main := program.Main(pass.Pkg)
	if main == nil {
		return nil
	}
	var others, calls []string
	given, assigned, stateful, unknown := 0, false, false, false
	for _, p := range fact.Packages {
		if p.Read {
			return nil
		}
		unknown = unknown || p.Others.All
		others = append(others, p.Others.Types...)
		calls = append(calls, p.Calls...)
		given += p.Given
		assigned = assigned || p.Assigned
		stateful = stateful || p.Stateful
	}
	if assigned && given > 1 {
		return nil
	}
	named := names(pass)
	for _, p := range fact.Packages {
		// report has the words for a report at at, or for one at the main function.
		report := func(at token.Pos, here, there string) {
			switch {
			case p.Path == pass.Pkg.Path():
				reports = append(reports, analysis.Diagnostic{Pos: at, Message: here})
			case hint.Ours(pass, types.NewPackage(p.Path, "")):
				reports = append(reports, analysis.Diagnostic{Pos: main.Pos(), Message: there})
			}
		}
		for _, l := range p.Loose {
			if !unknown && !slices.Contains(others, l.Kind) && !slices.Contains(calls, l.Func) && (!stateful || !l.Last) {
				report(l.at, l.words(""), l.words(l.Place))
			}
		}
		for _, r := range p.Refused {
			// Another command may start the application that has it.
			used := p.Path == pass.Pkg.Path() || slices.ContainsFunc(r.In, func(name string) bool { return named[p.Path+"."+name] })
			if used && !slices.Contains(calls, r.Func) {
				report(r.at, r.Words, hint.Add(r.Words, r.Field+" at "+r.Place))
			}
		}
	}

	return reports
}

// words are the report on l, which is at place, or where the report is for "".
func (l Loose) words(place string) string {
	settings, the, has := strings.Join(l.Settings, " and "), "this ", "has"
	if len(l.Settings) > 1 {
		settings, the, has = settings+" settings", "these ", "have"
	}
	if place != "" {
		the, settings = "the ", settings+" at "+place
	}
	start := the + settings + " " + has + " no effect, since the default middleware." + l.Kind + " still runs: "
	if l.Others == 0 {
		return start + "pass your middleware." + l.Kind + " to " + l.Param + ".Replace"
	}

	// Each Replace takes the place of the one before.
	return start + "put all settings in one middleware." + l.Kind + ", and pass it to " + l.Param + ".Replace"
}

// read reads what the package does, but for its tests.
func read(pass *analysis.Pass) Package {
	in := pass.ResultOf[inspect.Analyzer].(*inspector.Inspector)
	functions := removed.Functions(pass, in)
	p := Package{Path: pass.Pkg.Path(), Others: *removed.Outside(pass, functions)}
	// given are the names of the option where it is given a function, and values those of the
	// functions.
	given, values := map[*ast.Ident]bool{}, map[*ast.Ident]bool{}
	// off are the names of StatefulAPI where it is set to false.
	off := map[*ast.Ident]bool{}
	value := func(e ast.Expr) {
		switch e := ast.Unparen(e).(type) {
		case *ast.Ident:
			values[e] = true
		case *ast.SelectorExpr:
			values[e.Sel] = true
		}
	}
	tests := testfile.Of(pass)
	for n := range in.PreorderSeq((*ast.KeyValueExpr)(nil), (*ast.AssignStmt)(nil), (*ast.Ident)(nil)) {
		if tests.Has(n.Pos()) {
			continue
		}
		switch n := n.(type) {
		case *ast.KeyValueExpr:
			if id, ok := n.Key.(*ast.Ident); ok && option(pass, id) {
				given[id] = true
				value(n.Value)
			}
		case *ast.AssignStmt:
			for i, lhs := range n.Lhs {
				sel, ok := ast.Unparen(lhs).(*ast.SelectorExpr)
				if !ok {
					continue
				}
				if len(n.Lhs) == len(n.Rhs) {
					id, _ := ast.Unparen(n.Rhs[i]).(*ast.Ident)
					off[sel.Sel] = pass.TypesInfo.Uses[id] == types.Universe.Lookup("false")
				}
				if option(pass, sel.Sel) {
					given[sel.Sel] = true
					p.Assigned = true
					if len(n.Lhs) == len(n.Rhs) {
						value(n.Rhs[i])
					}
				}
			}
		case *ast.Ident:
			fn, isFunc := pass.TypesInfo.Uses[n].(*types.Func)
			switch {
			case isFunc && !values[n] && fn.Signature().Params().Len() > 0 && removed.Named(fn.Signature().Params().At(0).Type(), "go.laravel.com") == "Middleware":
				p.Calls = append(p.Calls, fn.FullName())
			case given[n]:
				p.Given++
			case option(pass, n):
				p.Read = true
			case removed.Stateful(pass.TypesInfo, n) && !off[n]:
				p.Stateful = true
			}
		}
	}
	for _, fn := range functions {
		p.Loose = append(p.Loose, loose(pass, fn)...)
		for _, r := range refused.Of(pass, fn) {
			p.Refused = append(p.Refused, Refused{nameOf(fn), r.Words, r.Field, program.Place(pass, r.At.Pos()), holders(pass, fn), r.At.Pos()})
		}
	}

	return p
}

// names are the functions and variables of other packages that the package names, but for its
// tests, each with the path of its package.
func names(pass *analysis.Pass) map[string]bool {
	all := map[string]bool{}
	tests := testfile.Of(pass)
	for id, object := range pass.TypesInfo.Uses {
		if object.Pkg() != nil && object.Parent() == object.Pkg().Scope() && !tests.Has(id.Pos()) {
			all[object.Pkg().Path()+"."+object.Name()] = true
		}
	}

	return all
}

// holders are the functions and variables of the package whose declaration has the literal fn,
// or names the function fn, and those that name one of them.
func holders(pass *analysis.Pass, fn removed.Function) (all []string) {
	held := map[types.Object]bool{fn.Object: fn.Object != nil}
	holds := func(n ast.Node) (found bool) {
		ast.Inspect(n, func(n ast.Node) bool {
			id, ok := n.(*ast.Ident)
			found = found || n == fn.Body || ok && held[pass.TypesInfo.Uses[id]]

			return !found
		})

		return found
	}
	// add adds the names of a declaration that holds fn, and says whether one is new.
	add := func(n ast.Node, names ...*ast.Ident) (added bool) {
		if held[pass.TypesInfo.Defs[names[0]]] || !holds(n) {
			return false
		}
		for _, name := range names {
			held[pass.TypesInfo.Defs[name]] = true
			all = append(all, name.Name)
		}

		return true
	}
	for again := true; again; {
		again = false
		for _, file := range pass.Files {
			for _, decl := range file.Decls {
				switch decl := decl.(type) {
				case *ast.FuncDecl:
					again = decl.Recv == nil && add(decl, decl.Name) || again
				case *ast.GenDecl:
					for _, spec := range decl.Specs {
						if spec, ok := spec.(*ast.ValueSpec); ok {
							again = add(spec, spec.Names...) || again
						}
					}
				}
			}
		}
	}

	return all
}

func option(pass *analysis.Pass, id *ast.Ident) bool {
	return program.Option(pass.TypesInfo, id) == "Middleware"
}

// An addition is a middleware that a function adds to a stack. Kind is its type, or "" for
// one that isn't of the framework, and settings those that it has, or nil when it does more
// than to loosen, or is added in code that may run again. In is the block of the call.
type addition struct {
	arg         ast.Expr
	kind, stack string
	settings    []string
	in          ast.Node
	// last is set when StatefulAPI runs it on API routes in place of the default one.
	last bool
}

// nameOf is the full name of an application's function, or "" for a literal.
func nameOf(fn removed.Function) string {
	if fn, ok := fn.Object.(*types.Func); ok {
		return fn.FullName()
	}

	return ""
}

// loose gives the middleware that the function adds and that loosen nothing, when it does
// nothing else with its stacks than to add to them and take out of them.
func loose(pass *analysis.Pass, fn removed.Function) (all []Loose) {
	own := removed.Inside(pass, fn)
	added, known := additions(pass, fn)
	if own.All || !known {
		return nil
	}
	seen := map[string]bool{}
	for _, first := range added {
		if first.settings == nil || seen[first.kind] || slices.Contains(own.Types, first.kind) {
			continue
		}
		seen[first.kind] = true
		l := Loose{Kind: first.kind, Func: nameOf(fn), Param: fn.Param.Name, Settings: first.settings, Last: first.last, Place: program.Place(pass, first.arg.Pos()), at: first.arg.Pos()}
		// Replace puts one middleware in the place of each of its type. So another one that
		// is stricter, that runs under another condition, or in another stack, would go.
		together := true
		for _, other := range added {
			if other.kind != first.kind || other.arg == first.arg {
				continue
			}
			together = together && other.settings != nil && other.stack == first.stack && other.in == first.in
			l.Others++
			l.Last = l.Last || other.last
		}
		if together {
			all = append(all, l)
		}
	}

	return all
}

// additions gives what the function adds. It is unknown when the function uses its stacks in
// another way, or adds a middleware of a type that isn't known.
func additions(pass *analysis.Pass, fn removed.Function) (added []addition, known bool) {
	param := pass.TypesInfo.Defs[fn.Param]
	// used are the uses of the parameter that the check knows.
	used := map[*ast.Ident]bool{}
	use := func(e ast.Expr) {
		if id, ok := ast.Unparen(e).(*ast.Ident); ok {
			used[id] = true
		}
	}
	known = true
	var stack []ast.Node
	ast.Inspect(fn.Body, func(n ast.Node) bool {
		if n == nil {
			stack = stack[:len(stack)-1]

			return true
		}
		switch n := n.(type) {
		case *ast.CallExpr:
			switch name, on, of := removed.Method(pass, n); name {
			case "Append", "Prepend":
				use(of)
				known = known && !n.Ellipsis.IsValid()
				for _, arg := range n.Args {
					known = known && !types.IsInterface(pass.TypesInfo.TypeOf(arg))
					kind := removed.Named(pass.TypesInfo.TypeOf(arg), removed.MiddlewarePath)
					var loose []string
					if !removed.Repeats(stack) {
						loose = settings(pass, on, arg)
					}
					added = append(added, addition{arg, kind, on, loose, removed.Block(stack), name == "Append" && loosens[kind].last})
				}
			case "Remove", "Replace":
				use(of)
			}
		case *ast.SelectorExpr:
			if removed.Setting(n.Sel.Name) {
				use(n.X)
			}
		case *ast.Ident:
			known = known && (pass.TypesInfo.Uses[n] != param || used[n])
		}
		stack = append(stack, n)

		return true
	})

	return added, known
}

// settings gives the settings of arg when it is written out, and only loosens the default
// middleware of the stack.
func settings(pass *analysis.Pass, stack string, arg ast.Expr) []string {
	e := ast.Unparen(arg)
	if u, ok := e.(*ast.UnaryExpr); ok && u.Op == token.AND {
		e = ast.Unparen(u.X)
	}
	lit, ok := e.(*ast.CompositeLit)
	if !ok {
		return nil
	}
	rule, ok := loosens[removed.Named(pass.TypesInfo.TypeOf(lit), removed.MiddlewarePath)]
	if !ok || !slices.Contains(rule.stacks, stack) {
		return nil
	}
	var names []string
	for _, element := range lit.Elts {
		kv, ok := element.(*ast.KeyValueExpr)
		if !ok {
			return nil
		}
		name := kv.Key.(*ast.Ident).Name
		if !slices.Contains(rule.settings, name) || !set(pass, kv.Value) {
			return nil
		}
		names = append(names, name)
	}
	slices.Sort(names)
	slices.Reverse(names)

	return names
}

// set reports whether value may loosen something: it isn't false, nil, or an empty list.
func set(pass *analysis.Pass, value ast.Expr) bool {
	v := pass.TypesInfo.Types[value]
	if v.IsNil() || v.Value != nil && v.Value.Kind() == constant.Bool && !constant.BoolVal(v.Value) {
		return false
	}
	if t := pass.TypesInfo.TypeOf(value).Underlying(); t == types.Typ[types.Bool] && v.Value == nil {
		return false
	}
	lit, ok := ast.Unparen(value).(*ast.CompositeLit)

	return !ok || len(lit.Elts) > 0
}
