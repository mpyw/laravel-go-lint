package bound

import (
	"maps"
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
