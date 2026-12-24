//declscope:namespace table
package table

import (
	"go/ast"
	"go/types"
	"maps"
	"strconv"
)

// A kind is what the source knows of a value.
type kind int

const (
	unknown  kind = iota
	null          // nil
	yes           // true
	no            // false
	text          // a string that is known
	some          // a string that isn't empty
	number        // a whole number that is known
	positive      // a number above zero
	bare          // a context without any value of the framework's
	derived       // one that the framework added a value to, but no application
	built         // a struct, or a pointer to one, made on the way
	function      // a function or a method of a value, by its name
	closure       // a function literal
)

// A value is what the source knows of a value: its kind, the text of a string
// or the digits of a number, and the fields of a struct of typ. A field that
// isn't there is zero.
type value struct {
	kind   kind
	text   string
	typ    types.Type
	fields map[string]value
	// fn is a function, and recv what its method was taken of.
	fn   *types.Func
	recv *value
	// lit is a function literal, and in the call that it is written in.
	lit *ast.FuncLit
	in  *walk
	// holds says that the literal uses a struct made on the way.
	holds bool
}

func truth(b bool) value {
	if b {
		return value{kind: yes}
	}

	return value{kind: no}
}

func zero(t types.Type) value {
	if _, ok := t.(*types.TypeParam); ok {
		return value{}
	}
	switch u := t.Underlying().(type) {
	case *types.Pointer, *types.Interface, *types.Signature, *types.Map, *types.Slice, *types.Chan:
		return value{kind: null}
	case *types.Struct:
		return value{kind: built, typ: t}
	case *types.Basic:
		switch {
		case u.Info()&types.IsBoolean != 0:
			return value{kind: no}
		case u.Info()&types.IsString != 0:
			return value{kind: text}
		case u.Info()&types.IsInteger != 0:
			return value{kind: number, text: "0"}
		}
	}

	return value{}
}

// reaches reports whether code that is given v may change a struct made on the
// way.
func (v value) reaches() bool {
	return v.kind == built && unchanging[originOf(v.typ)] == "" || v.kind == closure && v.holds || v.kind == function && v.recv != nil && v.recv.reaches()
}

// originOf is the name of a type, or of what a pointer points to, without its
// type arguments.
func originOf(t types.Type) string {
	if p, ok := t.(*types.Pointer); ok {
		t = p.Elem()
	}
	if named, ok := t.(*types.Named); ok && named.Obj().Pkg() != nil {
		return named.Obj().Pkg().Path() + "." + named.Obj().Name()
	}

	return ""
}

// typed is the type of the field called name of a struct, or nil.
func (v value) typed(name string) types.Type {
	for f := range v.typ.Underlying().(*types.Struct).Fields() {
		if f.Name() == name {
			return f.Type()
		}
	}

	return nil
}

// field is what is known of the field called name of a struct.
func (v value) field(name string) value {
	if f, ok := v.fields[name]; ok {
		return f
	}

	if t := v.typed(name); t != nil {
		return zero(t)
	}

	return value{}
}

// with is v with a field that is another value. It leaves v as it was.
func (v value) with(name string, is value) value {
	v.fields = maps.Clone(v.fields)
	if v.fields == nil {
		v.fields = map[string]value{}
	}
	v.fields[name] = is

	return v
}

// without is v without what is known of a field, in v and in each struct that v
// holds.
func (v value) without(name string) value {
	if v.kind == function && v.recv != nil {
		recv := v.recv.without(name)
		v.recv = &recv
	}
	if v.kind != built {
		return v
	}
	for f := range v.typ.Underlying().(*types.Struct).Fields() {
		if f.Name() == name {
			v = v.with(name, value{})
		} else if is := v.field(f.Name()); is.kind == built {
			v = v.with(f.Name(), is.without(name))
		}
	}

	return v
}

// meet is what is known of a value that is a or b.
func meet(a, b value) value {
	stringy := func(v value) bool { return v.kind == some || v.kind == text && v.text != "" }
	switch {
	case a.kind == built && b.kind == built && types.Identical(a.typ, b.typ):
		for _, v := range []value{a, b} {
			for name := range v.fields {
				a = a.with(name, meet(a.field(name), b.field(name)))
			}
		}
		return a
	case a.kind == function && b.kind == function && a.fn == b.fn && a.recv == nil && b.recv == nil:
		return a
	case a.kind == b.kind && a.kind < built && a.text == b.text:
		return a
	case stringy(a) && stringy(b):
		return value{kind: some}
	case (a.kind == bare || a.kind == derived) && (b.kind == bare || b.kind == derived):
		return value{kind: derived}
	}

	return value{}
}

func same(a, b value) bool {
	if a.kind != b.kind || a.text != b.text || a.fn != b.fn {
		return false
	}
	if a.kind != built {
		return true
	}
	for _, v := range []value{a, b} {
		for name := range v.fields {
			if !same(a.field(name), b.field(name)) {
				return false
			}
		}
	}

	return true
}

// compared is the result of an operator between two values, when both are known
// well enough.
func compared(op string, x, y value) value {
	if x.kind == null {
		x, y = y, x
	}
	equal := op == "=="
	switch {
	case x.kind == number && y.kind == number:
		a, _ := strconv.Atoi(x.text)
		b, _ := strconv.Atoi(y.text)
		switch op {
		case "==":
			return truth(a == b)
		case "!=":
			return truth(a != b)
		case ">":
			return truth(a > b)
		case ">=":
			return truth(a >= b)
		case "<":
			return truth(a < b)
		case "<=":
			return truth(a <= b)
		}
	case x.kind == positive && y.kind == number && y.text == "0":
		return truth(op == ">" || op == ">=" || op == "!=")
	case op != "==" && op != "!=":
	case y.kind == null && x.kind != unknown:
		return truth((x.kind == null) == equal)
	case x.kind == text && y.kind == text:
		return truth((x.text == y.text) == equal)
	case x.kind == some && y.kind == text && y.text == "", y.kind == some && x.kind == text && x.text == "":
		return truth(!equal)
	}

	return value{}
}
