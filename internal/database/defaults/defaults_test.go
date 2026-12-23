package defaults

import (
	"bytes"
	"go/ast"
	"go/format"
	"go/token"
	"go/types"
	"strings"
	"testing"

	"golang.org/x/tools/go/types/typeutil"

	"github.com/mpyw/laravel-go-lint/internal/database/call"
	"github.com/mpyw/laravel-go-lint/internal/framework"
)

// methods gives the exported methods of owner in db's source that return a
// column, by name, and the types that db's source holds.
func methods(t *testing.T, owner string) (map[string]*ast.FuncDecl, *types.Info) {
	t.Helper()
	db := framework.Builders(t)[:1]
	out := map[string]*ast.FuncDecl{}
	for fn, fd := range framework.Declared(db) {
		results := fn.Signature().Results()
		if fn.Exported() && fn.FullName() == owner+"."+fn.Name() &&
			results.Len() == 1 && "("+results.At(0).Type().String()+")" == call.Column {
			out[fn.Name()] = fd
		}
	}
	if len(out) == 0 {
		t.Fatalf("%s has no method that returns a column", owner)
	}

	return out, db[0].TypesInfo
}

// TestColumnsAreTheFrameworks holds how column reads a name to the
// framework's source: each method of db.Blueprint that returns a column but ID
// takes its name first, dialectal are those that read the dialect, and each
// method of db.Column that returns a column returns its own.
func TestColumnsAreTheFrameworks(t *testing.T) {
	added, info := methods(t, call.Blueprint)
	for name, fd := range added {
		if name == "ID" {
			if fd.Type.Params.NumFields() != 0 {
				t.Error("ID takes a parameter")
			}

			continue
		}
		if first := fd.Type.Params.List[0]; first.Names[0].Name != "name" || types.ExprString(first.Type) != "string" {
			t.Errorf("%s takes %s %s first, not a column's name", name, first.Names[0], types.ExprString(first.Type))
		}
		reads := false
		ast.Inspect(fd.Body, func(n ast.Node) bool {
			switch n := n.(type) {
			case *ast.SelectorExpr:
				reads = reads || n.Sel.Name == "dialect"
			case *ast.CallExpr:
				callee := typeutil.StaticCallee(info, n)
				reads = reads || callee != nil && callee.Name() == "mysql"
			}

			return true
		})
		if reads != dialectal[name] {
			t.Errorf("%s reads the dialect: %t, but dialectal says %t", name, reads, dialectal[name])
		}
	}
	for name := range dialectal {
		if added[name] == nil {
			t.Errorf("db.Blueprint has no method %s that returns a column", name)
		}
	}

	changed, info := methods(t, call.Column)
	for name, fd := range changed {
		own := info.Defs[fd.Recv.List[0].Names[0]]
		ast.Inspect(fd.Body, func(n ast.Node) bool {
			if r, ok := n.(*ast.ReturnStmt); ok {
				if id, ok := r.Results[0].(*ast.Ident); !ok || info.Uses[id] != own {
					t.Errorf("%s returns %s, not its own column", name, types.ExprString(r.Results[0]))
				}
			}

			return true
		})
	}
}

// TestCheckIsTheFrameworks holds the types of a default, the words of the
// reports, and that nothing else decides them to the framework's source.
func TestCheckIsTheFrameworks(t *testing.T) {
	changed, _ := methods(t, call.Column)
	var b bytes.Buffer
	if err := format.Node(&b, token.NewFileSet(), changed["Default"].Body); err != nil {
		t.Fatal(err)
	}
	var taken []string
	for _, kind := range kinds {
		taken = append(taken, strings.TrimPrefix(types.Typ[kind].Name(), "untyped "))
	}
	got := strings.Join(strings.Fields(b.String()), " ")
	want := `{ switch v := value.(type) { case Expr: if len(v.Args) > 0 { ` +
		`c.blueprint.fail(fmt.Errorf("db: ` + argsFormat + `", c.name)) } ` +
		`case ` + strings.Join(taken, ", ") + `: default: ` +
		`c.blueprint.fail(fmt.Errorf("db: ` + strings.Replace(typeFormat, "is a %s", "is a %T", 1) + `", c.name, value)) } ` +
		`c.defaultValue = value return c }`
	if got != want {
		t.Errorf("Default is\n%s\nnot\n%s", got, want)
	}
}

// TestRawKeepsItsArguments holds what bound says of db.Raw to the framework's
// source: it keeps the arguments as they are unless one is an Expr.
func TestRawKeepsItsArguments(t *testing.T) {
	db := framework.Builders(t)[:1]
	got := map[string]string{}
	for fn, fd := range framework.Declared(db) {
		if fn.Signature().Recv() != nil {
			continue
		}
		var b bytes.Buffer
		if err := format.Node(&b, db[0].Fset, fd.Body); err != nil {
			t.Fatal(err)
		}
		got[fn.Name()] = b.String()
	}
	for name, start := range map[string]string{
		"Raw": "{\n\treturn expanded(sql, args)\n}",
		"expanded": `{
	sql, args, err := expand(sql, args)

	return Expr{SQL: sql, Args: args, err: err}
}`,
		"expand": `{
	if !hasExpr(args) {
		return sql, args, nil
	}
`,
		"hasExpr": `{
	for _, arg := range args {
		if _, ok := arg.(Expr); ok {
			return true
		}
	}

	return false
}`,
	} {
		if !strings.HasPrefix(got[name], start) {
			t.Errorf("%s is\n%s\nand doesn't start with\n%s", name, got[name], start)
		}
	}
}
