//go:build schemaoracle

// The oracle holds form.go's walk to the framework, so it joins its
// namespace.
//
//declscope:namespace form

package form

import (
	"encoding/json"
	"fmt"
	"go/types"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"testing"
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
	Request  string ` + "`json:\"request\"`" + `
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
			o.Request = panicOf(func() { form.Request(web.NewRequest(httptest.NewRequest("GET", "/", nil))) })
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
	Request  func(*web.Request)
	Validate func(context.Context)
}

var Cases = []Case{
`)
	for _, f := range forms {
		request := fmt.Sprintf("func(r *web.Request) { _ = r.ValidateInto(new(%s)) }", f.instance)
		validate := fmt.Sprintf("func(ctx context.Context) { _, _ = validation.Validate(ctx, new(%s)) }", f.instance)
		if f.loops {
			request, validate = "nil", "nil"
		}
		fmt.Fprintf(&b, "\t{func(r *web.Request) { _ = r.BindInto(new(%s)) }, %s, %s},\n", f.instance, request, validate)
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

// oracleWords matches the panics that a Problem holds.
var oracleWords = regexp.MustCompile(`^(validation: (.* can only be used as a direct struct field|the Rules method of .* declare it as func \(\*.*|JSON name .*)|(validation|web): struct .* has multiple fields with JSON name .*|web: (the Authorize method of|nested struct|unexported embedded|embedded (non-struct type|pointer struct|interface)|cannot bind request input into) .*|web: field .* has (unbindable|unknown transform|transform) .*)$`)

// oracleWalk is what a call of the framework is held to: the problem that the
// analyzer finds in t, and whether its walks of t stop before their end.
type oracleWalk func(t types.Type) (found *Problem, stopped bool)

// oracleRequest reads a new form, as oracleCases gives it.
func oracleRequest(t types.Type) (*Problem, bool) {
	return requestWalks(t, false, true)
}

func oracleValidate(t types.Type) (*Problem, bool) {
	w := walk{schema: true}

	return Validated(t, false), w.visit(t, false, nil, nil)
}

// TestWalkAgreesWithTheFramework gives generated forms to web.Request's
// BindInto and ValidateInto, and to validation.Validate, and holds what the
// walks find to their panics:
//
//   - A Sometimes, a Rules or an Authorize method, one that would run on nil
//     included, a JSON name, or a field that input can't bind to that they find is
//     the panic, whole. For a generic form, whose type parameter the walk doesn't
//     know, it is that of an instance.
//   - When the walks end without one, BindInto doesn't panic in such words, and
//     the other two don't panic at all.
//   - When a walk stops on a doubt, it reports nothing. Most of these
//     forms make the two panic in other words, and none of them is a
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
		var framework []struct{ Bind, Request, Validate string }
		oracleRun(t, dir, oracleMain, &framework)
		if len(framework) != len(forms) {
			t.Fatalf("seed %d: the program ran %d of %d forms", seed, len(framework), len(forms))
		}
		for i, f := range forms {
			for _, call := range []struct {
				name string
				walk oracleWalk
				got  string
			}{{"bind", boundWalks, framework[i].Bind}, {"request", oracleRequest, framework[i].Request}, {"validate", oracleValidate, framework[i].Validate}} {
				binds := call.name == "bind"
				if !binds && f.loops {
					continue
				}
				found, stopped := call.walk(read[i])
				ours := oracleWords.MatchString(call.got)
				kind := call.name
				switch {
				case found != nil && (found.Words() == "" || f.name != f.instance && types.Identical(found.Type, read[i])):
					// The words name the type parameter, or the generic form
					// itself, which no call can give without type arguments.
					kind += " unspelled"
				case found != nil:
					prefix := "validation: "
					switch {
					case found.Web != "":
						kind += " authorize"
						switch {
						case strings.HasPrefix(found.Web, "field "):
							kind = call.name + " unbound"
						case found.Web == nilPointer || found.Web == nilInterface:
							kind = call.name + " nil"
						}
						prefix = "web: "
					case found.Rules != nil:
						kind += " refused"
					case found.twice:
						kind += " twice"
						if call.name == "request" {
							prefix = "web: "
						}
					case found.name != "":
						kind += " syntax"
					default:
						kind += " found"
					}
					if want := prefix + found.Words(); call.got != want {
						t.Errorf("seed %d: %s of %s: the walk finds %q, but the framework says %q", seed, call.name, f.instance, want, call.got)
					}
				case !stopped:
					kind += " clean"
					if ours || !binds && call.got != "" {
						t.Errorf("seed %d: %s of %s: the walk finds nothing, but the framework says %q", seed, call.name, f.instance, call.got)
					}
				case ours:
					kind += " doubt, and a problem of ours first"
				case call.got != "":
					kind += " doubt, and other words"
				default:
					kind += " doubt, and nothing"
				}
				counts[kind]++
				if binds && stopped && found == nil && f.name == f.instance {
					t.Errorf("seed %d: the walk stops on %s, which has no type parameter", seed, f.name)
				}
			}
		}
		if t.Failed() {
			t.Logf("seed %d source:\n%s", seed, g.src.String())
			return
		}
	}
	genFloor(t, int(seeds), counts, "bind found", "bind unbound", "bind clean", "request found", "request unbound", "request refused", "request twice", "request authorize", "request nil", "request clean", "request doubt, and other words", "request doubt, and a problem of ours first",
		"validate found", "validate refused", "validate twice", "validate syntax", "validate clean", "validate doubt, and other words",
		"misplaced", "embedded Sometimes", "embedded Ruled", "embedded twice", "refused Rules", "Rules of a request")
}
