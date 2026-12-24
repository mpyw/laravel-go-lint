package decode

import (
	"encoding/json"
	"fmt"
	"go/types"
	"math/rand/v2"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"golang.org/x/tools/go/packages"

	"github.com/mpyw/laravel-go-lint/internal/json/encode"
	"github.com/mpyw/laravel-go-lint/internal/model/schema"
)

// decodeMain encodes values of each type with json/v2, and decodes them again: the zero
// value, and then values with something in each pointer, slice, and map.
const decodeMain = `package main

import (
	"encoding/json/v2"
	"errors"
	"fmt"
	"math/rand/v2"
	"os"
	"reflect"

	"shapes/shapes"
)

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
		panic(fmt.Sprintf("%T doesn't encode: %v", value, err))
	}

	return json.Unmarshal(data, reflect.New(reflect.TypeOf(value).Elem()).Interface())
}

func main() {
	r := rand.New(rand.NewPCG(1, 2))
	out := []outcome{}
	for _, value := range shapes.All {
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

// decodeTypes writes n struct types that hold one another, G0 and so on.
func decodeTypes(r *rand.Rand, n int) string {
	pick := func(from ...string) string { return from[r.IntN(len(from))] }
	var b strings.Builder
	b.WriteString("package shapes\n\nimport \"time\"\n\nvar _ time.Time\n")
	for i := range n {
		fmt.Fprintf(&b, "\ntype G%d struct {\n\tID int\n", i)
		used := map[string]bool{}
		for range r.IntN(4) {
			name, typ := pick("A", "B", "C", "D"), ""
			tag := pick("", "", "", "", strings.ToLower(name), "-", ",omitzero")
			switch k := r.IntN(12); {
			case k < 3:
				typ = pick("Level", "Sign", "Place", "Titles", "Blank")
			case k < 7 && i > 0:
				typ = fmt.Sprintf("G%d", r.IntN(i))
				if r.IntN(3) == 0 {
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

// decodeModule writes a module in dir with the package shapes of testdata, to which it
// adds the generated types of each seed. It returns those of its types that encode, in
// order, which the package lists as pointers in All.
func decodeModule(t *testing.T, dir string, seed uint64) (names []string, found []types.Type) {
	t.Helper()
	write := func(name, src string) {
		if err := os.WriteFile(filepath.Join(dir, name), []byte(src), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	shapes, err := os.ReadFile(filepath.Join("testdata", "shapes", "shapes.go"))
	if err != nil {
		t.Fatal(err)
	}
	if err := os.Mkdir(filepath.Join(dir, "shapes"), 0o700); err != nil {
		t.Fatal(err)
	}
	write("go.mod", "module shapes\n\ngo 1.27.0\n")
	write("shapes/shapes.go", string(shapes))
	write("shapes/generated.go", decodeTypes(rand.New(rand.NewPCG(seed, 15)), 300))
	config := &packages.Config{Mode: packages.NeedTypes | packages.NeedName | packages.NeedSyntax | packages.NeedTypesInfo | packages.NeedImports, Dir: dir, Env: append(os.Environ(), "GOPROXY=off")}
	pkgs, err := packages.Load(config, "./shapes")
	if err != nil {
		t.Fatal(err)
	}
	if len(pkgs) != 1 || len(pkgs[0].Errors) > 0 {
		t.Fatalf("loading the generated package: %v", pkgs[0].Errors)
	}
	scope := pkgs[0].Types.Scope()
	all := "package shapes\n\nvar All = []any{\n"
	for _, name := range scope.Names() {
		named, ok := scope.Lookup(name).Type().(*types.Named)
		if !ok || named.TypeParams().Len() > 0 || types.IsInterface(named) || encode.Find(named) != nil {
			continue
		}
		names, found = append(names, name), append(found, named)
		all += "\tnew(" + name + "),\n"
	}
	write("shapes/all.go", all+"}\n")
	write("main.go", decodeMain)

	return names, found
}

// TestFindAgreesWithJSON holds Find to encoding/json/v2, on the types of testdata and on
// generated ones. When Find gives a Failure, no value that the package encodes decodes,
// and the first that fails is that type. When it gives none, the zero value decodes, but
// for the types called Missed.
func TestFindAgreesWithJSON(t *testing.T) {
	counts := map[string]int{}
	for seed := range uint64(3) {
		dir := t.TempDir()
		names, found := decodeModule(t, dir, seed)
		cmd := exec.Command("go", "run", ".")
		cmd.Dir, cmd.Env, cmd.Stderr = dir, append(os.Environ(), "GOPROXY=off"), os.Stderr
		out, err := cmd.Output()
		if err != nil {
			t.Fatalf("the generated program failed: %v", err)
		}
		var outcomes []struct {
			Failed, Always bool
			Type           string
		}
		if err := json.Unmarshal(out, &outcomes); err != nil {
			t.Fatal(err)
		}
		if len(outcomes) != len(names) {
			t.Fatalf("the program decoded %d of %d types", len(outcomes), len(names))
		}
		for i, name := range names {
			got, failure := outcomes[i], Find(found[i])
			if failure == nil {
				counts["silent"]++
				if missed := strings.HasPrefix(name, "Missed"); got.Failed != missed {
					t.Errorf("seed %d: Find gives nothing for %s, and json/v2 fails at %s", seed, name, got.Type)
				}
				continue
			}
			kind := "itself"
			if failure.Path != "" {
				kind = "inside"
			}
			counts[kind]++
			if !got.Always {
				t.Errorf("seed %d: Find says that %s never decodes, for its field %q, but a value does", seed, name, failure.Path)
			} else if want := schema.TypeString(failure.Type); got.Type != want {
				t.Errorf("seed %d: Find says that %s fails at %s, but json/v2 fails at %s", seed, name, want, got.Type)
			}
		}
	}
	t.Logf("outcomes: %v", counts)
	for kind, least := range map[string]int{"silent": 100, "itself": 9, "inside": 100} {
		if counts[kind] < least {
			t.Errorf("only %d types are %s: %v", counts[kind], kind, counts)
		}
	}
}
