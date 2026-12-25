//go:build schemaoracle

// The oracle holds pointer.go's lookup to the framework, so it joins its
// namespace.
//
//declscope:namespace form

package form

import (
	"fmt"
	"go/token"
	"go/types"
	"runtime"
	"slices"
	"strings"
	"testing"

	"github.com/mpyw/laravel-go-lint/internal/generated"
	"github.com/mpyw/laravel-go-lint/internal/model/schema"
	"github.com/mpyw/laravel-go-lint/internal/random"
)

// lookupCircle is what a case that Finite stops panics with.
const lookupCircle = "the embedded pointers lead around in a circle"

const lookupMain = `package main

import (
	"encoding/json"
	"fmt"
	"os"
	"slices"

%s)

func panicOf(run func()) (message string) {
	defer func() {
		if r := recover(); r != nil {
			message = fmt.Sprint(r)
		}
	}()
	run()

	return ""
}

func main() {
	out := []string{}
	for i, run := range slices.Concat(%s) {
		out = append(out, panicOf(func() { run(uint64(i)) }))
	}
	_ = json.NewEncoder(os.Stdout).Encode(out)
}
`

// lookupWorld fills the variables of a case, so that no pointer to a struct
// that is close to them is nil, and so that many lead to a part of a variable,
// or to the same value as another.
const lookupWorld = `package forms

import (
	"math/rand/v2"
	"reflect"
	"slices"
	"strings"
	"time"
	"unsafe"

	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
)

var _ time.Time

const circle = "` + lookupCircle + `"

type World struct {
	r *rand.Rand
	// structs are pointers to the structs made so far, by their type.
	structs map[reflect.Type][]reflect.Value
	left    int
}

func NewWorld(seed uint64) *World {
	return &World{rand.New(rand.NewPCG(seed, 43)), map[reflect.Type][]reflect.Value{}, 500}
}

// Fill points the pointers in the variables somewhere.
func (w *World) Fill(vars ...any) {
	for _, p := range vars {
		w.gather(reflect.ValueOf(p).Elem())
	}
	for _, p := range vars {
		w.point(reflect.ValueOf(p).Elem(), 0)
	}
}

// Pick returns a value of type T: one that a variable or a pointer holds, or
// one of its own.
func Pick[T any](w *World) *T {
	if made := w.structs[reflect.TypeFor[*T]()]; len(made) > 0 && w.r.IntN(4) > 0 {
		return made[w.r.IntN(len(made))].Interface().(*T)
	}
	p := new(T)
	w.Fill(p)

	return p
}

// parts are the fields of a struct, or the elements of an array, unexported
// ones included.
func parts(v reflect.Value) []reflect.Value {
	var out []reflect.Value
	switch v.Kind() {
	case reflect.Struct:
		if path := v.Type().PkgPath(); path != "" && path != "go.laravel.com/validation" && !strings.Contains(path, "/app/forms") {
			return nil
		}
		for i := range v.NumField() {
			out = append(out, v.Field(i))
		}
	case reflect.Array:
		for i := range v.Len() {
			out = append(out, v.Index(i))
		}
	}
	for i, p := range out {
		out[i] = reflect.NewAt(p.Type(), unsafe.Pointer(p.UnsafeAddr())).Elem()
	}

	return out
}

// Finite stops the case when the embedded pointers of the form that p points to
// lead around in a circle. validation.For walks around most such circles until
// the memory is full.
func Finite[T any](p *T) *T {
	visits := 0
	var visit func(v reflect.Value, inside []any)
	visit = func(v reflect.Value, inside []any) {
		if visits++; visits > 100000 {
			panic(circle)
		}
		for i, part := range parts(v) {
			if v.Kind() == reflect.Struct && v.Type().Field(i).Anonymous && part.Kind() == reflect.Pointer && !part.IsNil() {
				if slices.Contains(inside, part.Interface()) {
					panic(circle)
				}
				visit(part.Elem(), append(slices.Clip(inside), part.Interface()))
				continue
			}
			visit(part, inside)
		}
	}
	visit(reflect.ValueOf(p).Elem(), []any{p})

	return p
}

func (w *World) gather(v reflect.Value) {
	if v.Kind() == reflect.Struct {
		w.structs[v.Addr().Type()] = append(w.structs[v.Addr().Type()], v.Addr())
	}
	for _, p := range parts(v) {
		w.gather(p)
	}
}

func (w *World) point(v reflect.Value, depth int) {
	if v.Kind() == reflect.Pointer {
		made := w.structs[v.Type()]
		switch {
		case len(made) > 0 && w.r.IntN(3) == 0:
			v.Set(made[w.r.IntN(len(made))])
		case depth < 4 && w.left > 0:
			w.left--
			p := reflect.New(v.Type().Elem())
			w.gather(p.Elem())
			w.point(p.Elem(), depth+1)
			v.Set(p)
		}
	}
	for _, p := range parts(v) {
		w.point(p, depth)
	}
}

`

