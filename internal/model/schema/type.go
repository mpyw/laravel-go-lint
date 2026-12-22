package schema

import (
	"fmt"
	"go/types"
	"slices"
	"strconv"
	"strings"
)

// TypeString writes t as reflect's String does: qualified by package name,
// with byte as uint8, any as interface {}, and the spacing of struct and
// interface literals that reflect gives. Where spell can't tell how reflect
// writes t, it returns its best guess.
func TypeString(t types.Type) string {
	s, _ := typeSpell(t)
	return s
}

// TypeSpellable reports whether TypeString knows how reflect writes t.
func TypeSpellable(t types.Type) bool {
	_, ok := typeSpell(t)
	return ok
}

// TypeWords writes a message, with each types.Type among args as reflect's
// String gives it, and an untyped nil's as <nil>. It returns "" when
// TypeString can't tell that of one.
func TypeWords(format string, args ...any) string {
	words := slices.Clone(args)
	for i, arg := range args {
		if t, ok := arg.(types.Type); ok {
			s, ok := typeSpell(t)
			if !ok {
				return ""
			}
			words[i] = s
		}
	}

	return fmt.Sprintf(format, words...)
}

// typeSpell writes t as reflect's String does, and reports whether it knows
// that reflect writes it so. The compiler writes the string, as its
// NameString, and writes an instance's type arguments as link names, with
// each package's path, which for a command is main. A struct or interface
// literal, or a type declared in a function, is written there in a way spell
// doesn't follow. A type declared in a generic function has a name that spell
// can't tell anywhere, as typeInGeneric says.
func typeSpell(t types.Type) (string, bool) {
	var w typeWriter
	w.typ(t)

	return w.String(), !w.unknown
}

// A typeWriter writes types as the compiler does for reflect. Inside an
// instance's type arguments, it writes link names.
type typeWriter struct {
	strings.Builder
	link    bool
	unknown bool
}

func (w *typeWriter) typ(t types.Type) {
	switch t := types.Unalias(t).(type) {
	case *types.Basic:
		switch t.Kind() {
		case types.UnsafePointer:
			w.WriteString("unsafe.Pointer")
		case types.UntypedNil:
			// A nil has no type to reflect, and %T prints this.
			w.WriteString("<nil>")
		case types.Invalid:
			w.unknown = true
		default:
			// byte and rune are uint8 and int32 to reflect.
			w.WriteString(types.Typ[t.Kind()].Name())
		}
	case *types.Named:
		w.named(t)
	case *types.Pointer:
		w.WriteByte('*')
		w.typ(t.Elem())
	case *types.Slice:
		w.WriteString("[]")
		w.typ(t.Elem())
	case *types.Array:
		w.WriteString("[" + strconv.FormatInt(t.Len(), 10) + "]")
		w.typ(t.Elem())
	case *types.Map:
		w.WriteString("map[")
		w.typ(t.Key())
		w.WriteByte(']')
		w.typ(t.Elem())
	case *types.Chan:
		w.chanType(t)
	case *types.Signature:
		w.WriteString("func")
		w.signature(t)
	case *types.Struct:
		w.structType(t)
	case *types.Interface:
		w.interfaceType(t)
	default:
		// A type parameter, which go/types writes as its bare name. No
		// field or value has another type that reaches here, such as a
		// tuple.
		w.unknown = true
		w.WriteString(types.TypeString(t, nil))
	}
}

// named writes a named type as its package's name and its own, or, in a
// link name, its package's path and its own. An instance's type arguments
// follow in brackets, as link names.
func (w *typeWriter) named(t *types.Named) {
	obj := t.Obj()
	if obj.Pkg() == nil {
		// error and comparable.
		w.WriteString(obj.Name())
		return
	}
	// The link name of a type declared in a function ends in a number that
	// the compiler gives it, which any other name leaves out.
	if obj.Parent() != obj.Pkg().Scope() && (w.link || typeInGeneric(obj)) {
		w.unknown = true
	}
	if w.link {
		w.WriteString(typePathPrefix(typeLinkPath(obj.Pkg())))
	} else {
		w.WriteString(obj.Pkg().Name())
	}
	w.WriteByte('.')
	w.WriteString(obj.Name())
	if t.TypeArgs().Len() == 0 {
		return
	}
	link := w.link
	w.link = true
	w.WriteByte('[')
	for i := range t.TypeArgs().Len() {
		if i > 0 {
			w.WriteByte(',')
		}
		w.typ(t.TypeArgs().At(i))
	}
	w.WriteByte(']')
	w.link = link
}

