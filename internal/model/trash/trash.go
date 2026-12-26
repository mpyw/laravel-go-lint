// Package trash reports the models with a deleted_at column that a program deletes with
// go.laravel.com/model, when nothing in the program sets that column. Line numbers are
// those of go.laravel.com v0.5.0.
//
// Laravel for PHP has soft deletes: a model that uses them sets deleted_at when it is
// deleted. Laravel Go only makes the column (SoftDeletes, db/schema_blueprint.go:432).
// Delete, Destroy, and the Delete of a query remove the rows (model/write.go:437, :568,
// model/query.go:852), and the framework says nothing.
//
// A program that sets deleted_at itself has soft deletes of its own, and knows what it
// removes. The code that sets it may be in any package, so what each deletes and sets is a
// fact, and the report is in the program, package main, which has all the others below it.
// The package with the laravel.Options isn't enough: main may give the application more.
// Another program of the same module may still set the column.
package trash

import (
	"fmt"
	"go/ast"
	"go/constant"
	"go/token"
	"go/types"
	"path/filepath"
	"reflect"
	"regexp"
	"slices"
	"strings"

	"golang.org/x/tools/go/analysis"
	"golang.org/x/tools/go/analysis/passes/inspect"
	"golang.org/x/tools/go/ast/inspector"
	"golang.org/x/tools/go/types/typeutil"

	"github.com/mpyw/laravel-go-lint/internal/hint"
	"github.com/mpyw/laravel-go-lint/internal/model/schema"
	"github.com/mpyw/laravel-go-lint/internal/program"
	"github.com/mpyw/laravel-go-lint/internal/testfile"
	"github.com/mpyw/laravel-go-lint/internal/typename"
)

const (
	framework = "go.laravel.com"
	column    = "deleted_at"
	field     = "DeletedAt"

	words = "%s%s removes the rows of %s for good, since Laravel Go has no soft deletes, and nothing in the application sets deleted_at"
)

// A Fact is what a package, and all those that it imports, delete, and whether one of them
// sets deleted_at. A driver gives a package only the facts of its direct imports, so each
// has the rest too.
type Fact struct {
	Sets    bool
	Deletes []Delete
	// Application is whether one of them makes one, with a laravel.Options.
	Application bool
}

// AFact marks Fact as an analysis fact.
func (*Fact) AFact() {}

// A Delete is a call that removes the rows of a model with a deleted_at column.
type Delete struct {
	// Package is the path of the package that has the call.
	Package string
	// By is what removes the rows, Model the model's type, and Place the call's package,
	// file, and line, on any machine.
	By, Model, Place string
	at               analysis.Range
}

// Reports are the reports on a package.
type Reports []analysis.Diagnostic

// Analyzer records the Fact of each package, and gives its Reports.
var Analyzer = &analysis.Analyzer{
	Name:       "laraveltrash",
	Doc:        "find the models with a deleted_at column that packages delete, and the packages that set the column",
	Requires:   []*analysis.Analyzer{inspect.Analyzer},
	Run:        func(pass *analysis.Pass) (any, error) { return check(pass), nil },
	FactTypes:  []analysis.Fact{new(Fact)},
	ResultType: reflect.TypeFor[Reports](),
}

// Run reports each model of an application that is deleted for good.
func Run(pass *analysis.Pass) {
	for _, d := range pass.ResultOf[Analyzer].(Reports) {
		pass.Report(d)
	}
}

func check(pass *analysis.Pass) (reports Reports) {
	if path := pass.Pkg.Path(); path == framework || strings.HasPrefix(path, framework+"/") {
		return nil
	}
	var fact Fact
	seen := map[string]bool{}
	for _, f := range program.Facts(pass) {
		imported := f.Fact.(*Fact)
		fact.Sets = fact.Sets || imported.Sets
		fact.Application = fact.Application || imported.Application
		for _, d := range imported.Deletes {
			if !seen[d.Place] {
				seen[d.Place] = true
				fact.Deletes = append(fact.Deletes, d)
			}
		}
	}
	slices.SortFunc(fact.Deletes, func(a, b Delete) int { return strings.Compare(a.Place, b.Place) })
	own, sets, application := read(pass)
	fact.Sets = fact.Sets || sets
	fact.Application = fact.Application || application
	below := fact.Deletes
	fact.Deletes = slices.Concat(below, own)
	if fact.Sets {
		// The deletes have no report any more.
		fact.Deletes = nil
	}
	if fact.Sets || fact.Application || len(fact.Deletes) > 0 {
		pass.ExportPackageFact(&fact)
	}
	program := programOf(pass.Pkg)
	if fact.Sets || !fact.Application || program == nil {
		return nil
	}
	report := func(at analysis.Range, by, place, model string) {
		reports = append(reports, analysis.Diagnostic{Pos: at.Pos(), End: at.End(), Message: fmt.Sprintf(words, by, place, model)})
	}
	start := &ast.Ident{NamePos: program.Pos(), Name: program.Name()}
	for _, d := range own {
		report(d.at, d.By, "", d.Model)
	}
	for i, d := range below {
		same := func(other Delete) bool { return other.By == d.By && other.Model == d.Model }
		if !hint.Ours(pass, types.NewPackage(d.Package, "")) || slices.ContainsFunc(below[:i], same) {
			continue
		}
		place := " at " + d.Place
		for _, other := range below[i+1:] {
			if same(other) {
				place += ", " + other.Place
			}
		}
		report(start, d.By, place, d.Model)
	}

	return reports
}

