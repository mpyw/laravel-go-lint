// Package action reports a Slack action of a button or a menu that the application
// doesn't list. Slack sends the action's name back with a click, and the framework finds
// no action of that name, logs a warning, and answers with a 200, so nothing happens
// (slack/action.go:340). It reports too a listed action whose JobOptions the framework
// ignores. Line numbers are those of go.laravel.com v0.7.0.
//
// The button, the action, and the list are mostly in three packages. The one that has the
// laravel.Options imports the others, so what each uses and lists is a fact.
package action

import (
	"fmt"
	"go/ast"
	"go/constant"
	"go/token"
	"go/types"
	"maps"
	"path/filepath"
	"reflect"
	"slices"
	"strings"

	"golang.org/x/tools/go/analysis"
	"golang.org/x/tools/go/analysis/passes/inspect"
	"golang.org/x/tools/go/ast/inspector"
	"golang.org/x/tools/go/types/typeutil"

	"github.com/mpyw/laravel-go-lint/internal/program"
	"github.com/mpyw/laravel-go-lint/internal/queue/dispatch"
	"github.com/mpyw/laravel-go-lint/internal/queue/jobtype"
	"github.com/mpyw/laravel-go-lint/internal/queue/optional"
	"github.com/mpyw/laravel-go-lint/internal/typename"
	"github.com/mpyw/laravel-go-lint/internal/variable"
)

const (
	field   = "SlackActions"
	options = "go.laravel.com.Options"
	slack   = "go.laravel.com/slack."
	naming  = "ActionName"
	// queueOptions is what the JobOptions of an action returns.
	queueOptions = "go.laravel.com/queue.Options"
	// handle is the signature of the method of a slack.Action.
	handle = "(context.Context, *go.laravel.com/slack.Interaction) error"
)

// Carriers are the types with a field Action. TestCarriersAreTheFrameworks finds them in
// the framework's source.
var Carriers = []string{slack + "Button", slack + "ConversationsSelect", slack + "Option", slack + "UsersSelect"}

// A Fact holds what a package and all those it imports use and list. A driver gives a
// package only the facts of its direct imports, so each fact has the rest too.
type Fact struct{ Packages []Package }

// AFact marks Fact as an analysis fact.
func (*Fact) AFact() {}

// A Package is what one package says of the Slack actions of an application.
type Package struct {
	Path string
	// Names has each ActionName method that the package declares and that returns a
	// constant.
	Names []Name
	Used  []Used
	// Listed has the name of each action that the package lists.
	Listed []string
	// Unknown is whether it lists an action whose name isn't known.
	Unknown bool
	// App is whether it has the laravel.Options of an application.
	App bool
}

// A Name is what a method returns, by the method's full name. A fact has a list, since
// a map has no order, and a driver compares facts by their bytes.
type Name struct{ Method, Returns string }

// A Used is an action that a button or a menu carries outside a test.
type Used struct {
	// Name is what Slack sends back.
	Name string
	// Type is the action's type in a report, and Fix what to add to the list.
	Type, Fix string
	// Place is its package, file, and line, on any machine.
	Place string
	at    ast.Expr
}

// A ListFact holds the names of the actions in the list that a variable starts as, and the
// reports on the JobOptions of each.
type ListFact struct{ Names, Ignored []string }

// AFact marks ListFact as an analysis fact.
func (*ListFact) AFact() {}

// Reports are the reports on a package.
type Reports []analysis.Diagnostic

// Analyzer records the Facts of each package, and gives its Reports.
var Analyzer = &analysis.Analyzer{
	Name:       "laravelslackactions",
	Doc:        "find the Slack actions that packages use in buttons and menus, and those that they list",
	Requires:   []*analysis.Analyzer{inspect.Analyzer},
	Run:        func(pass *analysis.Pass) (any, error) { return check(pass), nil },
	FactTypes:  []analysis.Fact{new(Fact), new(ListFact)},
	ResultType: reflect.TypeFor[Reports](),
}

// Run reports each action that a click finds nowhere.
func Run(pass *analysis.Pass) {
	for _, d := range pass.ResultOf[Analyzer].(Reports) {
		pass.Report(d)
	}
}

// A reader reads what one package uses and lists.
type reader struct {
	pass  *analysis.Pass
	own   Package
	names map[string]string
	// at is where the package gives an application its list, or would.
	at ast.Expr
	// certain are the reports that need no other list: on names that the framework
	// cuts, and on options that it ignores.
	certain Reports
}

