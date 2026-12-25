package oracle_test

import (
	"fmt"
	"go/parser"
	"go/token"
	"net/http"
	"net/http/httptest"
	"reflect"
	"runtime"
	"testing"

	"go.laravel.com/web"

	"example.com/app/web/status"
)

// TestAStatusIsA500ExactlyWhereItIsReported runs each case of package status. A
// case with a want, at the call or at the StatusCode method of the error that
// it fails with, answers with a 500 instead of the status that the want names.
// status.Unsure isn't here: the analyzer is silent on it.
func TestAStatusIsA500ExactlyWhereItIsReported(t *testing.T) {
	for _, c := range status.Cases {
		file, line := declOf(t, c.At)
		t.Run(fmt.Sprintf("%d", line), func(t *testing.T) {
			got := c.Handler(web.NewRequest(httptest.NewRequest("GET", "/", nil))).Status
			if got != c.Status {
				t.Errorf("answers %d, not %d", got, c.Status)
			}
			if len(wantsAt(t, file, line)) > 0 && got != http.StatusInternalServerError {
				t.Errorf("an analyzer reports it, but it answers %d", got)
			}
		})
	}
}

// declOf returns the file of a function or a method, and the first line of its
// declaration. Its entry may be on a later line, when it is inlined.
func declOf(t *testing.T, fn any) (file string, line int) {
	t.Helper()
	f := runtime.FuncForPC(reflect.ValueOf(fn).Pointer())
	file, entry := f.FileLine(f.Entry())
	fset := token.NewFileSet()
	parsed, err := parser.ParseFile(fset, file, nil, 0)
	if err != nil {
		t.Fatal(err)
	}
	for _, decl := range parsed.Decls {
		if fset.Position(decl.Pos()).Line <= entry && entry <= fset.Position(decl.End()).Line {
			return file, fset.Position(decl.Pos()).Line
		}
	}
	t.Fatalf("%s:%d: no declaration", file, entry)

	return "", 0
}
