package calls

import (
	"fmt"
	"go/ast"
	"go/types"
	"maps"
	"reflect"
	"slices"
	"strings"
	"testing"

	"github.com/mpyw/laravel-go-lint/internal/framework"
)

// A modelFunc is an exported function of the model package, or an exported
// method of one of its exported types.
type modelFunc struct {
	// key is the function's name, or the method's as in Builder.Where.
	key  string
	recv string
	fn   *types.Func
}

func modelFuncs(t *testing.T) []modelFunc {
	t.Helper()
	scope := framework.Model(t).Types.Scope()
	var out []modelFunc
	for _, n := range scope.Names() {
		switch o := scope.Lookup(n).(type) {
		case *types.Func:
			if o.Exported() {
				out = append(out, modelFunc{key: o.Name(), fn: o})
			}
		case *types.TypeName:
			named, ok := o.Type().(*types.Named)
			if !ok || !o.Exported() {
				continue
			}
			for m := range named.Methods() {
				if m.Exported() {
					out = append(out, modelFunc{key: o.Name() + "." + m.Name(), recv: o.Name(), fn: m})
				}
			}
		}
	}

	return out
}

// tableSpec returns the spec that f has in the table for its receiver, and
// the table's name, or nil.
func tableSpec(f modelFunc) (*Spec, string) {
	var table map[string]Spec
	var name string
	switch f.recv {
	case "":
		table, name = functions, "functions"
	case "Builder":
		table, name = builder, "builder"
	case "UniqueRule", "ExistsRule":
		table, name = rule, "rule"
	default:
		return nil, ""
	}
	if spec, ok := table[f.fn.Name()]; ok {
		return &spec, name
	}

	return nil, name
}

// paramShape returns the Shape that the i-th parameter of sig holds its
// strings in, or false for a parameter that holds none.
func paramShape(sig *types.Signature, i int) (Shape, bool) {
	params := sig.Params()
	if i < 0 || i >= params.Len() {
		return 0, false
	}
	t := params.At(i).Type()
	if sig.Variadic() && i == params.Len()-1 {
		if isString(t.(*types.Slice).Elem()) {
			return Variadic, true
		}
		return 0, false
	}
	switch {
	case isString(t):
		return One, true
	case isStringSlice(t):
		return List, true
	case isDB(t, "Values"):
		return Keys, true
	case isDB(t, "FullText"):
		return FullText, true
	}

	return 0, false
}

func isString(t types.Type) bool {
	return types.Identical(t, types.Typ[types.String])
}

func isStringSlice(t types.Type) bool {
	s, ok := t.(*types.Slice)
	return ok && isString(s.Elem())
}

func isDB(t types.Type, name string) bool {
	n, ok := types.Unalias(t).(*types.Named)
	return ok && n.Obj().Name() == name && n.Obj().Pkg() != nil && n.Obj().Pkg().Path() == "go.laravel.com/db"
}

func isAny(t types.Type) bool {
	i, ok := t.Underlying().(*types.Interface)
	return ok && i.Empty()
}

var shapeNames = map[Shape]string{One: "string", Variadic: "...string", List: "[]string", Keys: "db.Values", FullText: "db.FullText", Last: "...string"}

// paramNames are the names the framework gives a parameter of each role.
var paramNames = map[Role][]string{
	RelationName:    {"relation", "relations", "name"},
	RelationPath:    {"relation", "relations"},
	Column:          {"column", "columns", "first", "second", "search"},
	WhereColumn:     {"column", "attributes"},
	Field:           {"column", "unique", "update"},
	WriteColumn:     {"column", "values"},
	CreateColumn:    {"values"},
	RelatedColumn:   {"column"},
	AggregateColumn: {"column"},
	CountOperator:   {"operator"},
}