// typeInGeneric reports whether obj, a type declared in a function, is in one
// with type parameters, of its own or of its receiver. The compiler adds what
// they stand for to the type's name, as in app.row[int], also when they are
// blank, and when the type is in a closure or doesn't mention them
// (cmd/compile/internal/noder: withTParams in writer.go, mangle in reader.go,
// Go 1.27.3). Any other function adds nothing: neither its own name, nor a
// number that tells two types of one name apart.
//
// A closure outside any function has no type parameters. A function named _
// isn't found, and never runs. Neither is one of an imported package, but
// nothing there can give away a type that a function declares.
func typeInGeneric(obj *types.TypeName) bool {
	holds := func(fn *types.Func) bool {
		sig := fn.Signature()
		if sig.TypeParams().Len() == 0 && sig.RecvTypeParams().Len() == 0 {
			return false
		}
		for s := obj.Parent(); s != nil; s = s.Parent() {
			if s == fn.Scope() {
				return true
			}
		}

		return false
	}
	scope := obj.Pkg().Scope()
	for _, name := range scope.Names() {
		switch o := scope.Lookup(name).(type) {
		case *types.Func:
			if holds(o) {
				return true
			}
		case *types.TypeName:
			if n, ok := o.Type().(*types.Named); ok && slices.ContainsFunc(slices.Collect(n.Methods()), holds) {
				return true
			}
		}
	}

	return false
}

func (w *typeWriter) chanType(t *types.Chan) {
	switch t.Dir() {
	case types.RecvOnly:
		w.WriteString("<-chan ")
		w.typ(t.Elem())
	case types.SendOnly:
		w.WriteString("chan<- ")
		w.typ(t.Elem())
	default:
		w.WriteString("chan ")
		if e, ok := types.Unalias(t.Elem()).(*types.Chan); ok && e.Dir() == types.RecvOnly {
			w.WriteByte('(')
			w.typ(e)
			w.WriteByte(')')
			return
		}
		w.typ(t.Elem())
	}
}

// signature writes a function's parameters and results, without names.
func (w *typeWriter) signature(sig *types.Signature) {
	w.WriteByte('(')
	for i := range sig.Params().Len() {
		if i > 0 {
			w.WriteString(", ")
		}
		p := sig.Params().At(i).Type()
		if s, ok := p.(*types.Slice); ok && sig.Variadic() && i == sig.Params().Len()-1 {
			w.WriteString("...")
			p = s.Elem()
		}
		w.typ(p)
	}
	w.WriteByte(')')
	switch n := sig.Results().Len(); n {
	case 0:
	case 1:
		w.WriteByte(' ')
		w.typ(sig.Results().At(0).Type())
	default:
		w.WriteString(" (")
		for i := range n {
			if i > 0 {
				w.WriteString(", ")
			}
			w.typ(sig.Results().At(i).Type())
		}
		w.WriteByte(')')
	}
}

func (w *typeWriter) structType(t *types.Struct) {
	// A link name writes field names and embedded fields its own way.
	if w.link {
		w.unknown = true
	}
	w.WriteString("struct {")
	for i := range t.NumFields() {
		if i > 0 {
			w.WriteByte(';')
		}
		w.WriteByte(' ')
		f := t.Field(i)
		if !f.Embedded() {
			w.WriteString(f.Name() + " ")
		}
		w.typ(f.Type())
		if tag := t.Tag(i); tag != "" {
			w.WriteString(" " + strconv.Quote(tag))
		}
	}
	if t.NumFields() > 0 {
		w.WriteByte(' ')
	}
	w.WriteByte('}')
}

