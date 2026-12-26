//go:build schemaoracle

// The oracle holds form.go's walk to the framework, so it joins its
// namespace.
//
//declscope:namespace form

package form

import (
	"fmt"
	"go/types"
	"os"
	"regexp"
	"strconv"
	"strings"
	"testing"

	"github.com/mpyw/laravel-go-lint/internal/generated"
	"github.com/mpyw/laravel-go-lint/internal/random"
)

const oracleMain = `package main

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http/httptest"
	"os"
	"slices"

	"go.laravel.com/validation"
	"go.laravel.com/web"

%s)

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
	for _, form := range slices.Concat(%s) {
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
	b.WriteString(`package forms

import (
	"context"

	"go.laravel.com/validation"
	"go.laravel.com/web"
)

type Case = struct {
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
func oracleSeeds() int {
	if n, err := strconv.Atoi(os.Getenv("LGL_ORACLE_SEEDS")); err == nil {
		return n
	}

	return 10
}

// oracleRun runs the program src, whose places are the imports of the packages,
// and the variable cases of each. It reads the JSON that src prints into out. A
// package has the forms, and more, by its place, which gives them to the framework.
func oracleRun(t *testing.T, packages []genPackage, more func(i int) string, src, cases string, out any) {
	t.Helper()
	files := map[string]string{}
	var imports, all strings.Builder
	for i, p := range packages {
		at := fmt.Sprintf("forms%d", i)
		files[at+"/forms.go"], files[at+"/more.go"] = p.src, more(i)
		fmt.Fprintf(&imports, "\t%s \"example.com/app/%s\"\n", at, at)
		fmt.Fprintf(&all, "%s.%s, ", at, cases)
	}
	files["main.go"] = fmt.Sprintf(src, imports.String(), all.String())
	generated.Run(t, files, out)
}

// oracleWords matches the panics that a Problem holds.
var oracleWords = regexp.MustCompile(`^(validation: (.* can only be used as a direct struct field|the Rules method of .* declare it as (func \(\*|Rules\(\)).*|JSON name .*|(unexported )?embedded .* defines Rules.*|nested struct .* defines Rules.*)|(validation|web): struct .* has multiple fields with JSON name .*|web: (the Authorize method of|nested struct|unexported embedded|embedded (non-struct type|pointer struct|interface)|cannot bind request input into) .*|web: field .* has (unbindable|unknown transform|transform) .*)$`)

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
//     included, or that an embedded type or a scalar has, a JSON name, or a field that input can't bind to that they find is
//     the panic, whole. For a generic form, whose type parameter the walk doesn't
//     know, it is that of an instance.
//   - When the walks end without one, BindInto doesn't panic in such words, and
//     the other two don't panic at all.
//   - When a walk stops on a doubt, it reports nothing, and none of these
//     forms is one that the walk calls clean.
//
// It runs the framework, so it builds with the schemaoracle tag, and needs
// go.laravel.com in the module cache.
func TestWalkAgreesWithTheFramework(t *testing.T) {
	seeds, imports := oracleSeeds(), genImports(t)
	counts := map[string]int{}
	packages := func(r random.Rand) genPackage { return genFormsOf(r, counts) }
	random.Batch(t, seeds, genPackages, packages, func(packages []genPackage, fail random.Fail) {
		type form struct {
			genForm
			pkg int
			typ types.Type
		}
		var forms []form
		for i, p := range packages {
			for k, typ := range p.types(t, imports) {
				forms = append(forms, form{p.forms[k], i, typ})
			}
		}
		var framework []struct{ Bind, Request, Validate string }
		oracleRun(t, packages, func(i int) string { return oracleCases(packages[i].forms) }, oracleMain, "Cases", &framework)
		if len(framework) != len(forms) {
			t.Fatalf("the program ran %d of %d forms", len(framework), len(forms))
		}
		for i, f := range forms {
			wrong := func(format string, args ...any) {
				fail(f.pkg, "%s, in\n%s", fmt.Sprintf(format, args...), packages[f.pkg].src)
			}
			for _, call := range []struct {
				name string
				walk oracleWalk
				got  string
			}{{"bind", boundWalks, framework[i].Bind}, {"request", oracleRequest, framework[i].Request}, {"validate", oracleValidate, framework[i].Validate}} {
				binds := call.name == "bind"
				if !binds && f.loops {
					continue
				}
				found, stopped := call.walk(f.typ)
				ours := oracleWords.MatchString(call.got)
				kind := call.name
				switch {
				case found != nil && (found.Words() == "" || f.name != f.instance && types.Identical(found.Type, f.typ)):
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
					case found.format == textRules:
						kind += " scalar"
					case found.format != "":
						kind += " embed"
					default:
						kind += " found"
					}
					if want := prefix + found.Words(); call.got != want {
						wrong("%s of %s: the walk finds %q, but the framework says %q", call.name, f.instance, want, call.got)
					}
				case !stopped:
					kind += " clean"
					if ours || !binds && call.got != "" {
						wrong("%s of %s: the walk finds nothing, but the framework says %q", call.name, f.instance, call.got)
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
					wrong("the walk stops on %s, which has no type parameter", f.name)
				}
			}
		}
	})
	genFloor(t, seeds, counts, "bind found", "bind unbound", "bind clean", "request found", "request unbound", "request refused", "request twice", "request authorize", "request nil", "request clean", "request doubt, and nothing", "request doubt, and a problem of ours first",
		"validate found", "validate refused", "validate twice", "validate syntax", "validate embed", "validate scalar",
		"validate clean", "validate doubt, and nothing", "request embed", "request scalar",
		"misplaced", "embedded Sometimes", "embedded Ruled", "embedded twice", "refused Rules", "Rules of a request",
		"embedded hidden", "text field")
}