// checkSpec returns the ways spec doesn't fit sig: an argument that isn't
// a parameter, or is one of another type or name than its Shape and Role
// say, and an index of an operator, a value, or a parent that isn't a
// parameter of the type the checks read.
func checkSpec(sig *types.Signature, spec *Spec) []string {
	var problems []string
	params := sig.Params()
	param := func(i int) string {
		if i < params.Len() {
			return params.At(i).Name()
		}
		return ""
	}
	seen := map[int]bool{}
	for _, a := range spec.Args {
		if seen[a.Index] {
			problems = append(problems, fmt.Sprintf("parameter %d has two Args", a.Index))
		}
		seen[a.Index] = true
		shape, ok := paramShape(sig, a.Index)
		if shape == Variadic && a.Shape == Last {
			// A Last is a ...string whose strings the framework counts.
			shape = Last
		}
		switch {
		case a.Index >= params.Len():
			problems = append(problems, fmt.Sprintf("Arg %d isn't a parameter", a.Index))
			continue
		case !ok || shape != a.Shape:
			problems = append(problems, fmt.Sprintf("Arg %d is %s, but parameter %s is a %s", a.Index, shapeNames[a.Shape], param(a.Index), params.At(a.Index).Type()))
		}
		if !slices.Contains(paramNames[a.Role], param(a.Index)) {
			problems = append(problems, fmt.Sprintf("Arg %d's parameter is named %s, but its role takes one named %s", a.Index, param(a.Index), strings.Join(paramNames[a.Role], " or ")))
		}
	}
	if spec.Operator != 0 {
		if shape, ok := paramShape(sig, spec.Operator); !ok || shape != One || param(spec.Operator) != "operator" {
			problems = append(problems, fmt.Sprintf("Operator %d isn't a string parameter named operator", spec.Operator))
		}
	}
	for _, at := range []struct {
		field string
		index int
		name  string
	}{{"Value", spec.Value, "value"}, {"NilValue", spec.NilValue, "value"}, {"Parent", spec.ParentIndex(), "parent"}} {
		if at.index == 0 && at.field != "Parent" || at.index < 0 {
			continue
		}
		if at.index >= params.Len() || !isAny(params.At(at.index).Type()) || param(at.index) != at.name {
			problems = append(problems, fmt.Sprintf("%s %d isn't a parameter of type any named %s", at.field, at.index, at.name))
		}
	}

	return problems
}

// D1 and D3: every spec in the tables is of a function or method the
// framework has, and each index it holds is a parameter of the type and
// name its role and shape need. The lookup goes through specOf, as Of's
// does.
func TestSpecsFitTheFrameworksSignatures(t *testing.T) {
	found := map[string]map[string]bool{"functions": {}, "builder": {}, "rule": {}}
	for _, f := range modelFuncs(t) {
		want, table := tableSpec(f)
		if got := specOf(f.fn); !reflect.DeepEqual(got, want) {
			t.Errorf("specOf(%s) = %v, but its table holds %v", f.key, got, want)
		}
		if want == nil {
			continue
		}
		found[table][f.fn.Name()] = true
		for _, p := range checkSpec(f.fn.Signature(), want) {
			t.Errorf("%s: %s", f.key, p)
		}
	}
	for name, table := range map[string]map[string]Spec{"functions": functions, "builder": builder, "rule": rule} {
		for key := range table {
			if !found[name][key] {
				t.Errorf("%s[%q] is a spec of no function of the framework", name, key)
			}
		}
	}
}

// unchecked are the parameters named like a column or a relationship that
// have no Arg, and why the framework doesn't check them.
var unchecked = map[string]string{
	"Builder.Having.column":          "Having passes it to db.Query as it is, since a HAVING names an aggregate's alias as often as a column",
	"Builder.OrHaving.column":        "OrHaving passes it to db.Query as it is, as Having does",
	"RouteKey.column":                "RouteKey returns an error for a column the model lacks, and doesn't panic",
	"Updated.Changed.column":         "Changed looks the column up among the update's changes, and checks nothing",
	"UpdateJoinRow.values":           "UpdateJoinRow writes the values to the join table as they are, and the database checks their columns",
	"Builder.WhereContainsIf.column": "WhereContainsIf checks the column only when its condition, known at run time, is true",
	"Builder.WhereEqIf.column":       "WhereEqIf checks the column only when its condition, known at run time, is true",
	"FindMorph.name":                 "FindMorph's name is a morph type that laravel.Options.Morphs lists, which the analyzer can't see",
}

