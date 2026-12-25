package encode

import (
	"fmt"
	"go/types"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"golang.org/x/tools/go/packages"

	"github.com/mpyw/laravel-go-lint/internal/generated"
	"github.com/mpyw/laravel-go-lint/internal/model/schema"
	"github.com/mpyw/laravel-go-lint/internal/random"
)

// encodeMain, which takes the imports of the packages and the types of each,
// gives the zero value of each type to json/v2, and then values with
// something in each pointer, slice, map, and interface.
const encodeMain = `package main

import (
	"encoding/json/v2"
	"errors"
	"math/rand/v2"
	"os"
	"reflect"
	"slices"

%s)

type outcome struct {
	Failed, Always bool
	Type, Reason   string
}

func fill(v reflect.Value, r *rand.Rand, depth int) {
	if !v.CanSet() || depth > 5 {
		return
	}
	switch v.Kind() {
	case reflect.Bool:
		v.SetBool(true)
	case reflect.Int, reflect.Int64:
		v.SetInt(1 + r.Int64N(9))
	case reflect.String:
		v.SetString("x")
	case reflect.Complex64, reflect.Complex128:
		v.SetComplex(1)
	case reflect.Chan:
		v.Set(reflect.MakeChan(v.Type(), 1))
	case reflect.Interface:
		if v.NumMethod() == 0 {
			v.Set(reflect.ValueOf(1))
		}
	case reflect.Pointer:
		if r.IntN(3) > 0 {
			v.Set(reflect.New(v.Type().Elem()))
			fill(v.Elem(), r, depth+1)
		}
	case reflect.Slice:
		v.Set(reflect.MakeSlice(v.Type(), r.IntN(3), 3))
		for i := range v.Len() {
			fill(v.Index(i), r, depth+1)
		}
	case reflect.Array:
		for i := range v.Len() {
			fill(v.Index(i), r, depth+1)
		}
	case reflect.Map:
		v.Set(reflect.MakeMap(v.Type()))
		if r.IntN(3) > 0 {
			elem := reflect.New(v.Type().Elem()).Elem()
			fill(elem, r, depth+1)
			v.SetMapIndex(reflect.Zero(v.Type().Key()), elem)
		}
	case reflect.Struct:
		for i := range v.NumField() {
			fill(v.Field(i), r, depth+1)
		}
	}
}

func main() {
	r := rand.New(rand.NewPCG(1, 2))
	out := []outcome{}
	for _, value := range slices.Concat(%s) {
		var o outcome
		_, err := json.Marshal(value)
		if refused, ok := errors.AsType[*json.SemanticError](err); ok {
			o.Failed, o.Always, o.Type = true, true, refused.GoType.String()
			if refused.Err != nil {
				o.Reason = refused.Err.Error()
			}
		}
		for range 20 {
			filled := reflect.New(reflect.TypeOf(value).Elem())
			fill(filled.Elem(), r, 0)
			if _, err := json.Marshal(filled.Interface()); err == nil {
				o.Always = false
			}
		}
		out = append(out, o)
	}
	if err := json.MarshalWrite(os.Stdout, out); err != nil {
		panic(err)
	}
}
`

// encodeTypes writes struct types that hold one another, G0 and so on.
func encodeTypes(r random.Rand) string {
	pick := func(from ...string) string { return random.Pick(r, from...) }
	var b strings.Builder
	for i := range generatedTypes {
		fmt.Fprintf(&b, "\ntype G%d struct {\n", i)
		used := map[string]bool{}
		for range r.IntN(5) {
			name, typ := pick("A", "B", "C", "D", "a", "b"), ""
			switch k := 11 - r.IntN(12); {
			case k == 0:
				typ = pick("func()", "chan int", "time.Duration", "complex64", "Hidden", "Then")
			case k < 6 && i > 0:
				typ = fmt.Sprintf("G%d", r.IntN(i))
			case k < 8:
				typ = fmt.Sprintf("Box[G%d]", r.IntN(max(i, 1)))
				if i == 0 {
					typ = "Text"
				}
			default:
				typ = pick("string", "int", "any", "time.Time", "[]byte", "ByText", "Seconds", "Box[int]")
			}
			embedded := strings.HasPrefix(typ, "G") && r.OneIn(3)
			switch {
			case embedded:
				name = typ
				typ = pick("", "*") + typ
			default:
				typ = name + " " + pick("", "", "", "*", "[]", "[2]", "[0]", "map[string]", "*[1]", "[1]*") + typ
			}
			if used[name] {
				continue
			}
			used[name] = true
			tag := ""
			switch 21 - r.IntN(22) {
			case 0:
				tag = "-"
			case 1, 2:
				tag = pick("A", "x", "y")
			case 3:
				tag = ",omitzero"
			case 4:
				tag = ",omitempty"
			case 5:
				tag = ",format:iso"
			case 6:
				tag = pick(",string", ",omitempty,string")
			}
			unexported := strings.ToLower(name) == name
			if tag != "" && (r.OneIn(3) || !unexported) && (tag != ",format:iso" || r.OneIn(3)) {
				typ += " `json:\"" + tag + "\"`"
			}
			b.WriteString("\t" + typ + "\n")
		}
		b.WriteString("}\n")
	}

	return b.String()
}

// Each of generatedPackages packages for a seed has generatedTypes types.
const (
	generatedPackages = 20
	generatedTypes    = 15
)