func check(pass *analysis.Pass) Reports {
	packages := map[string]Package{}
	for _, f := range program.Facts(pass) {
		if fact, ok := f.Fact.(*Fact); ok {
			for _, p := range fact.Packages {
				packages[p.Path] = p
			}
		}
	}
	var all []Package
	for _, path := range slices.Sorted(maps.Keys(packages)) {
		all = append(all, packages[path])
	}
	r := reader{pass: pass, own: Package{Path: pass.Pkg.Path()}, names: map[string]string{}}
	for _, p := range all {
		for _, name := range p.Names {
			r.names[name.Method] = name.Returns
		}
	}
	if usesSlack(pass.Pkg) {
		r.read()
	}
	if len(r.own.Names)+len(r.own.Used)+len(r.own.Listed) > 0 || r.own.Unknown || r.own.App {
		all = append(all, r.own)
	}
	if len(all) > 0 {
		pass.ExportPackageFact(&Fact{all})
	}

	return append(r.certain, r.reports(all)...)
}

// usesSlack reports whether p imports a package that names an action. One that doesn't
// has nothing to read, which saves the time to look.
func usesSlack(p *types.Package) bool {
	return slices.ContainsFunc(p.Imports(), func(p *types.Package) bool {
		return p.Path() == "go.laravel.com" || p.Path() == "go.laravel.com/slack"
	})
}

// read reads the package. The names and the lists of its variables come first, since
// the rest may use them.
func (r *reader) read() {
	in := r.pass.ResultOf[inspect.Analyzer].(*inspector.Inspector)
	in.Preorder([]ast.Node{(*ast.FuncDecl)(nil)}, func(n ast.Node) {
		if fd := n.(*ast.FuncDecl); fd.Name.Name == naming && fd.Recv != nil {
			if name, ok := returned(r.pass.TypesInfo, fd); ok {
				method := r.pass.TypesInfo.Defs[fd.Name].(*types.Func)
				r.own.Names = append(r.own.Names, Name{method.FullName(), name})
				r.names[method.FullName()] = name
				r.separated(fd, method, name)
			}
		}
	})
	for _, set := range r.pass.TypesInfo.InitOrder {
		v := set.Lhs[0]
		if !isList(v.Type()) || r.changed(v) {
			continue
		}
		if names, ok := r.list(set.Rhs); ok {
			fact := &ListFact{Names: names}
			for _, d := range r.ignored(set.Rhs) {
				fact.Ignored = append(fact.Ignored, d.Message)
			}
			r.pass.ExportObjectFact(v, fact)
		}
	}
	in.Preorder([]ast.Node{(*ast.CompositeLit)(nil), (*ast.CallExpr)(nil), (*ast.AssignStmt)(nil)}, func(n ast.Node) {
		if dispatch.InTest(r.pass, n.Pos()) {
			return
		}
		switch n := n.(type) {
		case *ast.CompositeLit:
			spelled := typename.Of(r.pass.TypesInfo.TypeOf(n))
			if slices.Contains(Carriers, spelled) {
				r.use(value(n, "Action"))
			} else if spelled == options {
				r.application(n)
			}
		case *ast.CallExpr:
			r.register(n)
		case *ast.AssignStmt:
			// What was in the list before, and what is in it after, isn't followed.
			r.own.Unknown = r.own.Unknown || slices.ContainsFunc(n.Lhs, func(e ast.Expr) bool {
				selector, ok := ast.Unparen(e).(*ast.SelectorExpr)

				return ok && selector.Sel.Name == field && isList(r.pass.TypesInfo.TypeOf(selector))
			})
		}
	})
}

// separated reports an ActionName that holds the "#" that ends an action's
// name in the ID that a button or a menu carries (slack/action.go:402). A click
// gives the ID back, and the framework takes what comes before the first "#"
// for the name (slack/action.go:336). The method may be one of a type that is
// no action.
func (r *reader) separated(fd *ast.FuncDecl, method *types.Func, name string) {
	if !strings.Contains(name, "#") || dispatch.InTest(r.pass, fd.Pos()) {
		return
	}
	t := jobtype.Declarer(method)
	// The action is the value when it has Handle, and else the pointer. Its
	// ActionName is the one that the framework calls.
	action := t
	if jobtype.Signature(action, "Handle") != handle {
		action = types.NewPointer(t)
	}
	if jobtype.Signature(action, "Handle") != handle || jobtype.Signature(action, naming) != "() string" {
		return
	}
	result := fd.Body.List[0].(*ast.ReturnStmt).Results[0]
	r.certain = append(r.certain, analysis.Diagnostic{
		Pos: result.Pos(), End: result.End(),
		Message: fmt.Sprintf(`a click never runs %s, since the framework cuts an action's name at its first "#": take the "#" out of the name`, jobtype.Text(t)),
	})
}

