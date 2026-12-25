package bound

import (
	"encoding/json"
	"go/ast"
	"go/importer"
	"go/parser"
	"go/token"
	"go/types"
	"maps"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/mpyw/laravel-go-lint/internal/framework"
)

// TestQueriesAreTheFrameworks holds queries to the framework's source: it has each
// exported function and method that hands its variadic values to expand, with the
// place of the SQL before them, and no other.
func TestQueriesAreTheFrameworks(t *testing.T) {
	got, want := map[string]int{}, map[string]int{}
	for fn, handed := range framework.Handed(framework.Builders(t), "go.laravel.com/db.expand", 1) {
		if last := fn.Signature().Params().Len() - 1; fn.Exported() && fn.Signature().Variadic() && handed[last] {
			got[fn.FullName()] = last - 1
		}
	}
	for owner, names := range queries {
		for name, place := range names {
			want[owner+"."+name] = place
		}
	}
	if !maps.Equal(got, want) {
		t.Errorf("the framework expands the values of\n%v\nbut queries holds\n%v", got, want)
	}
}

// TestExpandIsTheFrameworks holds how the framework finds a placeholder, and that
// it writes only a db.Expr in its place, to its source.
func TestExpandIsTheFrameworks(t *testing.T) {
	got := framework.Sources(framework.Builders(t)[0])["expand"]
	for _, part := range []string{
		"\t\tcase quote != 0:\n\t\t\tif c == quote {\n\t\t\t\tquote = 0\n",
		"\t\tcase c == '\\'' || c == '\"' || c == '`':\n\t\t\tquote = c\n",
		"\t\tcase c == '?' && i+1 < len(sql) && sql[i+1] == '?':\n",
		"\t\tcase c == '?' && next < len(args):\n\t\t\targ := args[next]\n",
		"\t\t\tif expr, ok := arg.(Expr); ok {\n",
		"\t\t\tbound = append(bound, arg)\n",
	} {
		if !strings.Contains(got, part) {
			t.Errorf("expand is\n%s\nwithout\n%s", got, part)
		}
	}
}

// TestOptionsArePgxs holds isOption to the source of pgx: the types that exec and
// Query take from the front of the arguments, and the name of QueryExecMode.
func TestOptionsArePgxs(t *testing.T) {
	version := exec.Command("go", "list", "-m", "-f", "{{.Path}}@{{.Version}}", "github.com/jackc/pgx/v5")
	version.Dir = "../../../testdata"
	pgx, err := version.Output()
	if err != nil {
		t.Fatal(err)
	}
	// The fixtures don't need pgx, so the module may be missing. Outside a module, this
	// changes no go.sum.
	download := exec.Command("go", "mod", "download", "-json", strings.TrimSpace(string(pgx)))
	download.Dir = t.TempDir()
	out, err := download.Output()
	if err != nil {
		t.Fatalf("%v: %s", err, out)
	}
	var module struct{ Dir string }
	if err := json.Unmarshal(out, &module); err != nil {
		t.Fatal(err)
	}
	file, err := parser.ParseFile(token.NewFileSet(), filepath.Join(module.Dir, "conn.go"), nil, 0)
	if err != nil {
		t.Fatal(err)
	}
	var taken []string
	ast.Inspect(file, func(n ast.Node) bool {
		labeled, ok := n.(*ast.LabeledStmt)
		if !ok || labeled.Label.Name != "optionLoop" {
			return true
		}
		ast.Inspect(labeled, func(n ast.Node) bool {
			if clause, ok := n.(*ast.CaseClause); ok {
				for _, e := range clause.List {
					if name := types.ExprString(e); !slices.Contains(taken, name) {
						taken = append(taken, name)
					}
				}
			}

			return true
		})

		return false
	})
	slices.Sort(taken)
	if want := []string{"QueryExecMode", "QueryResultFormats", "QueryResultFormatsByOID", "QueryRewriter"}; !slices.Equal(taken, want) {
		t.Errorf("pgx takes %v as options, but isOption and isScalar were written for %v", taken, want)
	}

	// The fixtures don't require pgx, so its mode is declared here.
	fset := token.NewFileSet()
	declared, err := parser.ParseFile(fset, "pgx.go", "package pgx; type QueryExecMode int32; type Mode = QueryExecMode; type Other int32", 0)
	if err != nil {
		t.Fatal(err)
	}
	config := types.Config{Importer: importer.Default()}
	pkg, err := config.Check("github.com/jackc/pgx/v5", fset, []*ast.File{declared}, nil)
	if err != nil {
		t.Fatal(err)
	}
	for name, want := range map[string]bool{"QueryExecMode": true, "Mode": true, "Other": false} {
		if got := isOption(pkg.Scope().Lookup(name).Type()); got != want {
			t.Errorf("isOption(%s) is %t", name, got)
		}
	}
}