// A shapesPackage is a package of types, those of testdata, and generated ones
// that use them.
type shapesPackage struct {
	src string
	// names are the types to compare, and list declares them as All.
	names []string
	types []types.Type
	list  string
}

// GoString is all that a failure needs, since those of testdata are the same in each.
func (p shapesPackage) GoString() string {
	_, src, _ := strings.Cut(p.src, "\ntype G0 ")

	return "type G0 " + src
}

// shapes gives the package with the types that are generated. It compares
// those, or, when more is empty, those of testdata.
func shapes(t *testing.T, imports generated.Imports, more string) shapesPackage {
	t.Helper()
	src, err := os.ReadFile(filepath.Join("testdata", "shapes", "shapes.go"))
	if err != nil {
		t.Fatal(err)
	}
	p := shapesPackage{src: string(src) + more, list: "package shapes\n\nvar All = []any{\n"}
	scope := imports.Check(t, "example.com/app/shapes", p.src).Types.Scope()
	for _, name := range scope.Names() {
		named, ok := scope.Lookup(name).(*types.TypeName)
		if !ok || strings.HasPrefix(name, "G") != (more != "") {
			continue
		}
		if n, ok := named.Type().(*types.Named); ok && n.TypeParams().Len() > 0 {
			continue
		}
		p.names, p.types = append(p.names, name), append(p.types, named.Type())
		p.list += "\tnew(" + name + "),\n"
	}
	p.list += "}\n"

	return p
}

// encodeImports loads what the types use.
func encodeImports(t *testing.T) generated.Imports {
	t.Helper()

	return generated.Load(t, "encoding/json/jsontext", "sync", "time")
}

// TestFindAgreesWithJSON holds Find to encoding/json/v2, on the types of testdata
// and on generated ones. When Find gives a Failure, the package fails on each value
// of the type, the first time at that type and for that reason. When it gives none,
// the zero value encodes, but for the types called Missed.
func TestFindAgreesWithJSON(t *testing.T) {
	counts := map[string]int{}
	imports := encodeImports(t)
	check := func(packages []shapesPackage, fail random.Fail) {
		files := map[string]string{}
		var list, all strings.Builder
		total := 0
		for i, p := range packages {
			dir := fmt.Sprintf("shapes%d", i)
			files[dir+"/shapes.go"], files[dir+"/all.go"] = p.src, p.list
			fmt.Fprintf(&list, "\t%s \"example.com/app/%s\"\n", dir, dir)
			fmt.Fprintf(&all, "%s.All, ", dir)
			total += len(p.names)
		}
		files["main.go"] = fmt.Sprintf(encodeMain, list.String(), all.String())
		var outcomes []struct {
			Failed, Always bool
			Type, Reason   string
		}
		generated.Run(t, files, &outcomes)
		if len(outcomes) != total {
			t.Fatalf("the program encoded %d of %d types", len(outcomes), total)
		}
		at := 0
		for i, p := range packages {
			wrong := func(format string, args ...any) { fail(i, "%s, in\n%#v", fmt.Sprintf(format, args...), p) }
			for k, name := range p.names {
				got, failure := outcomes[at+k], Find(p.types[k])
				if failure == nil {
					counts["silent"]++
					if missed := strings.HasPrefix(name, "Missed"); got.Failed != missed {
						wrong("Find gives nothing for %s, and json/v2 says %q of %s", name, got.Reason, got.Type)
					}
					continue
				}
				reason := failure.reason
				if isDuration(failure.typ) {
					reason = "no default representation"
				}
				counts[strings.SplitN(reason, " ", 2)[0]]++
				if !got.Always {
					wrong("Find says that %s never encodes, for its field %q, but a value does", name, failure.path)
				} else if want := schema.TypeString(failure.typ); got.Type != want || got.Reason != reason {
					wrong("Find says %q of %s in %s, but json/v2 says %q of %s", reason, want, name, got.Reason, got.Type)
				}
			}
			at += len(p.names)
		}
	}
	check([]shapesPackage{shapes(t, imports, "")}, func(_ int, format string, args ...any) { t.Errorf(format, args...) })
	if t.Failed() {
		return
	}
	random.Batch(t, 3, generatedPackages, func(r random.Rand) shapesPackage { return shapes(t, imports, encodeTypes(r)) }, check)
	t.Logf("outcomes: %v", counts)
	// The first words of the reasons: "" is of a type without a form.
	for _, kind := range []string{"silent", "", "no", "Go", "unexported", "embedded", "invalid"} {
		if counts[kind] < 2 {
			t.Errorf("only %d types end in %q: %v", counts[kind], kind, counts)
		}
	}
}

// TestFindIsSilentOnATypeParameter reads types that a string option, or what they hold,
// fails for some type arguments only.
func TestFindIsSilentOnATypeParameter(t *testing.T) {
	pkgs, err := packages.Load(&packages.Config{Mode: packages.NeedTypes | packages.NeedName | packages.NeedImports}, "./testdata/shapes")
	if err != nil {
		t.Fatal(err)
	}
	for _, name := range []string{"Box", "Quoted"} {
		if failure := Find(pkgs[0].Types.Scope().Lookup(name).Type()); failure != nil {
			t.Errorf("Find gives %+v for %s", failure, name)
		}
	}
}