// A lookup is a case of a field pointer: the form it is given with, and the
// variable and the way that the source gives.
type lookup struct {
	form  Target
	v     *types.Var
	index []int
	src   string
}

// lookups writes the cases of a package.
type lookups struct {
	r     random.Rand
	pkg   *types.Package
	cases []lookup
}

func (l *lookups) variable(name string, t types.Type) *types.Var {
	return types.NewVar(token.NoPos, l.pkg, name, t)
}

// steps goes from a variable of type t to a random field: the source of the
// way, its index, and the field's type. When part is set, it crosses no
// pointer, and ends at a struct of the generated package.
func (l *lookups) steps(t types.Type, part bool) (src string, index []int, end types.Type) {
	end = t
	at, way := "", []int(nil)
	for len(way) < 5 && (len(way) == 0 && l.r.IntN(20) > 0 || l.r.IntN(3) > 0) {
		if !part {
			t = deref(t)
		}
		st, ok := t.Underlying().(*types.Struct)
		if !ok {
			break
		}
		var open []int
		for i := range st.NumFields() {
			if f := st.Field(i); f.Exported() || f.Pkg() == l.pkg {
				open = append(open, i)
			}
		}
		if len(open) == 0 {
			break
		}
		i := open[l.r.IntN(len(open))]
		at, way, t = at+"."+st.Field(i).Name(), append(slices.Clip(way), i), st.Field(i).Type()
		if n, ok := types.Unalias(t).(*types.Named); !part || ok && n.Obj().Pkg() == l.pkg && isStruct(t) {
			src, index, end = at, way, t
		}
	}

	return src, index, end
}

// add writes a case of each way to give a pointer with a form of type t.
func (l *lookups) add(t types.Type, all []types.Type) {
	// near is a type that the form may hold, or any other form.
	near := func() types.Type {
		if _, index, end := l.steps(t, true); len(index) > 0 && l.r.IntN(3) > 0 {
			return end
		}
		return all[l.r.IntN(len(all))]
	}
	name := func(t types.Type) string {
		return types.TypeString(t, func(p *types.Package) string {
			if p == l.pkg {
				return ""
			}
			return p.Name()
		})
	}
	field := func(form Target, v *types.Var, setup string) {
		src, index, _ := l.steps(v.Type(), false)
		target := "f"
		if form.Value {
			target = "&f"
		}
		l.cases = append(l.cases, lookup{form, v, index, fmt.Sprintf("%s\n\t\t_ = validation.For(Finite(%s), rule.Field(&%s%s, rule.Each()))", setup, target, v.Name(), src)})
	}
	value := Target{l.variable("f", t), true, t}
	pointer := Target{l.variable("f", types.NewPointer(t)), false, t}
	for range 5 {
		field(value, value.Var, fmt.Sprintf("var f %s\n\t\tw.Fill(&f)", name(t)))
		field(pointer, pointer.Var, fmt.Sprintf("f := new(%s)\n\t\tw.Fill(f)", name(t)))
	}
	g := near()
	field(value, l.variable("g", g), fmt.Sprintf("var f %s\n\t\tvar g %s\n\t\tw.Fill(&f, &g)", name(t), name(g)))
	g = near()
	field(value, l.variable("g", types.NewPointer(g)), fmt.Sprintf("var f %s\n\t\tw.Fill(&f)\n\t\tg := Pick[%s](w)", name(t), name(g)))
	g = near()
	field(pointer, l.variable("g", types.NewPointer(g)), fmt.Sprintf("f := new(%s)\n\t\tw.Fill(f)\n\t\tg := Pick[%s](w)", name(t), name(g)))
	// The form is a part of a variable.
	src, _, part := l.steps(t, true)
	if !schema.TypeSpellable(part) {
		return
	}
	field(Target{l.variable("f", types.NewPointer(part)), false, part}, l.variable("g", t), fmt.Sprintf("var g %s\n\t\tw.Fill(&g)\n\t\tf := &g%s", name(t), src))
}

