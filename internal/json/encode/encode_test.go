package encode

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

	"github.com/mpyw/laravel-go-lint/internal/model/schema"
)

// encodeMain gives the zero value of each type to json/v2, and then values with
// something in each pointer, slice, map, and interface.
const encodeMain = `package main

import (
	"encoding/json/v2"
	"errors"
	"math/rand/v2"
	"os"
	"reflect"

	"shapes/shapes"
)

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
	for _, value := range shapes.All {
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

// encodeTypes writes n struct types that hold one another, G0 and so on.
func encodeTypes(r *rand.Rand, n int) string {
	pick := func(from ...string) string { return from[r.IntN(len(from))] }
	var b strings.Builder
	b.WriteString("package shapes\n\nimport \"time\"\n\nvar _ time.Time\n")
	for i := range n {
		fmt.Fprintf(&b, "\ntype G%d struct {\n", i)
		used := map[string]bool{}
		for range r.IntN(5) {
			name, typ := pick("A", "B", "C", "D", "a", "b"), ""
			switch k := r.IntN(12); {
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
			embedded := strings.HasPrefix(typ, "G") && r.IntN(3) == 0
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
			switch r.IntN(22) {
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
			if tag != "" && (r.IntN(3) == 0 || !unexported) && (tag != ",format:iso" || r.IntN(3) == 0) {
				typ += " `json:\"" + tag + "\"`"
			}
			b.WriteString("\t" + typ + "\n")
		}
		b.WriteString("}\n")
	}

	return b.String()
}

// encodeModule writes a module in dir with the package shapes of testdata, to which
// it adds the generated types of each seed. It returns the types, in order, which
// the package lists as pointers in All.
func encodeModule(t *testing.T, dir string, seed uint64) (names []string, found []types.Type) {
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
	write("shapes/generated.go", encodeTypes(rand.New(rand.NewPCG(seed, 15)), 300))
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
		named, ok := scope.Lookup(name).(*types.TypeName)
		if !ok {
			continue
		}
		if n, ok := named.Type().(*types.Named); ok && n.TypeParams().Len() > 0 {
			continue
		}
		names, found = append(names, name), append(found, named.Type())
		all += "\tnew(" + name + "),\n"
	}
	write("shapes/all.go", all+"}\n")
	write("main.go", encodeMain)

	return names, found
}

// TestFindAgreesWithJSON holds Find to encoding/json/v2, on the types of testdata
// and on generated ones. When Find gives a Failure, the package fails on each value
// of the type, the first time at that type and for that reason. When it gives none,
// the zero value encodes, but for the types called Missed.
func TestFindAgreesWithJSON(t *testing.T) {
	counts := map[string]int{}
	for seed := range uint64(3) {
		dir := t.TempDir()
		names, found := encodeModule(t, dir, seed)
		cmd := exec.Command("go", "run", ".")
		cmd.Dir, cmd.Env, cmd.Stderr = dir, append(os.Environ(), "GOPROXY=off"), os.Stderr
		out, err := cmd.Output()
		if err != nil {
			t.Fatalf("the generated program failed: %v", err)
		}
		var outcomes []struct {
			Failed, Always bool
			Type, Reason   string
		}
		if err := json.Unmarshal(out, &outcomes); err != nil {
			t.Fatal(err)
		}
		if len(outcomes) != len(names) {
			t.Fatalf("the program encoded %d of %d types", len(outcomes), len(names))
		}
		for i, name := range names {
			got, failure := outcomes[i], Find(found[i])
			if failure == nil {
				counts["silent"]++
				if missed := strings.HasPrefix(name, "Missed"); got.Failed != missed {
					t.Errorf("seed %d: Find gives nothing for %s, and json/v2 says %q of %s", seed, name, got.Reason, got.Type)
				}
				continue
			}
			reason := failure.reason
			if isDuration(failure.typ) {
				reason = "no default representation"
			}
			counts[strings.SplitN(reason, " ", 2)[0]]++
			if !got.Always {
				t.Errorf("seed %d: Find says that %s never encodes, for its field %q, but a value does", seed, name, failure.path)
			} else if want := schema.TypeString(failure.typ); got.Type != want || got.Reason != reason {
				t.Errorf("seed %d: Find says %q of %s in %s, but json/v2 says %q of %s", seed, reason, want, name, got.Reason, got.Type)
			}
		}
	}
	t.Logf("outcomes: %v", counts)
	// The first words of the reasons: "" is of a type without a form.
	for _, kind := range []string{"silent", "", "no", "Go", "unexported", "embedded", "invalid"} {
		if counts[kind] < 3 {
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
