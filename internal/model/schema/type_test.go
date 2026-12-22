package schema

import (
	"go/types"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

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
	if got, spelled := typeSpell(types.Typ[types.UntypedNil]); got != "<nil>" || !spelled {
		t.Errorf("typeSpell(nil) = %q, %v, but %%T prints <nil>", got, spelled)
	}
	if _, spelled := typeSpell(types.Typ[types.Invalid]); spelled {
		t.Errorf("typeSpell spells the invalid type, which no value has")
	}
}

// A command that prints an instance whose type argument it declares, in two
// files: the types, which the test type-checks, and main.
const (
	typeCommandTypes = `package main

type Box[T any] struct{ V T }

type Item struct{}

// in file
`
	typeCommandMain = `package main

import (
	"fmt"
	"reflect"
)

func main() { fmt.Println(reflect.TypeFor[*Box[[]Item]]()) }
`
)

// TestTypeStringOfACommandIsReflects runs a command of its own, which uses
// nothing of the framework, since the go command compiles package main with
// a path other than its import path.
func TestTypeStringOfACommandIsReflects(t *testing.T) {
	out := typeCommandOutput(t, typeCommandTypes, typeCommandMain)
	pkg := check(t, "example.com/command", typeCommandTypes, nil)
	if got, want := TypeString(pkg.typeOf(t, "", "*Box[[]Item]")), strings.TrimSpace(out); got != want {
		t.Errorf("TypeString = %q, but reflect writes %q", got, want)
	}
}

// typeCommandOutput runs the command of the two files, and returns what it
// prints.
func typeCommandOutput(t *testing.T, typesFile, mainFile string) string {
	t.Helper()
	dir := t.TempDir()
	for name, src := range map[string]string{
		"go.mod":   "module example.com/command\n\ngo 1.27.0\n",
		"types.go": typesFile,
		"main.go":  mainFile,
	} {
		if err := os.WriteFile(filepath.Join(dir, name), []byte(src), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	cmd := exec.Command("go", "run", ".")
	cmd.Dir = dir
	out, err := cmd.Output()
	if err != nil {
		t.Fatal(err)
	}

	return string(out)
}

// A command that shows a value of a type of each kind of function, by a name
// for each: the values, which the test type-checks, and main.
const (
	typeLocalValues = `package main

type shown struct {
	name  string
	value any
}

var all []shown

func show(name string, value any) { all = append(all, shown{name, value}) }

type Box[T any] struct{ V T }

type Plain struct{}

func ordinary() {
	type row struct{ ID int }
	show("function", row{})
	show("pointer", &row{})
	show("literal", struct{ Rows []row }{})
	show("argument", Box[row]{})
	func() {
		type row struct{ ID int }
		show("closure", row{})
	}()
	type held[T any] struct{ V T }
	show("instance", held[int]{})
}

func (Plain) Method() {
	type row struct{}
	show("method", row{})
}

func (Plain) Own[T any]() {
	type row struct{}
	show("generic method", row{})
}

func (*Box[T]) Method() {
	type row struct{}
	show("generic receiver", row{})
}

func (Box[_]) Blank() {
	type row struct{}
	show("blank receiver", row{})
}

func generic[T any]() {
	type row struct{}
	show("generic", row{})
	show("generic slice", []row{})
	func() {
		type row struct{}
		show("generic closure", row{})
	}()
}

func blank[_ any]() {
	type row struct{}
	show("blank", row{})
}

var closure = func() {
	type row struct{}
	show("variable", row{})
}

func run() {
	ordinary()
	Plain{}.Method()
	Plain{}.Own[int]()
	(&Box[int]{}).Method()
	Box[int]{}.Blank()
	generic[int]()
	blank[int]()
	closure()
}
`
	typeLocalMain = `package main

import "fmt"

func main() {
	run()
	for _, s := range all {
		fmt.Printf("%s=%T\n", s.name, s.value)
	}
}
`
)

// typeLocalCases hold the type of each value that the command shows, as the
// source at the call of show writes it, and the string that reflect gives it.
// spelled is whether TypeString can tell.
var typeLocalCases = []struct {
	name, expr, want string
	spelled          bool
}{
	{"function", "row", "main.row", true},
	{"pointer", "*row", "*main.row", true},
	{"literal", "struct{ Rows []row }", "struct { Rows []main.row }", true},
	{"argument", "Box[row]", "main.Box[main.row·1]", false},
	{"closure", "row", "main.row", true},
	{"instance", "held[int]", "main.held[int]", true},
	{"method", "row", "main.row", true},
	{"generic method", "row", "main.row[int]", false},
	{"generic receiver", "row", "main.row[int]", false},
	{"blank receiver", "row", "main.row[int]", false},
	{"generic", "row", "main.row[int]", false},
	{"generic slice", "[]row", "[]main.row[int]", false},
	{"generic closure", "row", "main.row[int]", false},
	{"blank", "row", "main.row[int]", false},
	{"variable", "row", "main.row", true},
}

// TestTypeStringOfALocalTypeIsReflects runs a command of its own, which uses
// nothing of the framework, and holds each name to reflect's.
func TestTypeStringOfALocalTypeIsReflects(t *testing.T) {
	printed := map[string]string{}
	for line := range strings.Lines(typeCommandOutput(t, typeLocalValues, typeLocalMain)) {
		name, words, _ := strings.Cut(strings.TrimSpace(line), "=")
		printed[name] = words
	}
	if len(printed) != len(typeLocalCases) {
		t.Errorf("the command shows %d values, not %d", len(printed), len(typeLocalCases))
	}
	pkg := check(t, "example.com/command", typeLocalValues, nil)
	for _, c := range typeLocalCases {
		if printed[c.name] != c.want {
			t.Errorf("%s: reflect writes %q, not %q", c.name, printed[c.name], c.want)
		}
		typ := pkg.typeOf(t, `show("`+c.name+`"`, c.expr)
		if got, spelled := typeSpell(typ); spelled != c.spelled || spelled && got != c.want {
			t.Errorf("%s: typeSpell = %q, %v, but reflect writes %q", c.name, got, spelled, c.want)
		}
	}
}

func TestNameOfError(t *testing.T) {
	// reflect.TypeFor[error]().Name() is "error".
	if got := typeName(types.Universe.Lookup("error").Type()); got != "error" {
		t.Errorf("typeName(error) = %q", got)
	}
}

func TestHasTypeParamInTypeArgument(t *testing.T) {
	r := checkR(t)
	if !HasTypeParam(r.typeOf(t, "// in generic", "[]Box[T]")) {
		t.Errorf("HasTypeParam([]Box[T]) = false")
	}
}

func TestHasTypeParamInMapValue(t *testing.T) {
	r := checkR(t)
	if !HasTypeParam(r.typeOf(t, "// in generic", "map[int]T")) {
		t.Errorf("HasTypeParam(map[int]T) = false")
	}
}

// go/types orders an interface's methods by Id, which for an unexported
// method starts with its package path. A path that sorts before an
// exported name puts the unexported method first, and reflect still
// writes the exported one first.
func TestTypeStringPutsExportedMethodsFirst(t *testing.T) {
	a := check(t, "A", "package A\n\ntype I interface{ Z(); a() }\n", nil)
	if got := TypeString(a.typeOf(t, "", "I").Underlying()); got != "interface { Z(); A.a() }" {
		t.Errorf("TypeString = %q, but reflect writes interface { Z(); A.a() }", got)
	}
}
