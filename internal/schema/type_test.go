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
func checkR(t *testing.T) checked {
	t.Helper()
	q := check(t, "example.com/p/q", qSource, nil)
	x := check(t, "example.com/p/x.v2", xSource, nil)

	return check(t, "example.com/p/r", rSource, importer{"example.com/p/q": q.pkg, "example.com/p/x.v2": x.pkg})
}

// typeStringCases hold, for each type, the string that reflect's String
// gives it in package r, or "" where spell can't tell it.
var typeStringCases = []struct {
	at, expr, want string
}{
	{"", "map[string]int", "map[string]int"},
	{"", "chan int", "chan int"},
	{"", "<-chan int", "<-chan int"},
	{"", "chan<- int", "chan<- int"},
	// reflect parenthesizes a receive-only element of a chan.
	{"", "chan (<-chan int)", "chan (<-chan int)"},
	{"", "func(int, ...string)", "func(int, ...string)"},
	{"", "struct { A int; B string `json:\"b\"` }", `struct { A int; B string "json:\"b\"" }`},
	// Exported methods first, each group by name.
	{"", "interface{ b(); A(); a(); B() }", "interface { A(); B(); r.a(); r.b() }"},
	// Unexported methods of one name by their package's path.
	{"", "interface{ q.I; m() }", "interface { q.m(); r.m() }"},
	// A link name escapes a dot after the path's last slash.
	{"", "Box[x.T]", "r.Box[example.com/p/x%2ev2.T]"},
	// reflect writes these link names as Box[struct {}], Box[interface
	// { M() }], and Box[r.local·1].
	{"", "Box[struct{}]", ""},
	{"", "Box[interface{ M() }]", ""},
	{"// in local", "Box[local]", ""},
	// No value has a type parameter's type.
	{"// in generic", "T", ""},
}

func TestTypeStringIsReflects(t *testing.T) {
	r := checkR(t)
	for _, c := range typeStringCases {
		got, spelled := typeSpell(r.typeOf(t, c.at, c.expr))
		switch {
		case c.want == "" && spelled:
			t.Errorf("typeSpell(%s) = %q, but reflect writes it otherwise", c.expr, got)
		case c.want != "" && (!spelled || got != c.want):
			t.Errorf("typeSpell(%s) = %q, %v, but reflect writes %q", c.expr, got, spelled, c.want)
		}
	}
	if _, spelled := typeSpell(types.Typ[types.Invalid]); spelled {
		t.Errorf("typeSpell spells the invalid type, which no value has")
	}
}

// readKindCases hold, for each type, the name of its reflect.Kind.
var readKindCases = []struct{ expr, want string }{
	{"*int", "ptr"},
	{"[]int", "slice"},
	{"[1]int", "array"},
	{"map[int]int", "map"},
	{"chan int", "chan"},
	{"func()", "func"},
	{"error", "interface"},
	{"struct{}", "struct"},
}

func TestReadKindIsReflects(t *testing.T) {
	r := checkR(t)
	for _, c := range readKindCases {
		if got := readKind(r.typeOf(t, "", c.expr)); got != c.want {
			t.Errorf("readKind(%s) = %q, but its reflect.Kind is %q", c.expr, got, c.want)
		}
	}
}

func TestNameOfError(t *testing.T) {
	// reflect.TypeFor[error]().Name() is "error".
	if got := nameOf(types.Universe.Lookup("error").Type()); got != "error" {
		t.Errorf("nameOf(error) = %q", got)
	}
}

func TestHasTypeParamInTypeArgument(t *testing.T) {
	r := checkR(t)
	if !HasTypeParam(r.typeOf(t, "// in generic", "[]Box[T]")) {
		t.Errorf("HasTypeParam([]Box[T]) = false")
	}
}
