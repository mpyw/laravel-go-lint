package schema

import (
	"cmp"
	"fmt"
	"go/ast"
	"go/parser"
	"go/token"
	"go/types"
	"strings"
	"testing"
)

// The packages that the type expressions below are evaluated in. The paths
// are those of a program whose reflect output the wants were copied from.
const (
	qSource = `package q

type I interface{ m() }
`
	xSource = `package x

type T struct{}
`
	rSource = `package r

import (
	"example.com/p/q"
	x "example.com/p/x.v2"
)

type Box[T any] struct{}

func local() {
	type local int
	_ = 0 // in local
}

func generic[T any]() {
	_ = 0 // in generic
}

var (
	_ q.I // in file
	_ x.T
)
`
)

type importer map[string]*types.Package

func (m importer) Import(path string) (*types.Package, error) {
	if p, ok := m[path]; ok {
		return p, nil
	}

	return nil, fmt.Errorf("no package %s", path)
}

// checked is a type-checked package, and the source it was checked from.
type checked struct {
	fset *token.FileSet
	file *ast.File
	pkg  *types.Package
	src  string
}

//declscope:shared // the package's tests share it to type-check their sources
func check(t *testing.T, path, src string, imports importer) checked {
	t.Helper()
	fset := token.NewFileSet()
	file, err := parser.ParseFile(fset, path+".go", src, parser.ParseComments)
	if err != nil {
		t.Fatal(err)
	}
	pkg, err := (&types.Config{Importer: imports}).Check(path, fset, []*ast.File{file}, nil)
	if err != nil {
		t.Fatal(err)
	}

	return checked{fset, file, pkg, src}
}

// typeOf evaluates expr in the scope where the source holds at, or in
// the file's scope, which sees its imports, when at is empty.
//
//declscope:shared // the package's tests share it to type-check their sources
func (c checked) typeOf(t *testing.T, at, expr string) types.Type {
	t.Helper()
	at = cmp.Or(at, "// in file")
	pos := c.fset.File(c.file.Pos()).Pos(strings.Index(c.src, at))
	tv, err := types.Eval(c.fset, c.pkg, pos, expr)
	if err != nil {
		t.Fatal(err)
	}

	return tv.Type
}

// checkR type-checks package r and the packages it imports.
//
//declscope:shared // the package's tests share it to type-check their sources
func checkR(t *testing.T) checked {
	t.Helper()
	q := check(t, "example.com/p/q", qSource, nil)
	x := check(t, "example.com/p/x.v2", xSource, nil)

	return check(t, "example.com/p/r", rSource, importer{"example.com/p/q": q.pkg, "example.com/p/x.v2": x.pkg})
}

// TestReadColumn pins the column that the framework's schema.column looks
// up, which modeltag and the call checks both read through ReadColumn.
func TestReadColumn(t *testing.T) {
	users, unknown := &Model{table: "users"}, &Model{}
	for _, c := range []struct {
		m      *Model
		column string
		want   string
		ok     bool
	}{
		{users, "name", "name", true},
		{users, " name ", "name", true},
		{users, "users.name", "name", true},
		{users, "options->lang", "options", true},
		{users, "users.options->a.b", "options", true},
		{users, "", "", true},
		{users, "posts.title", "", false},
		{unknown, "name", "name", true},
		{unknown, "users.name", "", false},
	} {
		got, ok := c.m.ReadColumn(c.column)
		if got != c.want || ok != c.ok {
			t.Errorf("ReadColumn(%q) on table %q = %q, %v, want %q, %v", c.column, c.m.table, got, ok, c.want, c.ok)
		}
	}
}
