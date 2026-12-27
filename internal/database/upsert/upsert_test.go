package upsert

import (
	"bytes"
	"go/format"
	"strings"
	"testing"

	"golang.org/x/tools/go/packages"

	"github.com/mpyw/laravel-go-lint/internal/database/call"
	"github.com/mpyw/laravel-go-lint/internal/framework"
)

// TestCheckIsTheFrameworks holds the words, and that only an upsert of no rows returns
// before them, to the framework's source.
func TestCheckIsTheFrameworks(t *testing.T) {
	db := framework.Builders(t)[0]
	const start = `{
	conn := q.conn(ctx)
	if len(rows) == 0 {
		return 0, nil
	}
	if len(unique) == 0 {
		return 0, errors.New("db: ` + words + `")
	}
`
	for fn, fd := range framework.Declared([]*packages.Package{db}) {
		if fn.FullName() != call.Query+".upsert" {
			continue
		}
		var b bytes.Buffer
		if err := format.Node(&b, db.Fset, fd.Body); err != nil {
			t.Fatal(err)
		}
		if !strings.HasPrefix(b.String(), start) {
			t.Errorf("an upsert is\n%s\nand doesn't start with\n%s", &b, start)
		}

		return
	}
	t.Error("db has no upsert")
}