// nameParams are the parameter names that may hold a column or a
// relationship.
var nameParams = []string{"column", "columns", "relation", "relations", "name", "first", "second", "unique", "update", "attributes", "values", "search"}

// Every parameter of the framework that holds strings, under a name that
// says it is a column or a relationship, either has an Arg in its
// function's spec or is listed in unchecked with the reason. This finds a
// function the tables miss.
func TestEveryNameParameterHasASpec(t *testing.T) {
	listed := map[string]bool{}
	for _, f := range modelFuncs(t) {
		spec, _ := tableSpec(f)
		sig := f.fn.Signature()
		for i := range sig.Params().Len() {
			name := sig.Params().At(i).Name()
			if _, ok := paramShape(sig, i); !ok || !slices.Contains(nameParams, name) {
				continue
			}
			key := f.key + "." + name
			hasArg := spec != nil && slices.ContainsFunc(spec.Args, func(a Arg) bool { return a.Index == i })
			_, isUnchecked := unchecked[key]
			switch {
			case hasArg && isUnchecked:
				t.Errorf("%s has an Arg, so it isn't unchecked", key)
			case !hasArg && !isUnchecked:
				t.Errorf("%s (parameter %d) has no Arg: add one to the table, or list it in unchecked with the reason", key, i)
			}
			listed[key] = true
		}
	}
	for key := range unchecked {
		if !listed[key] {
			t.Errorf("unchecked lists %s, which isn't a parameter of the framework named like a column or a relationship", key)
		}
	}
}

// allSpecs returns every spec of the tables, by a name for messages.
func allSpecs() map[string]Spec {
	out := map[string]Spec{}
	for name, table := range map[string]map[string]Spec{"functions": functions, "builder": builder, "rule": rule} {
		for key, spec := range table {
			out[name+"["+key+"]"] = spec
		}
	}

	return out
}

// D9: a Parent index belongs to a function that wants a parent
// relationship, and an Operator index follows the WhereColumn or the
// RelatedColumn it compares, in place of the operator a Compares gives.
func TestParentAndOperatorFitTheirSpecs(t *testing.T) {
	for name, spec := range allSpecs() {
		if spec.Parent && spec.Want != Parent {
			t.Errorf("%s has a Parent index, but wants %d, not Parent", name, spec.Want)
		}
		if spec.Operator != 0 {
			if !slices.ContainsFunc(spec.Args, func(a Arg) bool {
				return a.Index == spec.Operator-1 && (a.Role == WhereColumn || a.Role == RelatedColumn)
			}) {
				t.Errorf("%s has Operator %d, which follows no WhereColumn or RelatedColumn", name, spec.Operator)
			}
			if spec.Compares != "" {
				t.Errorf("%s has both an Operator and Compares", name)
			}
		}
		if spec.NilValue != 0 && !slices.ContainsFunc(spec.Args, func(a Arg) bool { return a.Role == WhereColumn }) {
			t.Errorf("%s has a NilValue, but no WhereColumn", name)
		}
	}
}

// D10: a column of the related model is read through the call's one
// relationship, and an aggregate's column exactly for the aggregates that
// have one.
func TestRelatedColumnsHaveOneRelationship(t *testing.T) {
	withColumn := []string{"sum", "avg", "min", "max"}
	for name, spec := range allSpecs() {
		var relations []Arg
		related, aggregate := false, false
		for _, a := range spec.Args {
			switch a.Role {
			case RelationName, RelationPath:
				relations = append(relations, a)
			case RelatedColumn:
				related = true
			case AggregateColumn:
				aggregate = true
			}
		}
		if (related || aggregate) && (len(relations) != 1 || relations[0].Shape != One) {
			t.Errorf("%s reads a related model's column, but has relation Args %v, not one string", name, relations)
		}
		// OrderBySum and the like need no field, so their Aggregate is "".
		orders := slices.ContainsFunc(withColumn, func(fn string) bool {
			method := "builder[OrderBy" + strings.ToUpper(fn[:1]) + fn[1:]

			return name == method+"]" || name == method+"Desc]"
		})
		if aggregate != (orders || slices.Contains(withColumn, spec.Aggregate)) {
			t.Errorf("%s has an AggregateColumn %v, but its Aggregate is %q", name, aggregate, spec.Aggregate)
		}
	}
}