// interfaceType writes an interface's methods in the compiler's order:
// exported ones first, each group by name, and unexported ones of the same
// name by package path.
func (w *typeWriter) interfaceType(t *types.Interface) {
	if t.NumMethods() == 0 {
		w.WriteString("interface {}")
		return
	}
	// A link name qualifies unexported methods by path.
	if w.link {
		w.unknown = true
	}
	// go/types orders methods as reflect does: exported first, then by
	// name, then by package path.
	w.WriteString("interface {")
	for i := range t.NumMethods() {
		m := t.Method(i)
		if i > 0 {
			w.WriteByte(';')
		}
		w.WriteByte(' ')
		if !m.Exported() {
			w.WriteString(m.Pkg().Name() + ".")
		}
		w.WriteString(m.Name())
		w.signature(m.Signature())
	}
	w.WriteString(" }")
}

// typeLinkPath is the path that the go command compiles pkg with, which its
// link names hold: main for a command, whatever its import path
// ($GOROOT/src/cmd/go/internal/work/gc.go:45, Go 1.27.3). The command's own
// tests, and a plugin, are compiled with another path, so their messages
// differ from the command's.
func typeLinkPath(pkg *types.Package) string {
	if pkg.Name() == "main" {
		return "main"
	}

	return pkg.Path()
}

// typePathPrefix mirrors the linker's PathToPrefix, which escapes a package
// path for link names: control characters, spaces, %, ", non-ASCII bytes,
// and dots after the last slash.
func typePathPrefix(path string) string {
	slash := strings.LastIndex(path, "/")
	var b strings.Builder
	for i := range len(path) {
		c := path[i]
		if c <= ' ' || (c == '.' && i > slash) || c == '%' || c == '"' || c >= 0x7F {
			const hex = "0123456789abcdef"
			b.WriteByte('%')
			b.WriteByte(hex[c>>4])
			b.WriteByte(hex[c&0xF])
			continue
		}
		b.WriteByte(c)
	}

	return b.String()
}

// HasTypeParam reports whether t mentions a type parameter, so that what
// it is depends on an instantiation the analysis doesn't see.
func HasTypeParam(t types.Type) bool {
	return hasTypeParamIn(t, map[types.Type]bool{})
}

// hasTypeParamIn is HasTypeParam, which looks into the fields of a type
// declared inside a generic function, as in type row struct{ Owner *T }.
func hasTypeParamIn(t types.Type, seen map[types.Type]bool) bool {
	if seen[t] {
		return false
	}
	seen[t] = true
	switch t := types.Unalias(t).(type) {
	case *types.TypeParam:
		return true
	case *types.Named:
		for a := range t.TypeArgs().Types() {
			if hasTypeParamIn(a, seen) {
				return true
			}
		}
		return hasTypeParamIn(t.Underlying(), seen)
	case *types.Struct:
		for f := range t.Fields() {
			if hasTypeParamIn(f.Type(), seen) {
				return true
			}
		}
	case *types.Pointer:
		return hasTypeParamIn(t.Elem(), seen)
	case *types.Slice:
		return hasTypeParamIn(t.Elem(), seen)
	case *types.Array:
		return hasTypeParamIn(t.Elem(), seen)
	case *types.Map:
		return hasTypeParamIn(t.Key(), seen) || hasTypeParamIn(t.Elem(), seen)
	}

	return false
}

//declscope:shared // embed.go, relation.go, column.go and read.go tell struct types apart with it
func isStructType(t types.Type) bool {
	_, ok := t.Underlying().(*types.Struct)
	return ok
}

//declscope:shared // embed.go and column.go keep time.Time a column, not an embed
func isTimeType(t types.Type) bool {
	n, ok := types.Unalias(t).(*types.Named)
	return ok && n.Obj().Pkg() != nil && n.Obj().Pkg().Path() == "time" && n.Obj().Name() == "Time"
}

// typeName mirrors reflect's Type.Name: a named type's name, with an
// instance's type arguments, or "".
//
//declscope:shared // read.go and column.go name models as the framework's messages do
func typeName(t types.Type) string {
	n, ok := types.Unalias(t).(*types.Named)
	if !ok {
		return ""
	}
	if n.Obj().Pkg() == nil {
		return n.Obj().Name()
	}

	// TypeString writes the package's name, a dot, and the type's name.
	return TypeString(n)[len(n.Obj().Pkg().Name())+1:]
}
