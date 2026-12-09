package schema

import "testing"

const mSource = `package m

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
	m := check(t, "example.com/m", mSource, nil)
	r := NewReader(nil)
	if got := r.Read(m.typeOf(t, "", "Tabled")).Table; got != "" {
		t.Errorf("Tabled's table is %q, but a Reader without constants can't tell what TableName returns", got)
	}
	// reflect names an instance with its type arguments, so its table
	// isn't known.
	if got := r.ModelOf(m.typeOf(t, "", "Box[int]")); got != nil {
		t.Errorf("ModelOf(Box[int]) = %v, want nil", got)
	}
}

func TestEmbedFirst(t *testing.T) {
	m := check(t, "example.com/m", mSource, nil)
	model := NewReader(nil).Read(m.typeOf(t, "", "Addressed"))
	if got := model.EmbedFirst("address"); got != "address_street" {
		t.Errorf(`EmbedFirst("address") = %q, want "address_street"`, got)
	}
	if got := model.EmbedFirst("street"); got != "" {
		t.Errorf(`EmbedFirst("street") = %q, but street names no embed`, got)
	}
}
