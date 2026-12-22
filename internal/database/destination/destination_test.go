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
// each exported function and method that hands a parameter to scanSet, to
// scanOne, or, as returning does, to both, with that parameter at place, and
// each that hands one to the SelectSets of db.DB, which gives scanSet its
// elements. SoleInto hands its parameter to neither, and has a check of its
// own. TestCheckIsTheFrameworks reads it and SelectSets.
func TestNeedsAreTheFrameworks(t *testing.T) {
	pkgs := framework.Builders(t)
	const selectSets = "(*go.laravel.com/db.DB).SelectSets"
	got := map[string]need{"(*go.laravel.com/db.Query).SoleInto": sole}
	for _, scan := range []struct {
		name string
		need need
	}{{"go.laravel.com/db.scanSet", rows}, {"go.laravel.com/db.scanOne", row}, {selectSets, sets}} {
		for fn, handed := range framework.Handed(pkgs, scan.name, 1) {
			if !fn.Exported() {
				continue
			}
			if !maps.Equal(handed, map[int]bool{place: true}) {
				t.Errorf("%s takes destinations at %v, not at %d", fn.FullName(), handed, place)
			}
			needed := scan.need
			if _, ok := got[fn.FullName()]; ok {
				needed = returned
			}
			got[fn.FullName()] = needed
		}
	}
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

// TestCheckIsTheFrameworks holds what each scan panics on, what it does
// before that, and the words of the reports to the framework's source.
// scanSet and scanOne get rows, so the query has succeeded, and they read no
// row before they panic.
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
	for name, part := range map[string]string{
		"go.laravel.com/db.scanAll": `{
	defer rows.Close()

	return scanSet(rows, dst, from)
}`,
		"go.laravel.com/db.scanSet": `{
	slice := reflect.ValueOf(dst)
	if slice.Kind() != reflect.Pointer || slice.Elem().Kind() != reflect.Slice {
		panic(fmt.Sprintf("db: ` + strings.ReplaceAll(rowsFormat, "%s", "%T") + `", dst))
	}
`,
		"go.laravel.com/db.scanOne": `{
	defer rows.Close()

	columns, err := rows.Columns()
	if err != nil {
		return err
	}
	ptr := reflect.ValueOf(dst)
	elem := ptr.Elem()
`,
		"(*go.laravel.com/db.Query).SoleInto": `{
	target := reflect.ValueOf(dst)
	if target.Kind() != reflect.Pointer {
		panic(fmt.Sprintf("db: ` + strings.ReplaceAll(soleFormat, "%s", "%T") + `", dst))
	}
`,
		"(*go.laravel.com/db.Query).returning": `
	if target := reflect.TypeOf(dst); target.Kind() == reflect.Pointer && target.Elem().Kind() == reflect.Slice && target.Elem() != bytesType {
		return scanAll(rows, dst, q.source(conn))
	}

	return scanOne(rows, dst, q.source(conn))
}`,
		"(*go.laravel.com/db.DB).SelectSets": `
	for i, dst := range dsts {
		if i > 0 && !rows.NextResultSet() {
			if err := rows.Err(); err != nil {
				return err
			}
			return fmt.Errorf("db: the query returned %d result sets, but SelectSets was given %d slices to scan them into", i, len(dsts))
		}
		if err := scanSet(rows, dst, source{}); err != nil {
`,
	} {
		if !strings.Contains(got[name], part) {
			t.Errorf("%s is\n%s\nwithout\n%s", name, got[name], part)
		}
	}
}