// returned gives the constant that fd does nothing but return.
func returned(info *types.Info, fd *ast.FuncDecl) (string, bool) {
	if fd.Body == nil || len(fd.Body.List) == 0 {
		return "", false
	}
	result, ok := fd.Body.List[0].(*ast.ReturnStmt)
	if !ok || len(result.Results) != 1 {
		return "", false
	}
	value := info.Types[result.Results[0]].Value
	if value == nil || value.Kind() != constant.String {
		return "", false
	}

	return constant.StringVal(value), true
}

func isList(t types.Type) bool { return typename.Is(t, "[]"+slack+"Action") }

// value is what lit gives the field called name, or nil. One without the names of its
// fields isn't read.
func value(lit *ast.CompositeLit, name string) ast.Expr {
	for _, element := range lit.Elts {
		if entry, ok := element.(*ast.KeyValueExpr); ok && entry.Key.(*ast.Ident).Name == name {
			return entry.Value
		}
	}

	return nil
}

// name is what Slack sends back for an action of type t (actionName,
// slack/action.go:416), or "" when it isn't known.
func (r *reader) name(t types.Type) string {
	if jobtype.Signature(t, naming) == "() string" {
		return r.names[jobtype.Method(t, naming).FullName()]
	}

	return strings.TrimPrefix(jobtype.Name(t), "*")
}

// use adds the action e, when its type has a name, and the name that Slack gets is known.
func (r *reader) use(e ast.Expr) {
	if e == nil {
		return
	}
	t := r.pass.TypesInfo.TypeOf(e)
	if types.IsInterface(t) || r.name(t) == "" {
		return
	}
	star, elem := "", t
	if pointer, ok := types.Unalias(t).(*types.Pointer); ok {
		star, elem = "&", pointer.Elem()
	}
	// A struct without a name of its own may have the ActionName of one that it embeds.
	named, ok := types.Unalias(elem).(*types.Named)
	if !ok {
		return
	}
	fix := "a value of that type"
	if _, ok := elem.Underlying().(*types.Struct); ok && named.Obj().Exported() {
		fix = star + jobtype.Text(elem) + "{}"
	}
	place := r.pass.Fset.Position(e.Pos())
	r.own.Used = append(r.own.Used, Used{
		Name:  r.name(t),
		Type:  jobtype.Text(elem),
		Fix:   fix,
		Place: fmt.Sprintf("%s/%s:%d", r.pass.Pkg.Path(), filepath.Base(place.Filename), place.Line),
		at:    e,
	})
}

// application reads the list of a laravel.Options. One without a list is an application
// that lists nothing only when it has routes: a command may have options of its own.
func (r *reader) application(lit *ast.CompositeLit) {
	if list := value(lit, field); list != nil {
		r.own.App, r.at = true, list
		r.add(list)
	} else if value(lit, "Routes") != nil {
		r.own.App, r.at = true, lit.Type
	}
}

// register reads a call of the method SlackActions of a *laravel.Registrar.
func (r *reader) register(call *ast.CallExpr) {
	fn := typeutil.StaticCallee(r.pass.TypesInfo, call)
	if fn == nil || fn.FullName() != "(*go.laravel.com.Registrar)."+field {
		return
	}
	if call.Ellipsis != token.NoPos {
		r.add(call.Args[0])
	} else {
		r.add(&ast.CompositeLit{Elts: call.Args})
	}
}

// add adds the actions of the list e.
func (r *reader) add(e ast.Expr) {
	names, ok := r.list(e)
	r.own.Listed = append(r.own.Listed, names...)
	r.own.Unknown = r.own.Unknown || !ok
	r.certain = append(r.certain, r.ignored(e)...)
}

