package write

import (
	"bytes"
	"fmt"
	"go/ast"
	"go/format"
	"go/types"
	"maps"
	"slices"
	"strings"
	"testing"

	"golang.org/x/tools/go/packages"
	"golang.org/x/tools/go/types/typeutil"

	"github.com/mpyw/laravel-go-lint/internal/database/call"
	"github.com/mpyw/laravel-go-lint/internal/framework"
)

// fields are the fields of a db.Query that hold a clause.
var fields = map[string]clause{
	"joins": joins, "groups": groups, "havings": havings, "orders": orders, "hasLimit": limit, "offset": offset,
}

// A sourced is what the source of a method of db.Query says of its effect.
type sourced struct {
	adds, clears clause
	// some is whether it may add nothing: it returns its own query, or
	// appends the values of a slice.
	some bool
	// handed is whether it returns what a function gives for its query.
	handed bool
}

// source reads the methods of db.Query that return a query.
type source struct {
	info  *types.Info
	decls map[*types.Func]*ast.FuncDecl
}

// isQuery reports whether t is *db.Query.
func isQuery(t types.Type) bool {
	return t != nil && t.String() == "*go.laravel.com/db.Query"
}

func returnsQuery(fn *types.Func) bool {
	results := fn.Signature().Results()

	return results.Len() == 1 && isQuery(results.At(0).Type())
}

// effect reads the body of fn, and of the functions of db that it calls for a
// query. It skips the functions written in them, which run with the query, and
// clone, which copies each field.
func (s source) effect(fn *types.Func) sourced {
	var out sourced
	fd := s.decls[fn]
	ast.Inspect(fd.Body, func(n ast.Node) bool {
		switch n := n.(type) {
		case *ast.FuncLit:
			return false
		case *ast.ReturnStmt:
			if id, ok := n.Results[0].(*ast.Ident); ok && s.info.Uses[id] == types.Object(fn.Signature().Recv()) {
				out.some = true
			}
		case *ast.AssignStmt:
			for i, left := range n.Lhs {
				sel, ok := left.(*ast.SelectorExpr)
				if !ok || !isQuery(s.info.TypeOf(sel.X)) || fields[sel.Sel.Name] == 0 {
					continue
				}
				switch value := n.Rhs[i].(type) {
				case *ast.CallExpr:
					// The test fails when it isn't an append.
					out.adds |= fields[sel.Sel.Name]
					out.some = out.some || value.Ellipsis.IsValid() || types.ExprString(value.Fun) != "append"
				default:
					if types.ExprString(value) == "true" {
						out.adds |= fields[sel.Sel.Name]
					} else {
						out.clears |= fields[sel.Sel.Name]
					}
				}
			}
		case *ast.CallExpr:
			callee := typeutil.StaticCallee(s.info, n)
			if callee == nil {
				for _, arg := range n.Args {
					// A literal query is one of its own, whose
					// conditions the method reads.
					if _, fresh := arg.(*ast.UnaryExpr); isQuery(s.info.TypeOf(arg)) && !fresh {
						out.handed = true
					}
				}

				return true
			}
			if s.decls[callee] != nil && returnsQuery(callee) && callee.Name() != "clone" {
				inner := s.effect(callee)
				out.adds |= inner.adds
				out.clears |= inner.clears
				out.some = out.some || inner.some
				out.handed = out.handed || inner.handed
			}
		}

		return true
	})

	return out
}

// methods gives the source of db, and the exported methods of db.Query.
func methods(t *testing.T) (source, []*types.Func) {
	t.Helper()
	db := framework.Builders(t)[:1]
	s := source{db[0].TypesInfo, framework.Declared(db)}
	var exported []*types.Func
	for fn := range s.decls {
		if fn.Exported() && strings.HasPrefix(fn.FullName(), call.Query+".") {
			exported = append(exported, fn)
		}
	}

	return s, exported
}

