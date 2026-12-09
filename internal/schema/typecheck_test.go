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
	typecheckQ = `package q

type I interface{ m() }
`
	typecheckX = `package x

type T struct{}
`
	typecheckRSource = `package r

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

type typecheckImporter map[string]*types.Package

func (m typecheckImporter) Import(path string) (*types.Package, error) {
	if p, ok := m[path]; ok {
		return p, nil
	}

	return nil, fmt.Errorf("no package %s", path)
}

// typecheckPackage is a type-checked package, and the source it was checked from.
type typecheckPackage struct {
	fset *token.FileSet
	file *ast.File
	pkg  *types.Package
	src  string
}

//declscope:shared // read_test.go and type_test.go type-check their sources with it
func typecheck(t *testing.T, path, src string, imports typecheckImporter) typecheckPackage {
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

	return typecheckPackage{fset, file, pkg, src}
}

// typeOf evaluates expr in the scope where the source holds at, or in
// the file's scope, which sees its imports, when at is empty.
//
//declscope:shared // read_test.go and type_test.go type-check their sources with it
func (c typecheckPackage) typeOf(t *testing.T, at, expr string) types.Type {
	t.Helper()
	at = cmp.Or(at, "// in file")
	pos := c.fset.File(c.file.Pos()).Pos(strings.Index(c.src, at))
	tv, err := types.Eval(c.fset, c.pkg, pos, expr)
	if err != nil {
		t.Fatal(err)
	}

	return tv.Type
}

// typecheckR type-checks package r and the packages it imports.
//
//declscope:shared // read_test.go and type_test.go type-check their sources with it
func typecheckR(t *testing.T) typecheckPackage {
	t.Helper()
	q := typecheck(t, "example.com/p/q", typecheckQ, nil)
	x := typecheck(t, "example.com/p/x.v2", typecheckX, nil)

	return typecheck(t, "example.com/p/r", typecheckRSource, typecheckImporter{"example.com/p/q": q.pkg, "example.com/p/x.v2": x.pkg})
}