// ignored gives a report for each action of the list e whose JobOptions the framework
// ignores: at the action, or at e when that is a variable. A click makes a value of the
// listed type, and asks that for a method JobOptions() queue.Options (slack/action.go:204,
// :384). Without one, the action has a single try, on the default queue.
func (r *reader) ignored(e ast.Expr) (reports Reports) {
	add := func(at ast.Expr, words string) {
		reports = append(reports, analysis.Diagnostic{Pos: at.Pos(), End: at.End(), Message: words})
	}
	lit, ok := ast.Unparen(e).(*ast.CompositeLit)
	if !ok {
		fact, _ := r.variable(e)
		for _, words := range fact.Ignored {
			add(e, words)
		}

		return reports
	}
	for _, element := range lit.Elts {
		if entry, ok := element.(*ast.KeyValueExpr); ok {
			element = entry.Value
		}
		if words := r.defaults(r.pass.TypesInfo.TypeOf(element)); words != "" {
			add(element, words)
		}
	}

	return reports
}

// defaults is the report on the JobOptions of t, a listed action, or "". A method with
// another signature is one that was meant for the framework when that has the
// framework's options, and the package doesn't call it for a purpose of its own.
func (r *reader) defaults(t types.Type) string {
	method := jobtype.Method(jobtype.Addressed(t), "JobOptions")
	if method == nil {
		return ""
	}
	signature := jobtype.Signature(jobtype.Addressed(t), "JobOptions")
	if !strings.Contains(signature, queueOptions) || signature != "() "+queueOptions && jobtype.Called(r.pass, method.Origin()) {
		return ""
	}
	cause, fix := optional.Options(r.pass, t, "action")
	if cause == "" {
		return ""
	}
	if pointer, ok := types.Unalias(t).(*types.Pointer); ok {
		t = pointer.Elem()
	}

	return jobtype.Because(jobtype.Text(t)+" runs with the default options, since "+cause, fix)
}

// list gives the names of the actions of the list e, and whether each is known.
func (r *reader) list(e ast.Expr) (names []string, ok bool) {
	e = ast.Unparen(e)
	if lit, ok := e.(*ast.CompositeLit); ok {
		for _, element := range lit.Elts {
			if entry, ok := element.(*ast.KeyValueExpr); ok {
				element = entry.Value
			}
			t := r.pass.TypesInfo.TypeOf(element)
			if types.IsInterface(t) || r.name(t) == "" {
				return names, false
			}
			names = append(names, r.name(t))
		}

		return names, true
	}
	if r.pass.TypesInfo.Types[e].IsNil() {
		return nil, true
	}
	fact, ok := r.variable(e)

	return fact.Names, ok
}

// changed reports whether the package changes the list v, or an action in it.
func (r *reader) changed(v *types.Var) bool {
	return slices.ContainsFunc(r.pass.Files, func(f *ast.File) bool {
		return variable.Changed(r.pass.TypesInfo, f, v) || variable.ChangedElement(r.pass.TypesInfo, f, v)
	})
}

// variable gives the fact of the variable e, and whether there is one. The package of the
// variable gives none when it changes the list, and this package may change it too.
func (r *reader) variable(e ast.Expr) (fact *ListFact, ok bool) {
	e = ast.Unparen(e)
	id, _ := e.(*ast.Ident)
	if selector, ok := e.(*ast.SelectorExpr); ok {
		id = selector.Sel
	}
	fact = new(ListFact)
	v, isVar := r.pass.TypesInfo.Uses[id].(*types.Var)

	return fact, isVar && !r.changed(v) && r.pass.ImportObjectFact(v, fact)
}

// reports gives a report for each action that none of all lists. An action that the
// package uses itself is reported there, and that of a package below at the list, once.
func (r *reader) reports(all []Package) (reports Reports) {
	listed := map[string]bool{}
	app := false
	for _, p := range all {
		if p.Unknown {
			return nil
		}
		app = app || p.App
		for _, name := range p.Listed {
			listed[name] = true
		}
	}
	add := func(at ast.Expr, where string, used Used) {
		// A menu has an action of one type in each option.
		listed[used.Name] = true
		words := fmt.Sprintf("a click on %s does nothing, since the application doesn't list %s", where, used.Type)
		// The options of a package that this one imports may not be able to import the action.
		if r.at != nil {
			words += fmt.Sprintf(": add %s to laravel.Options.%s", used.Fix, field)
		}
		reports = append(reports, analysis.Diagnostic{Pos: at.Pos(), End: at.End(), Message: words})
	}
	for _, p := range all {
		for _, used := range p.Used {
			switch {
			case listed[used.Name] || !app:
			case p.Path == r.own.Path:
				add(used.at, "this button or menu", used)
			case r.at != nil:
				add(r.at, "the button or menu of "+used.Place, used)
			}
		}
	}

	return reports
}