// programOf gives the main function of a program, or nil for any other package. The one that
// go test writes, whose path ends in .test, is no program of the user's.
func programOf(pkg *types.Package) types.Object {
	if pkg.Name() != "main" || strings.HasSuffix(pkg.Path(), ".test") {
		return nil
	}

	return pkg.Scope().Lookup("main")
}

// read finds the deletes of a package, whether it sets deleted_at, and whether it has a
// literal of laravel.Options that isn't empty. It reads no test.
func read(pass *analysis.Pass) (deletes []Delete, sets, application bool) {
	in := pass.ResultOf[inspect.Analyzer].(*inspector.Inspector)
	tests := testfile.Of(pass)
	in.WithStack([]ast.Node{(*ast.BasicLit)(nil), (*ast.Ident)(nil), (*ast.CallExpr)(nil), (*ast.CompositeLit)(nil)}, func(n ast.Node, push bool, stack []ast.Node) bool {
		if !push || tests.Has(n.Pos()) {
			return false
		}
		switch n := n.(type) {
		case *ast.BasicLit:
			sets = sets || n.Kind == token.STRING && strings.Contains(n.Value, column) && setsText(pass.TypesInfo, n, stack)
		case *ast.Ident:
			sets = sets || n.Name == field && setsField(pass.TypesInfo, stack)
		case *ast.CompositeLit:
			application = application || len(n.Elts) > 0 && nameOf(pass.TypesInfo.TypeOf(n)) == framework+".Options"
			sets = sets || setsPlace(pass.TypesInfo, n)
		case *ast.CallExpr:
			by, model := deleted(pass.TypesInfo, n)
			if model == nil || !kept(model) || meant(pass, stack) {
				return true
			}
			place := pass.Fset.Position(n.Pos())
			deletes = append(deletes, Delete{
				Package: pass.Pkg.Path(),
				By:      by,
				Model:   schema.TypeString(model),
				Place:   fmt.Sprintf("%s/%s:%d", pass.Pkg.Path(), filepath.Base(place.Filename), place.Line),
				at:      n,
			})
		}

		return true
	})

	return deletes, sets, application
}

// nameOf is the name of a type with its package's path, or "" for one without a name.
func nameOf(t types.Type) string {
	named, ok := types.Unalias(t).(*types.Named)
	if !ok {
		return ""
	}

	return named.Obj().Pkg().Path() + "." + named.Obj().Name()
}

// deleted gives the model whose rows call removes, and what removes them, or nil.
func deleted(info *types.Info, call *ast.CallExpr) (by string, model *types.Named) {
	fn := typeutil.StaticCallee(info, call)
	if fn == nil {
		return "", nil
	}
	var t types.Type
	switch typename.Function(fn.Origin()) {
	case framework + "/model.Delete", framework + "/model.Destroy":
		by, t = "model."+fn.Name(), instance(info, call.Fun)
	case "(*" + framework + "/model.Builder[T]).Delete":
		// The callee is the generic method. The one that the call selects has the model.
		selector := ast.Unparen(call.Fun).(*ast.SelectorExpr)
		method := info.Selections[selector].Obj().(*types.Func)
		receiver := method.Signature().Recv().Type().(*types.Pointer).Elem().(*types.Named)
		by, t = "the Delete method of model.Builder", receiver.TypeArgs().At(0)
	default:
		return "", nil
	}
	model, _ = types.Unalias(t).(*types.Named)

	return by, model
}

// instance is the first type argument of the generic function that e names.
func instance(info *types.Info, e ast.Expr) (t types.Type) {
	ast.Inspect(e, func(n ast.Node) bool {
		if id, ok := n.(*ast.Ident); ok && t == nil {
			if instance, ok := info.Instances[id]; ok {
				t = instance.TypeArgs.At(0)
			}
		}

		return t == nil
	})

	return t
}

// kept reports whether a model has a field DeletedAt for its deleted_at column, and no
// hook that may keep a copy of what is deleted.
func kept(model *types.Named) bool {
	if _, ok := model.Underlying().(*types.Struct); !ok {
		return false
	}
	if hook, _, _ := types.LookupFieldOrMethod(model, true, nil, "Deleting"); hook != nil {
		return false
	}
	columns, _ := schema.ColumnFields(model)

	return slices.ContainsFunc(columns, func(c schema.ColumnField) bool { return c.Column == column && c.Field.Name() == field })
}