// D12: only the methods of Builder, UniqueRule, and ExistsRule have specs,
// and each method spec is of a method that one of them has.
func TestMethodSpecsAreOfBuilderAndRules(t *testing.T) {
	for _, f := range modelFuncs(t) {
		if f.recv == "" || f.recv == "Builder" || f.recv == "UniqueRule" || f.recv == "ExistsRule" {
			continue
		}
		if spec := specOf(f.fn); spec != nil {
			t.Errorf("%s has a spec, but only Builder's, UniqueRule's, and ExistsRule's methods may", f.key)
		}
	}
	has := map[string][]string{}
	for _, f := range modelFuncs(t) {
		if f.recv != "" {
			has[f.fn.Name()] = append(has[f.fn.Name()], f.recv)
		}
	}
	for key := range builder {
		if !slices.Contains(has[key], "Builder") {
			t.Errorf("builder[%q] isn't a method of Builder", key)
		}
	}
	for key := range rule {
		if !slices.Contains(has[key], "UniqueRule") && !slices.Contains(has[key], "ExistsRule") {
			t.Errorf("rule[%q] isn't a method of UniqueRule or ExistsRule", key)
		}
	}
}

// D13: the strings that the framework counts have the name its messages
// give the call, and only a column has a default.
func TestLastArgsHaveACaller(t *testing.T) {
	for name, spec := range allSpecs() {
		last := false
		for _, a := range spec.Args {
			if a.Shape != Last {
				continue
			}
			last = true
			if spec.Caller == "" {
				t.Errorf("%s counts its strings, but has no Caller", name)
			}
			if (spec.Default != "") != (a.Role == Column) {
				t.Errorf("%s has a Last %v with Default %q: only a column has one", name, a.Role, spec.Default)
			}
		}
		if !last && (spec.Caller != "" || spec.Default != "") {
			t.Errorf("%s has a Caller or a Default, but counts no strings", name)
		}
	}
}

// modelCalls are what a factory method calls: hooks.FactoryRelation, as
// factory.<method> with the method it is given, and the model functions
// given the relationship it returns, at the call or in a function that the
// method passes to its child method, which Create runs.
type modelCalls struct {
	now, atCreate []string
}

// factoryCalls reads the calls of the method of Factory called name from
// its body. It follows a call of another method of the receiver, as
// HasOne's of has, with the hooks constants it passes for the callee's
// parameters, and takes an if on such a parameter, as has's
// method == hooks.HasWith, only when it holds.
func factoryCalls(t *testing.T, methods map[string]*ast.FuncDecl, name string, consts map[string]string) modelCalls {
	t.Helper()
	decl := methods[name]
	recv := decl.Recv.List[0].Names[0].Name
	var out modelCalls
	isRelation := func(a ast.Expr) bool {
		switch a := a.(type) {
		case *ast.Ident:
			return a.Name == "relation"
		case *ast.SelectorExpr:
			return a.Sel.Name == "relation"
		}
		return false
	}
	hook := func(e ast.Expr) string {
		switch e := e.(type) {
		case *ast.SelectorExpr:
			if x, ok := e.X.(*ast.Ident); ok && x.Name == "hooks" {
				return e.Sel.Name
			}
		case *ast.Ident:
			return consts[e.Name]
		}
		return ""
	}
	var visit func(n ast.Node, atCreate bool)
	visit = func(n ast.Node, atCreate bool) {
		ast.Inspect(n, func(n ast.Node) bool {
			switch n := n.(type) {
			case *ast.FuncLit:
				// A function literal runs only where it is passed, which
				// is the child method's create for AttachTo and AttachWith.
				return false
			case *ast.IfStmt:
				if b, ok := n.Cond.(*ast.BinaryExpr); ok && b.Op.String() == "==" && hook(b.X) != "" && hook(b.Y) != "" {
					if hook(b.X) == hook(b.Y) {
						visit(n.Body, atCreate)
					}
					return false
				}
			case *ast.CallExpr:
				sel, ok := n.Fun.(*ast.SelectorExpr)
				if !ok {
					return true
				}
				x, _ := sel.X.(*ast.Ident)
				switch {
				case x != nil && x.Name == "hooks" && sel.Sel.Name == "FactoryRelation":
					out.now = append(out.now, "factory."+hook(n.Args[2]))
				case x != nil && x.Name == "model":
					if slices.ContainsFunc(n.Args, isRelation) {
						if atCreate {
							out.atCreate = append(out.atCreate, sel.Sel.Name)
						} else {
							out.now = append(out.now, sel.Sel.Name)
						}
					}
				case x != nil && x.Name == recv && sel.Sel.Name == "child":
					for _, a := range n.Args {
						if lit, ok := a.(*ast.FuncLit); ok {
							visit(lit.Body, true)
						}
					}
				case x != nil && x.Name == recv && methods[sel.Sel.Name] != nil:
					callee := methods[sel.Sel.Name]
					passed := map[string]string{}
					i := 0
					for _, field := range callee.Type.Params.List {
						for _, p := range field.Names {
							if i < len(n.Args) && hook(n.Args[i]) != "" {
								passed[p.Name] = hook(n.Args[i])
							}
							i++
						}
					}
					inner := factoryCalls(t, methods, sel.Sel.Name, passed)
					out.now = append(out.now, inner.now...)
					out.atCreate = append(out.atCreate, inner.atCreate...)
				}
			}
			return true
		})
	}
	visit(decl.Body, false)

	return out
}

