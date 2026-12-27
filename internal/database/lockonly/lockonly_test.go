package lockonly

import (
	"go/ast"
	"go/types"
	"maps"
	"slices"
	"strings"
	"testing"

	"golang.org/x/tools/go/types/typeutil"

	"github.com/mpyw/laravel-go-lint/internal/database/call"
	"github.com/mpyw/laravel-go-lint/internal/framework"
)

// isQuery reports whether t is *db.Query.
func isQuery(t types.Type) bool { return t != nil && t.String() == "*go.laravel.com/db.Query" }

// TestMethodsAreTheFrameworks holds joins and unsure to the framework's source: each
// exported method of db.Query that returns a query and sets its joins, its unions, or its
// limit for each group, or hands it to a function of the caller's, itself or through others,
// is in one of them, and no other is. LockOnly alone sets the names of the lock.
func TestMethodsAreTheFrameworks(t *testing.T) {
	db := framework.Builders(t)[:1]
	info, decls := db[0].TypesInfo, framework.Declared(db)
	// effect gives the fields that fn sets, and "func" when it hands its query over. It
	// skips the functions written in it, which run with the query, and clone, which copies
	// each field.
	var effect func(fn *types.Func) map[string]bool
	effect = func(fn *types.Func) map[string]bool {
		out := map[string]bool{}
		ast.Inspect(decls[fn].Body, func(n ast.Node) bool {
			switch n := n.(type) {
			case *ast.FuncLit:
				return false
			case *ast.AssignStmt:
				for _, left := range n.Lhs {
					if sel, ok := left.(*ast.SelectorExpr); ok && isQuery(info.TypeOf(sel.X)) {
						out[sel.Sel.Name] = true
					}
				}
			case *ast.CallExpr:
				callee := typeutil.StaticCallee(info, n)
				if callee == nil {
					for _, arg := range n.Args {
						// A literal query is one of its own, whose conditions the method reads.
						if _, fresh := arg.(*ast.UnaryExpr); isQuery(info.TypeOf(arg)) && !fresh {
							out["func"] = true
						}
					}
				} else if results := callee.Signature().Results(); decls[callee] != nil && callee.Name() != "clone" && results.Len() == 1 && isQuery(results.At(0).Type()) {
					maps.Copy(out, effect(callee))
				}
			}

			return true
		})

		return out
	}
	var joining, others, locking []string
	for fn := range decls {
		results := fn.Signature().Results()
		if !fn.Exported() || !strings.HasPrefix(fn.FullName(), call.Query+".") || results.Len() != 1 || !isQuery(results.At(0).Type()) {
			continue
		}
		does := effect(fn)
		switch {
		case does["joins"]:
			joining = append(joining, fn.Name())
			place, ok := joins[fn.Name()]
			if !ok {
				continue
			}
			if name := fn.Signature().Params().At(place).Name(); name != "table" && name != "alias" {
				t.Errorf("%s takes %s at %d, not the name of a table", fn.Name(), name, place)
			}
		case does["unions"] || does["limitPer"] || does["func"]:
			others = append(others, fn.Name())
		case does["lockTables"]:
			locking = append(locking, fn.Name())
		}
	}
	slices.Sort(joining)
	slices.Sort(others)
	if want := slices.Sorted(maps.Keys(joins)); !slices.Equal(joining, want) {
		t.Errorf("the framework joins a table in %v, but joins holds %v", joining, want)
	}
	if !slices.Equal(others, unsure) {
		t.Errorf("the framework may change more in %v, but unsure holds %v", others, unsure)
	}
	if !slices.Equal(locking, []string{"LockOnly"}) {
		t.Errorf("%v set the names of a lock", locking)
	}
}

// TestCalledSplitsAsTheFramework holds called to what cutAlias does (db/dialect.go:147).
func TestCalledSplitsAsTheFramework(t *testing.T) {
	for table, want := range map[string][2]string{
		"orders":             {"orders", "orders"},
		"shop.orders":        {"shop.orders", "orders"},
		"orders as o":        {"orders", "o"},
		"shop.orders AS  o ": {"shop.orders", "o"},
		"a as b as c":        {"a as b", "c"},
		"orders a\u017f o":   {"orders a\u017f o", "orders a\u017f o"},
	} {
		own, name, aliased := called(table)
		if own != want[0] || name != want[1] || aliased != (own != table) {
			t.Errorf("%q is %q, called %q, with an alias: %t", table, own, name, aliased)
		}
	}
}