// forGood matches the names of code that removes rows on purpose.
var forGood = regexp.MustCompile(`(?i)force|purge|prune|permanent|forever|hard|expired`)

// meant reports whether the declaration around a delete reads deleted_at, or has a name,
// or a receiver with one, that says that the rows are to go.
func meant(pass *analysis.Pass, stack []ast.Node) bool {
	decl := stack[1]
	if function, ok := decl.(*ast.FuncDecl); ok {
		name := function.Name.Name
		if function.Recv != nil {
			name += types.ExprString(function.Recv.List[0].Type)
		}
		if forGood.MatchString(name) {
			return true
		}
	}
	found := false
	ast.Inspect(decl, func(n ast.Node) bool {
		switch n := n.(type) {
		case *ast.BasicLit:
			found = found || strings.Contains(n.Value, column)
		case *ast.Ident:
			found = found || n.Name == field
		}

		return !found
	})

	return found
}

// setting matches a text of SQL that may set the column.
var setting = regexp.MustCompile(`(?i)\b(set|insert|into|merge|copy|trigger)\b|deleted_at\W{0,2}\s*=`)

// writers are the functions of the framework that write a column whose name they are given.
var writers = []string{"Increment", "Decrement", "Upsert", "InsertUsing"}

// setsText reports whether a text that holds deleted_at, the last node of stack, may set
// the column. It doesn't when it is SQL that only reads, a tag, a name that is compared, a
// key for the field's own value, as in the JSON of a model, or what a function of the
// framework reads.
func setsText(info *types.Info, literal *ast.BasicLit, stack []ast.Node) bool {
	// A tag has no value.
	value := info.Types[literal].Value
	if value == nil {
		return false
	}
	text := constant.StringVal(value)
	switch parent := stack[len(stack)-2].(type) {
	case *ast.BinaryExpr:
		if parent.Op == token.EQL || parent.Op == token.NEQ {
			return false
		}
	case *ast.CaseClause:
		return false
	case *ast.KeyValueExpr:
		if parent.Key == literal && isField(parent.Value) && nameOf(info.TypeOf(stack[len(stack)-3].(ast.Expr))) != framework+"/db.Values" {
			return false
		}
	case *ast.CallExpr:
		fn := typeutil.StaticCallee(info, parent)
		if fn != nil && fn.Pkg() != nil && strings.HasPrefix(fn.Pkg().Path()+"/", framework+"/") && !slices.Contains(writers, fn.Name()) {
			return setting.MatchString(text)
		}
	}

	return !strings.Contains(text, " ") || setting.MatchString(text)
}

func isField(e ast.Expr) bool {
	selector, ok := ast.Unparen(e).(*ast.SelectorExpr)

	return ok && selector.Sel.Name == field
}

// setsField reports whether the use of a field DeletedAt, the last node of stack, may set
// it: an assignment, its address, which a method such as Scan takes too, or a value for it
// in a literal.
func setsField(info *types.Info, stack []ast.Node) bool {
	at := len(stack) - 2
	for isPart(stack[at]) {
		if selector, ok := stack[at].(*ast.SelectorExpr); ok && takesAddress(info, selector) {
			return true
		}
		at--
	}
	switch n := stack[at].(type) {
	case *ast.AssignStmt:
		return slices.ContainsFunc(n.Lhs, func(e ast.Expr) bool { return e == stack[at+1] })
	case *ast.UnaryExpr:
		return n.Op == token.AND
	case *ast.KeyValueExpr:
		return n.Key == stack[at+1] && !isField(n.Value) && !info.Types[n.Value].IsNil()
	}

	return false
}

// takesAddress reports whether a selector is of a method that takes a pointer to its
// receiver.
func takesAddress(info *types.Info, selector *ast.SelectorExpr) bool {
	method, ok := info.Uses[selector.Sel].(*types.Func)
	if !ok {
		return false
	}
	_, pointer := types.Unalias(method.Signature().Recv().Type()).(*types.Pointer)

	return pointer
}

// setsPlace reports whether a literal gives a value to a field DeletedAt by its place, with
// no name.
func setsPlace(info *types.Info, literal *ast.CompositeLit) bool {
	fields, ok := info.TypeOf(literal).Underlying().(*types.Struct)
	if !ok || len(literal.Elts) == 0 {
		return false
	}
	if _, named := literal.Elts[0].(*ast.KeyValueExpr); named {
		return false
	}
	for f := range fields.Fields() {
		if f.Name() == field {
			return true
		}
	}

	return false
}

// isPart reports whether n is a field of a value, or what a pointer points to.
func isPart(n ast.Node) bool {
	switch n.(type) {
	case *ast.SelectorExpr, *ast.StarExpr:
		return true
	}

	return false
}