// nameParam returns the index of the parameter of sig that holds a
// relationship name, a relation string or a name ...string, with its
// Shape, or -1.
func nameParam(sig *types.Signature) (int, Shape) {
	params := sig.Params()
	for i := range params.Len() {
		switch p := params.At(i); {
		case p.Name() == "relation" && isString(p.Type()):
			return i, One
		case p.Name() == "name" && sig.Variadic() && i == params.Len()-1:
			return i, Last
		}
	}

	return -1, 0
}

// The factory table holds each method of Factory that takes a
// relationship name or finds a relationship, and no other: its name is the
// method's name parameter, and it lists what the method calls in order,
// at the call and when Create runs. Its name finds the method, as Of finds
// Recycle, since no other function or method of the package has one of
// their names.
func TestFactoryRowsAreTheFrameworksCalls(t *testing.T) {
	pkg := framework.Factory(t)
	methods := map[string]*ast.FuncDecl{}
	for _, f := range pkg.Syntax {
		for _, d := range f.Decls {
			if fn, ok := d.(*ast.FuncDecl); ok && fn.Recv != nil {
				methods[fn.Name.Name] = fn
			}
		}
	}
	found := func(name string) bool {
		_, ok := factory[name]
		return ok || name == "Recycle"
	}
	scope := pkg.Types.Scope()
	for _, n := range scope.Names() {
		if found(n) {
			t.Errorf("the factory package declares %s, which has a row's name", n)
		}
		named, ok := scope.Lookup(n).(*types.TypeName)
		if !ok || n == "Factory" {
			continue
		}
		if nt, ok := named.Type().(*types.Named); ok {
			for m := range nt.Methods() {
				if found(m.Name()) {
					t.Errorf("%s has a method %s, which has a row's name", n, m.Name())
				}
			}
		}
	}
	factoryType := scope.Lookup("Factory").Type().(*types.Named)
	for m := range factoryType.Methods() {
		if !m.Exported() {
			continue
		}
		got := factoryCalls(t, methods, m.Name(), nil)
		row, inTable := factory[m.Name()]
		index, shape := nameParam(m.Signature())
		switch {
		case !inTable && (index >= 0 || slices.ContainsFunc(got.now, func(c string) bool { return strings.HasPrefix(c, "factory.") })):
			t.Errorf("Factory.%s takes a relationship name or finds one, but has no row", m.Name())
			continue
		case !inTable:
			continue
		case index < 0 && row.name.Role != 0:
			t.Errorf("factory[%q] has a name, but the method takes none", m.Name())
		case index >= 0 && (row.name != Arg{index, RelationName, shape}):
			t.Errorf("factory[%q] has name %v, but the method's is parameter %d, a %s", m.Name(), row.name, index, shapeNames[shape])
		}
		if !slices.Equal(got.now, row.calls) || !slices.Equal(got.atCreate, row.atCreate) {
			t.Errorf("Factory.%s calls %v at the call and %v at Create, but its row says %v and %v", m.Name(), got.now, got.atCreate, row.calls, row.atCreate)
		}
	}
	for key := range factory {
		if obj, _, _ := types.LookupFieldOrMethod(types.NewPointer(factoryType), false, pkg.Types, key); obj == nil {
			t.Errorf("factory[%q] isn't a method of Factory", key)
		}
	}
}

