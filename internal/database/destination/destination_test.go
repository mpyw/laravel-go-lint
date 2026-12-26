package destination

import (
	"bytes"
	"go/ast"
	"go/format"
	"maps"
	"strings"
	"testing"

	"github.com/mpyw/laravel-go-lint/internal/framework"
)

// TestNeedsAreTheFrameworks holds needs to the framework's source: it has
// each exported function and method that hands a parameter to checkSlicePointer
// or checkRowPointer, with that parameter at place, and each that hands one to
// the SelectSets of db.DB, which checks its elements. What a write returns gets
// to both, and its method checks for a row's first. TestCheckIsTheFrameworks
// reads that, SelectSets, and SoleInto, whose words are its own.
func TestNeedsAreTheFrameworks(t *testing.T) {
	pkgs := framework.Builders(t)
	got := map[string]need{}
	for _, check := range []struct {
		name  string
		place int
		need  need
	}{
		{"go.laravel.com/db.checkSlicePointer", 0, rows},
		{"go.laravel.com/db.checkRowPointer", 0, row},
		{"(*go.laravel.com/db.DB).SelectSets", 1, sets},
	} {
		for fn, handed := range framework.Handed(pkgs, check.name, check.place) {
			if !fn.Exported() {
				continue
			}
			if !maps.Equal(handed, map[int]bool{place: true}) {
				t.Errorf("%s takes destinations at %v, not at %d", fn.FullName(), handed, place)
			}
			got[fn.FullName()] = check.need
		}
	}
	got["(*go.laravel.com/db.Query).SoleInto"] = sole
	want := map[string]need{}
	for owner, names := range needs {
		for name, needed := range names {
			want[owner+"."+name] = needed
		}
	}
	if !maps.Equal(got, want) {
		t.Errorf("the framework scans into\n%v\nbut needs holds\n%v", got, want)
	}
}

// TestCheckIsTheFrameworks holds what each check panics on, that it comes
// before the query, and the words of the reports to the framework's source.
func TestCheckIsTheFrameworks(t *testing.T) {
	db := framework.Builders(t)[0]
	got := map[string]string{}
	for fn, fd := range framework.Declared(framework.Builders(t)[:1]) {
		var b bytes.Buffer
		if err := format.Node(&b, db.Fset, &ast.FuncDecl{Name: fd.Name, Type: fd.Type, Body: fd.Body}); err != nil {
			t.Fatal(err)
		}
		got[fn.FullName()] = b.String()
	}
	quoted := func(words string) string { return `"db: ` + strings.ReplaceAll(words, "%s", "%T") + `"` }
	// A check of a row is given the first words of its panics.
	named := func(words, start string) string {
		rest, ok := strings.CutPrefix(words, start)
		if !ok {
			t.Errorf("%q doesn't start with %q", words, start)
		}

		return `"db: %s` + strings.ReplaceAll(rest, "%s", "%T") + `", what`
	}
	for _, start := range []struct {
		need need
		what string
	}{{row, "scanning a row"}, {sole, "Sole"}} {
		if want := `{
	ptr := reflect.ValueOf(dst)
	if ptr.Kind() != reflect.Pointer {
		panic(fmt.Sprintf(` + named(panics[start.need].other, start.what) + `, dst))
	}
	if ptr.IsNil() {
		panic(fmt.Sprintf(` + named(panics[start.need].null, start.what) + `, dst))
	}
`; !strings.Contains(got["go.laravel.com/db.checkRowPointer"], want) {
			t.Errorf("checkRowPointer is\n%s\nwithout\n%s", got["go.laravel.com/db.checkRowPointer"], want)
		}
	}
	const oneRow = "{\n\tcheckRowPointer(dst, \"scanning a row\")\n"
	for name, part := range map[string]string{
		"go.laravel.com/db.checkSlicePointer": `{
	slice := reflect.ValueOf(dst)
	if slice.Kind() != reflect.Pointer || slice.Type().Elem().Kind() != reflect.Slice {
		panic(fmt.Sprintf(` + quoted(panics[rows].other) + `, dst))
	}
	if slice.IsNil() {
		panic(fmt.Sprintf(` + quoted(panics[rows].null) + `, dst))
	}
`,
		"(*go.laravel.com/db.DB).SelectInto":             "{\n\tcheckSlicePointer(dst)\n",
		"(*go.laravel.com/db.Query).GetInto":             "{\n\tcheckSlicePointer(dst)\n",
		"(*go.laravel.com/db.DB).SelectSets":             "{\n\tfor _, dst := range dsts {\n\t\tcheckSlicePointer(dst)\n\t}\n",
		"(*go.laravel.com/db.DB).SelectOneInto":          oneRow,
		"(*go.laravel.com/db.Query).FirstInto":           oneRow,
		"(*go.laravel.com/db.Query).InsertReturningInto": oneRow,
		"(*go.laravel.com/db.Query).UpdateReturningInto": oneRow,
		"(*go.laravel.com/db.Query).DeleteReturningInto": oneRow,
		"(*go.laravel.com/db.Query).SoleInto":            "{\n\telem := checkRowPointer(dst, \"Sole\")\n",
	} {
		if !strings.Contains(got[name], part) {
			t.Errorf("%s is\n%s\nwithout\n%s", name, got[name], part)
		}
	}
}
