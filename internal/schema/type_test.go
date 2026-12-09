package schema

import (
	"go/types"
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
	r := typecheckR(t)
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

func TestNameOfError(t *testing.T) {
	// reflect.TypeFor[error]().Name() is "error".
	if got := nameOf(types.Universe.Lookup("error").Type()); got != "error" {
		t.Errorf("nameOf(error) = %q", got)
	}
}

func TestHasTypeParamInTypeArgument(t *testing.T) {
	r := typecheckR(t)
	if !HasTypeParam(r.typeOf(t, "// in generic", "[]Box[T]")) {
		t.Errorf("HasTypeParam([]Box[T]) = false")
	}
}

func TestHasTypeParamInMapValue(t *testing.T) {
	r := typecheckR(t)
	if !HasTypeParam(r.typeOf(t, "// in generic", "map[int]T")) {
		t.Errorf("HasTypeParam(map[int]T) = false")
	}
}

// go/types orders an interface's methods by Id, which for an unexported
// method starts with its package path. A path that sorts before an
// exported name puts the unexported method first, and reflect still
// writes the exported one first.
func TestTypeStringPutsExportedMethodsFirst(t *testing.T) {
	a := typecheck(t, "A", "package A\n\ntype I interface{ Z(); a() }\n", nil)
	if got := TypeString(a.typeOf(t, "", "I").Underlying()); got != "interface { Z(); A.a() }" {
		t.Errorf("TypeString = %q, but reflect writes interface { Z(); A.a() }", got)
	}
}
