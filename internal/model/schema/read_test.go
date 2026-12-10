package schema

import (
	"go/types"
	"testing"
)

const readSource = `package m

type Tabled struct{ ID int64 }

func (Tabled) TableName() string { return "tabled" }

type Address struct{ Street string }

type Addressed struct {
	ID      int64
	Address Address ` + "`db:\",embed\"`" + `
}

type Box[T any] struct{ ID int64 } // in file
`

func TestReaderWithoutConstants(t *testing.T) {
	m := check(t, "example.com/m", readSource, nil)
	r := NewReader(nil)
	if got := r.Read(m.typeOf(t, "", "Tabled")).table; got != "" {
		t.Errorf("Tabled's table is %q, but a Reader without constants can't tell what TableName returns", got)
	}
	// reflect names an instance with its type arguments, so its table
	// isn't known.
	if got := r.ModelOf(m.typeOf(t, "", "Box[int]")); got != nil {
		t.Errorf("ModelOf(Box[int]) = %v, want nil", got)
	}
}

func TestEmbedFirst(t *testing.T) {
	m := check(t, "example.com/m", readSource, nil)
	model := NewReader(nil).Read(m.typeOf(t, "", "Addressed"))
	if got := model.EmbedFirst("address"); got != "address_street" {
		t.Errorf(`EmbedFirst("address") = %q, want "address_street"`, got)
	}
	if got := model.EmbedFirst("street"); got != "" {
		t.Errorf(`EmbedFirst("street") = %q, but street names no embed`, got)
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
		if got := ReadKind(r.typeOf(t, "", c.expr)); got != c.want {
			t.Errorf("ReadKind(%s) = %q, but its reflect.Kind is %q", c.expr, got, c.want)
		}
	}
}

// TestReadReadsEachTypeOnce reads a named type twice, through two
// evaluations of its name, and requires one Model for both.
func TestReadReadsEachTypeOnce(t *testing.T) {
	m := check(t, "example.com/m", readSource, nil)
	r := NewReader(nil)
	first, again := r.Read(m.typeOf(t, "", "Addressed")), r.Read(m.typeOf(t, "", "Addressed"))
	if first == nil || first != again {
		t.Errorf("Read(Addressed) gave %p, then %p, but a Reader reads each type once", first, again)
	}
}

// TestReadersShareNothing reads one type with two Readers whose constants
// differ, as the Readers of two analyzers in one pass could, and requires
// each to read the table its own constants give.
func TestReadersShareNothing(t *testing.T) {
	m := check(t, "example.com/m", readSource, nil)
	tabled := m.typeOf(t, "", "Tabled")
	constant := func(table string) func(*types.Func) (string, bool) {
		return func(*types.Func) (string, bool) { return table, true }
	}
	first, second := NewReader(constant("first")), NewReader(constant("second"))
	a, b := first.Read(tabled), second.Read(tabled)
	if a == b {
		t.Errorf("two Readers gave the same Model %p for Tabled", a)
	}
	if a.table != "first" || b.table != "second" {
		t.Errorf("the Readers read the tables %q and %q, but their constants give first and second", a.table, b.table)
	}
	if got := first.Read(tabled); got != a {
		t.Errorf("the first Reader read Tabled again as %p after the second read it, not %p", got, a)
	}
}
