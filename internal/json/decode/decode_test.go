package decode

import (
	"fmt"
	"go/types"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/mpyw/laravel-go-lint/internal/generated"
	"github.com/mpyw/laravel-go-lint/internal/json/encode"
	"github.com/mpyw/laravel-go-lint/internal/model/schema"
	"github.com/mpyw/laravel-go-lint/internal/random"
)

// decodeMain, which takes the imports of the packages and the types of each,
// encodes values of each type with json/v2, and decodes them again: the zero
// value, and then values with something in each pointer, slice, and map.
const decodeMain = `package main

import (
	"encoding/json/v2"
	"errors"
	"fmt"
	"math/rand/v2"
	"os"
	"reflect"
	"slices"

%s)

type outcome struct {
	Failed, Always bool
	Type           string
}

func fill(v reflect.Value, r *rand.Rand, depth int) {
	if !v.CanSet() || depth > 5 {
		return
	}
	switch v.Kind() {
	case reflect.Int:
		v.SetInt(r.Int64N(9))
	case reflect.String:
		v.SetString("x")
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

// back encodes what value points to, and returns the error of decoding it.
func back(value any) error {
	data, err := json.Marshal(value)
	if err != nil {
		panic(fmt.Sprintf("%%T doesn't encode: %%v", value, err))
	}

	return json.Unmarshal(data, reflect.New(reflect.TypeOf(value).Elem()).Interface())
}

func main() {
	r := rand.New(rand.NewPCG(1, 2))
	out := []outcome{}
	for _, value := range slices.Concat(%s) {
		var o outcome
		if refused, ok := errors.AsType[*json.SemanticError](back(value)); ok {
			o = outcome{true, true, refused.GoType.String()}
		}
		for range 20 {
			filled := reflect.New(reflect.TypeOf(value).Elem())
			fill(filled.Elem(), r, 0)
			if back(filled.Interface()) == nil {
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

// decodeTypes writes struct types that hold one another, G0 and so on.
func decodeTypes(r random.Rand) string {
	pick := func(from ...string) string { return random.Pick(r, from...) }
	var b strings.Builder
	for i := range generatedTypes {
		fmt.Fprintf(&b, "\ntype G%d struct {\n\tID int\n", i)
		used := map[string]bool{}
		for range r.IntN(4) {
			name, typ := pick("A", "B", "C", "D"), ""
			tag := pick("", "", "", "", strings.ToLower(name), "-", ",omitzero")
			switch k := 11 - r.IntN(12); {
			case k < 3:
				typ = pick("Level", "Sign", "Place", "Titles", "Blank")
			case k < 7 && i > 0:
				typ = fmt.Sprintf("G%d", r.IntN(i))
				if r.OneIn(3) {
					name, tag = typ, ""
				}
			case k < 8 && i > 0:
				typ = fmt.Sprintf("Box[G%d]", r.IntN(i))
			case k < 9:
				typ, tag = "Level", ",string"
			default:
				typ = pick("string", "int", "any", "time.Time", "Word", "Blob", "ReadsText", "OnlyReadsJSON", "OnlyReadsFrom", "WritesJSON", "Sender", "OtherText")
			}
			if used[name] {
				continue
			}
			used[name] = true
			switch {
			case name == typ:
				b.WriteString("\t" + pick("", "*") + typ)
			case tag == ",string":
				b.WriteString("\t" + name + " " + typ)
			default:
				b.WriteString("\t" + name + " " + pick("", "", "", "*", "[]", "[2]", "[0]", "map[string]") + typ)
			}
			if tag != "" {
				b.WriteString(" `json:\"" + tag + "\"`")
			}
			b.WriteString("\n")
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

// shapes gives the package with the types that are generated. It compares those that
// encode, or, when more is empty, those of testdata.
func shapes(t *testing.T, imports generated.Imports, more string) shapesPackage {
	t.Helper()
	src, err := os.ReadFile(filepath.Join("testdata", "shapes", "shapes.go"))
	if err != nil {
		t.Fatal(err)
	}
	p := shapesPackage{src: string(src) + more, list: "package shapes\n\nvar All = []any{\n"}
	scope := imports.Check(t, "example.com/app/shapes", p.src).Types.Scope()
	for _, name := range scope.Names() {
		named, ok := scope.Lookup(name).Type().(*types.Named)
		if !ok || strings.HasPrefix(name, "G") != (more != "") || named.TypeParams().Len() > 0 || types.IsInterface(named) || encode.Find(named) != nil {
			continue
		}
		p.names, p.types = append(p.names, name), append(p.types, named)
		p.list += "\tnew(" + name + "),\n"
	}
	p.list += "}\n"

	return p
}

// decodeImports loads what the types use.
func decodeImports(t *testing.T) generated.Imports {
	t.Helper()

	return generated.Load(t, "encoding/json/jsontext", "strconv", "time")
}

// TestFindAgreesWithJSON holds Find to encoding/json/v2, on the types of testdata and on
// generated ones. When Find gives a Failure, no value that the package encodes decodes,
// and the first that fails is that type. When it gives none, the zero value decodes, but
// for the types called Missed.
func TestFindAgreesWithJSON(t *testing.T) {
	counts := map[string]int{}
	imports := decodeImports(t)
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
		files["main.go"] = fmt.Sprintf(decodeMain, list.String(), all.String())
		var outcomes []struct {
			Failed, Always bool
			Type           string
		}
		generated.Run(t, files, &outcomes)
		if len(outcomes) != total {
			t.Fatalf("the program decoded %d of %d types", len(outcomes), total)
		}
		at := 0
		for i, p := range packages {
			wrong := func(format string, args ...any) { fail(i, "%s, in\n%#v", fmt.Sprintf(format, args...), p) }
			for k, name := range p.names {
				got, failure := outcomes[at+k], Find(p.types[k])
				if failure == nil {
					counts["silent"]++
					if missed := strings.HasPrefix(name, "Missed"); got.Failed != missed {
						wrong("Find gives nothing for %s, and json/v2 fails at %s", name, got.Type)
					}
					continue
				}
				kind := "itself"
				if failure.Path != "" {
					kind = "inside"
				}
				counts[kind]++
				if !got.Always {
					wrong("Find says that %s never decodes, for its field %q, but a value does", name, failure.Path)
				} else if want := schema.TypeString(failure.Type); got.Type != want {
					wrong("Find says that %s fails at %s, but json/v2 fails at %s", name, want, got.Type)
				}
			}
			at += len(p.names)
		}
	}
	check([]shapesPackage{shapes(t, imports, "")}, func(_ int, format string, args ...any) { t.Errorf(format, args...) })
	if t.Failed() {
		return
	}
	random.Batch(t, 3, generatedPackages, func(r random.Rand) shapesPackage { return shapes(t, imports, decodeTypes(r)) }, check)
	t.Logf("outcomes: %v", counts)
	for kind, least := range map[string]int{"silent": 100, "itself": 9, "inside": 100} {
		if counts[kind] < least {
			t.Errorf("only %d types are %s: %v", counts[kind], kind, counts)
		}
	}
}
