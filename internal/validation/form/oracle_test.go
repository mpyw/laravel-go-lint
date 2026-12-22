//go:build schemaoracle

// The oracle holds form.go's walk to the framework, so it joins its
// namespace.
//
//declscope:namespace form

package form

import (
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"testing"

	"github.com/mpyw/laravel-go-lint/internal/model/schema"
)

const oracleMain = `package main

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http/httptest"
	"os"

	"go.laravel.com/validation"
	"go.laravel.com/web"

	"example.com/app/forms"
)

type outcome struct {
	Bind     string ` + "`json:\"bind\"`" + `
	Validate string ` + "`json:\"validate\"`" + `
}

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
	out := []outcome{}
	for _, form := range forms.Cases {
		o := outcome{Bind: panicOf(func() { form.Bind(web.NewRequest(httptest.NewRequest("GET", "/", nil))) })}
		if form.Validate != nil {
			o.Validate = panicOf(func() { form.Validate(context.Background()) })
		}
		out = append(out, o)
	}
	_ = json.NewEncoder(os.Stdout).Encode(out)
}

var _ validation.Rules
`

// oracleCases gives each form to the framework.
func oracleCases(forms []genForm) string {
	var b strings.Builder
	b.WriteString(`
import (
	"context"

	"go.laravel.com/validation"
	"go.laravel.com/web"
)

type Case struct {
	Bind     func(*web.Request)
	Validate func(context.Context)
}

var Cases = []Case{
`)
	for _, f := range forms {
		validate := fmt.Sprintf("func(ctx context.Context) { _, _ = validation.Validate(ctx, new(%s)) }", f.instance)
		if f.loops {
			validate = "nil"
		}
		fmt.Fprintf(&b, "\t{func(r *web.Request) { _ = r.BindInto(new(%s)) }, %s},\n", f.instance, validate)
	}
	b.WriteString("}\n")

	return b.String()
}

// oracleSeeds is how many seeds each oracle runs.
func oracleSeeds() uint64 {
	if n, err := strconv.ParseUint(os.Getenv("LGL_ORACLE_SEEDS"), 10, 64); err == nil {
		return n
	}

	return 10
}

// oracleRun runs the program src in the module that genModule made in dir, and
// reads the JSON that it prints into out.
func oracleRun(t *testing.T, dir, src string, out any) {
	t.Helper()
	if err := os.WriteFile(filepath.Join(dir, "main.go"), []byte(src), 0o600); err != nil {
		t.Fatal(err)
	}
	cmd := exec.Command("go", "run", ".")
	cmd.Dir, cmd.Env = dir, append(os.Environ(), "GOFLAGS=-mod=mod", "GOPROXY=off")
	cmd.Stderr = os.Stderr
	b, err := cmd.Output()
	if err != nil {
		t.Fatalf("the generated program in %s failed: %v", dir, err)
	}
	if err := json.Unmarshal(b, out); err != nil {
		t.Fatal(err)
	}
}

const oracleWords = " can only be used as a direct struct field"

// TestWalkAgreesWithTheFramework gives generated forms to web.Request's
// BindInto and to validation.Validate, and holds what the walk finds to
// their panics:
//
//   - A Sometimes that it finds is the panic, whole. For a generic form,
//     whose type parameter the walk doesn't know, it is that of an instance.
//   - When the walk ends without one, BindInto doesn't panic on a Sometimes,
//     and Validate doesn't panic at all.
//   - When the walk stops on a doubt, it reports nothing. Most of these
//     forms make Validate panic in other words, and none of them is a
//     form that the walk calls clean.
//
// It runs the framework, so it builds with the schemaoracle tag, and needs
// go.laravel.com in the module cache.
func TestWalkAgreesWithTheFramework(t *testing.T) {
	seeds := oracleSeeds()
	counts := map[string]int{}
	for seed := range seeds {
		g := genSeed(seed, counts)
		forms := g.write()
		dir := t.TempDir()
		read := genModule(t, dir, g, forms, oracleCases(forms))
		var framework []struct{ Bind, Validate string }
		oracleRun(t, dir, oracleMain, &framework)
		if len(framework) != len(forms) {
			t.Fatalf("seed %d: the program ran %d of %d forms", seed, len(framework), len(forms))
		}
		for i, f := range forms {
			for _, call := range []struct {
				name   string
				schema bool
				got    string
			}{{"bind", false, framework[i].Bind}, {"validate", true, framework[i].Validate}} {
				if call.schema && f.loops {
					continue
				}
				w := walk{schema: call.schema}
				stopped := w.visit(read[i], false, nil, nil)
				misplaced := strings.HasSuffix(call.got, oracleWords)
				kind := call.name
				switch {
				case w.found != nil && !schema.TypeSpellable(w.found.Type):
					// The Sometimes holds the type parameter.
					kind += " unspelled"
				case w.found != nil:
					kind += " found"
					if want := "validation: " + schema.TypeString(w.found.Type) + oracleWords; call.got != want {
						t.Errorf("seed %d: %s of %s: the walk finds %q, but the framework says %q", seed, call.name, f.instance, want, call.got)
					}
				case !stopped:
					kind += " clean"
					if misplaced || call.schema && call.got != "" {
						t.Errorf("seed %d: %s of %s: the walk finds nothing, but the framework says %q", seed, call.name, f.instance, call.got)
					}
				case misplaced:
					kind += " doubt, and a Sometimes first"
				case call.got != "":
					kind += " doubt, and other words"
				default:
					kind += " doubt, and nothing"
				}
				counts[kind]++
				if !call.schema && stopped && w.found == nil && f.name == f.instance {
					t.Errorf("seed %d: the walk stops on %s, which has no type parameter", seed, f.name)
				}
			}
		}
		if t.Failed() {
			t.Logf("seed %d source:\n%s", seed, g.src.String())
			return
		}
	}
	genFloor(t, int(seeds), counts, "bind found", "bind clean", "validate found", "validate clean", "validate doubt, and other words",
		"misplaced", "embedded Sometimes", "embedded Ruled", "embedded twice", "refused Rules")
}