// source declares the cases as the generated package's Lookups.
func (l *lookups) source() string {
	var b strings.Builder
	b.WriteString(lookupWorld + "var Lookups = []func(uint64){\n")
	for _, c := range l.cases {
		fmt.Fprintf(&b, "\tfunc(seed uint64) {\n\t\tw := NewWorld(seed)\n\t\t%s\n\t},\n", c.src)
	}
	b.WriteString("}\n")

	return b.String()
}

// A lookupPackage is a package of forms, and the cases of pointers to them.
type lookupPackage struct {
	genPackage
	lookups
}

// lookupsOf draws a package of forms, reads its types, and writes the cases.
func lookupsOf(t *testing.T, imports generated.Imports, r random.Rand) lookupPackage {
	t.Helper()
	p := lookupPackage{genFormsOf(r, map[string]int{}), lookups{r: r}}
	var all []types.Type
	for i, typ := range p.types(t, imports) {
		if f := p.forms[i]; f.name == f.instance {
			p.pkg = typ.(*types.Named).Obj().Pkg()
			all = append(all, typ)
		}
	}
	for _, form := range all {
		p.add(form, all)
	}

	return p
}

// lookupKinds are parts of the framework's refusals, by a name of each.
var lookupKinds = map[string]string{
	"JSON name ":                        "path syntax",
	"cannot reference a field through ": "past a pointer",
	"cannot reference subfield ":        "in a scalar",
	" does not point to ":               "outside",
	" is ambiguous ":                    "ambiguous",
	" refers to an unexported ":         "no field",
}

func lookupKind(message string) string {
	for part, kind := range lookupKinds {
		if strings.Contains(message, part) {
			return kind
		}
	}

	return "taken"
}

// TestLookupAgreesWithTheFramework gives generated field pointers to
// validation.For, of a form and of other variables, whose pointers lead
// anywhere, also into the form. It holds what Lookup says to what For does:
//
//   - A refusal is the panic, whole.
//   - A field is one that For takes. The rule.Each on it panics exactly when
//     Item says so, and then names the field's path and type.
//   - When Lookup can't tell, it says nothing. For refuses some of these
//     pointers, and takes others.
//
// A case whose pointer goes past a nil pointer never gets to the framework, and
// Finite keeps those from it that it never ends on.
func TestLookupAgreesWithTheFramework(t *testing.T) {
	seeds, imports := oracleSeeds(), genImports(t)
	counts := map[string]int{}
	sizes := types.SizesFor("gc", runtime.GOARCH)
	draw := func(r random.Rand) lookupPackage { return lookupsOf(t, imports, r) }
	random.Batch(t, seeds, genPackages, draw, func(drawn []lookupPackage, fail random.Fail) {
		var packages []genPackage
		sources := map[string]string{}
		type placed struct {
			lookup
			pkg int
		}
		var cases []placed
		for i, p := range drawn {
			packages = append(packages, p.genPackage)
			sources[p.src] = p.source()
			for _, c := range p.cases {
				cases = append(cases, placed{c, i})
			}
		}
		var framework []string
		oracleRun(t, packages, func(p genPackage) string { return sources[p.src] }, lookupMain, "Lookups", &framework)
		if len(framework) != len(cases) {
			t.Fatalf("the program ran %d of %d cases", len(framework), len(cases))
		}
		for i, c := range cases {
			got, isPanic := strings.CutPrefix(framework[i], "validation: ")
			if strings.HasPrefix(got, "runtime error: ") {
				counts["nil"]++
				continue
			}
			if got == lookupCircle {
				counts["circle"]++
				continue
			}
			if got != "" && !isPanic {
				t.Fatalf("a case panics with %q:\n\t\t%s", got, c.src)
			}
			field, refusal, _ := c.form.Lookup(sizes, c.v, c.index)
			want := refusal
			switch {
			case field != nil:
				counts["field"]++
				if _, refused := Item(field.Type); refused {
					want = fmt.Sprintf("rule.Each on %s.%s requires a slice, array, or map field, not %s", schema.TypeString(c.form.Type), field.Path, schema.TypeString(field.Type))
				}
			case refusal == "":
				counts["unsure, and "+lookupKind(got)]++
				continue
			default:
				counts[lookupKind(refusal)]++
			}
			if got != want {
				fail(c.pkg, "the lookup gives %q, but the framework says %q, of\n\t\t%s\nin\n%s", want, got, c.src, packages[c.pkg].src)
			}
		}
	})
	genFloor(t, seeds, counts, "field", "path syntax", "past a pointer", "in a scalar", "outside", "no field",
		"unsure, and taken", "unsure, and no field")
}