// TestEffectsAreTheFrameworks holds effects to the framework's source: it has
// each exported method of db.Query that returns a query, with the clauses that
// the method adds and clears, but for those that hand the query to a function
// of the caller's. A method that needs a value to add its clause is one that
// may add nothing.
func TestEffectsAreTheFrameworks(t *testing.T) {
	s, exported := methods(t)
	got, want := map[string]string{}, map[string]string{}
	for _, fn := range exported {
		if !returnsQuery(fn) {
			continue
		}
		e := s.effect(fn)
		if e.handed {
			got[fn.Name()] = "handed"
			continue
		}
		got[fn.Name()] = fmt.Sprintf("adds %06b, clears %06b, some %t", e.adds, e.clears, e.some && e.adds != 0)
	}
	for _, name := range []string{"When", "Scope"} {
		want[name] = "handed"
	}
	for name, e := range effects {
		want[name] = fmt.Sprintf("adds %06b, clears %06b, some %t", e.adds, e.clears, e.least > 0)
	}
	for name := range got {
		if got[name] != want[name] {
			t.Errorf("%s: the framework %s, but effects %s", name, got[name], want[name])
		}
	}
	if len(got) != len(want) {
		t.Errorf("the framework has %d methods that return a query, but effects holds %d", len(got), len(want))
	}
}

// TestWritesAreTheFrameworks holds writes to the framework's source: it has
// each exported method of db.Query that calls writeSQL, itself or through
// others, with the place of its Values, but for UpdateOrInsert.
func TestWritesAreTheFrameworks(t *testing.T) {
	s, exported := methods(t)
	reach := map[*types.Func]bool{}
	for grew := true; grew; {
		grew = false
		for fn, fd := range s.decls {
			if reach[fn] || fd.Body == nil {
				continue
			}
			ast.Inspect(fd.Body, func(n ast.Node) bool {
				if c, ok := n.(*ast.CallExpr); ok && !reach[fn] {
					callee := typeutil.StaticCallee(s.info, c)
					if callee != nil && (callee.FullName() == call.Query+".writeSQL" || reach[callee.Origin()]) {
						reach[fn], grew = true, true
					}
				}

				return true
			})
		}
	}
	got := map[string]int{}
	for _, fn := range exported {
		if !reach[fn] || fn.Name() == "UpdateOrInsert" {
			continue
		}
		params := slices.Collect(fn.Signature().Params().Variables())
		got[fn.Name()] = slices.IndexFunc(params, func(v *types.Var) bool { return v.Type().String() == "go.laravel.com/db.Values" })
	}
	if !maps.Equal(got, writes) {
		t.Errorf("the framework writes with\n%v\nbut writes holds\n%v", got, writes)
	}
}

// TestCheckIsTheFrameworks holds the order of the checks of a write, what an
// update does without values, the effects that depend on an argument, and the
// words of the reports to the framework's source.
func TestCheckIsTheFrameworks(t *testing.T) {
	db := framework.Builders(t)[0]
	got := map[string]string{}
	for fn, fd := range framework.Declared([]*packages.Package{db}) {
		var b bytes.Buffer
		if err := format.Node(&b, db.Fset, &ast.FuncDecl{Name: fd.Name, Type: fd.Type, Body: fd.Body}); err != nil {
			t.Fatal(err)
		}
		got[strings.TrimPrefix(fn.FullName(), call.Query+".")] = b.String()
	}
	for name, part := range map[string]string{
		"writeSQL": fmt.Sprintf(`{
	switch err := q.writable(); {
	case err != nil:
		return "", nil, err
	case len(q.joins) > 0 || len(q.groups) > 0 || len(q.havings) > 0 || len(q.orders) > 0 || q.hasLimit || q.offset > 0:
		return "", nil, errors.New(%q)
	}
`, "db: "+clausesWords),
		"writable": fmt.Sprintf(`{
	if q.err != nil {
		return q.err
	}
	if q.from != nil {
		return fmt.Errorf(%q, q.table)
	}

	return nil
}`, "db: "+subqueryFormat),
		"Update": `{
	conn := q.conn(ctx)
	values, _ = resolveValues(values)
	if len(values) == 0 {
		return 0, nil
	}
	statement, args, err := q.updateSQL(conn, values, nil)
	if err != nil {
		return 0, err
	}
`,
		"UpdateReturningInto": `{
	checkRowPointer(dst, "scanning a row")
	conn := q.conn(ctx)
	values, _ = resolveValues(values)
	if len(values) == 0 {
`,
		"UpdateFrom": `{
	conn := q.conn(ctx)
	values, _ = resolveValues(values)
	if len(values) == 0 {
		return 0, nil
	}
	source, err := updateSource(conn, from)
`,
		"go.laravel.com/db.resolveValues": `
		opt, ok := value.(optionalValue)
		if !ok {
			continue
		}
`,
		"go.laravel.com/db.Table":    "return &Query{table: name}",
		"go.laravel.com/db.TableSub": "return &Query{table: alias, from: subquery(sub, alias)}",
		"InOrderOf": `{
	if len(values) == 0 {
		return q
	}
`,
		"GroupBy": "c.groups = append(c.groups, columns...)",
		"Offset":  "c.offset = n",
	} {
		if !strings.Contains(got[name], part) {
			t.Errorf("%s is\n%s\nwithout\n%s", name, got[name], part)
		}
	}
	if got, want := db.Types.Scope().Lookup("optionalValue").Type().Underlying(), optional; !types.Identical(got, want) {
		t.Errorf("optionalValue is %s, not %s", got, want)
	}
}