// A factory row's model function checks one relationship name and nothing
// else, so the spec it gets with the method's name makes every check the
// model function makes. A row of relationOf is the framework's
// hooks.FactoryRelation, which names the method in its messages.
func TestFactoryCallsCheckOnlyTheName(t *testing.T) {
	for key, row := range factory {
		for _, fn := range append(slices.Clone(row.calls), row.atCreate...) {
			if spec, ok := relationOf[fn]; ok {
				if spec.Caller != fn || len(spec.Args) != 0 {
					t.Errorf("relationOf[%q] = %+v: its Caller is its name, and the method gives the name", fn, spec)
				}
				continue
			}
			spec, ok := functions[fn]
			if !ok {
				t.Errorf("factory[%q] calls %s, which has no row in functions or relationOf", key, fn)
				continue
			}
			if len(spec.Args) != 1 || spec.Args[0].Role != RelationName {
				t.Errorf("functions[%q] has Args %v, not one relationship name", fn, spec.Args)
			}
			if spec.Parent || spec.Operator != 0 || spec.Value != 0 || spec.NilValue != 0 || spec.Compares != "" || spec.Aggregate != "" || spec.Adds {
				t.Errorf("functions[%q] checks an argument besides the name: %+v", fn, spec)
			}
			via := viaFactory(fn, row.name)
			want := spec
			want.Args = []Arg{row.name}
			if row.name.Role == 0 {
				// Attach gives AttachTo the relationship it inferred.
				want.Args = nil
			}
			if !slices.Equal(via.Args, want.Args) || via.Want != want.Want || via.Related != want.Related {
				t.Errorf("viaFactory(%q) = %+v, want %+v", fn, *via, want)
			}
		}
	}
	for fn := range relationOf {
		used := false
		for _, row := range factory {
			used = used || slices.Contains(row.calls, fn)
		}
		if !used {
			t.Errorf("relationOf[%q] is called by no factory method", fn)
		}
	}
}

// TestLoginIsTheFrameworksWhere holds login to the source of
// ModelUsers.FindForLogin, whose first call is the WhereEq that login
// describes, and holds Username to be read there only, so that a value
// whose FindForLogin never runs never panics for it.
func TestLoginIsTheFrameworksWhere(t *testing.T) {
	reads := map[string]string{}
	for _, f := range framework.Auth(t).Syntax {
		for _, decl := range f.Decls {
			fd, ok := decl.(*ast.FuncDecl)
			if !ok || fd.Recv == nil || types.ExprString(fd.Recv.List[0].Type) != "ModelUsers[U]" {
				continue
			}
			ast.Inspect(fd.Body, func(n ast.Node) bool {
				if sel, ok := n.(*ast.SelectorExpr); ok && sel.Sel.Name == "Username" {
					first, ok := fd.Body.List[0].(*ast.AssignStmt)
					if !ok {
						t.Fatalf("%s doesn't open with an assignment", fd.Name.Name)
					}
					reads[fd.Name.Name] = types.ExprString(first.Rhs[0])
				}

				return true
			})
		}
	}
	want := map[string]string{"FindForLogin": `model.Query[U]().WhereEq(cmp.Or(m.Username, "email"), login).First(db.Writer(ctx))`}
	if where := builder["WhereEq"]; login.Compares != where.Compares || !slices.Equal(login.Args, where.Args) {
		t.Errorf("login is %+v, but WhereEq %+v", login, where)
	}
	if !maps.Equal(reads, want) {
		t.Errorf("the methods of ModelUsers that read Username open with %v, want %v", reads, want)
	}
}