// builders gives, for each exported method of model.Builder, the exported
// methods of db.Query that it calls on its own query, itself or through other
// methods of the builder.
func builders(t *testing.T) map[string][]*types.Func {
	t.Helper()
	model := framework.Builders(t)[1:]
	decls := framework.Declared(model)
	var calls func(fn *types.Func) []*types.Func
	calls = func(fn *types.Func) []*types.Func {
		var out []*types.Func
		ast.Inspect(decls[fn].Body, func(n ast.Node) bool {
			if _, ok := n.(*ast.FuncLit); ok {
				return false
			}
			c, ok := n.(*ast.CallExpr)
			if !ok {
				return true
			}
			callee := typeutil.StaticCallee(model[0].TypesInfo, c)
			if callee == nil {
				return true
			}
			callee = callee.Origin()
			switch {
			case strings.HasPrefix(callee.FullName(), call.Query+"."):
				out = append(out, callee)
			case strings.HasPrefix(callee.FullName(), call.Builder+"."):
				out = append(out, calls(callee)...)
			}

			return true
		})

		return out
	}
	out := map[string][]*types.Func{}
	for fn := range decls {
		if name, ok := strings.CutPrefix(fn.FullName(), call.Builder+"."); ok && fn.Exported() {
			out[name] = calls(fn)
		}
	}

	return out
}

// TestAModelsBuilderDoesTheSame holds effects and writes to model.Builder's
// source: a method with the name of one in effects changes its db.Query with
// methods of the same effect, and one that writes ends in the method of its
// name. The db.Query that a model starts with has no clause.
func TestAModelsBuilderDoesTheSame(t *testing.T) {
	compared, wrote := 0, map[string]bool{}
	for name, called := range builders(t) {
		var got effect
		for _, fn := range called {
			e := effects[fn.Name()]
			got.adds |= e.adds
			got.clears |= e.clears
			if _, ok := writes[fn.Name()]; ok {
				wrote[name+" "+fn.Name()] = true
			}
		}
		e, known := effects[name]
		if !known || name == "Select" {
			continue
		}
		compared++
		// On keeps the connection for the builder's own context.
		if len(called) == 0 && name != "On" || got.adds != e.adds || got.clears != e.clears {
			t.Errorf("%s of a model adds %06b and clears %06b, but effects says %06b and %06b", name, got.adds, got.clears, e.adds, e.clears)
		}
	}
	if compared < 80 {
		t.Errorf("compared %d methods", compared)
	}
	want := map[string]bool{
		"Update Update": true, "UpdateFrom UpdateFrom": true, "Increment Update": true, "Decrement Update": true, "Delete Delete": true,
	}
	if !maps.Equal(wrote, want) {
		t.Errorf("a model's builder writes with %v, not %v", wrote, want)
	}
	if source := framework.Sources(framework.Builders(t)[1]); !strings.Contains(source["readSchema"], "s.baseQuery = db.Table(s.table).Select(s.columns...)") {
		t.Error("the query of a model starts in another way")
	}
}
