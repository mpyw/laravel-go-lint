package signature_test

import (
	"fmt"
	"go/ast"
	"go/types"
	"maps"
	"slices"
	"strings"
	"testing"

	"golang.org/x/tools/go/analysis"

	"github.com/mpyw/laravel-go-lint/internal/framework"
	"github.com/mpyw/laravel-go-lint/internal/program/vetted"
	"github.com/mpyw/laravel-go-lint/internal/route/signature"
)

const folder = "route/signature/"

// source is a package of name that has the code, with the imports that the code
// mentions, and those of the packages beside it.
func source(name, code string, imports ...string) string {
	text := "package " + name + "\n\n"
	for _, path := range []string{"context", "net/url", "go.laravel.com/middleware", "go.laravel.com/routing", "go.laravel.com/urls", "go.laravel.com/web", "go.laravel.com/workflow"} {
		base := path[strings.LastIndex(path, "/")+1:]
		if strings.Contains(code, base+".") {
			text += fmt.Sprintf("import %q\n", path)
		}
	}
	for _, path := range imports {
		text += fmt.Sprintf("import _ %q\n", "example.com/app/"+folder+path)
	}

	return text + "\n" + code + "\n"
}

// others are the code of a package that a program has beside its links, by
// whether it may verify a signature.
var others = map[bool][]string{
	true: {
		`var Signed = middleware.ValidateSignature{}`,
		`var Signed = []web.Middleware{&middleware.ValidateSignature{}}`,
		`type Signed struct{ middleware.ValidateSignature }`,
		`type Signed = middleware.ValidateSignature`,
		`func Check(r *web.Request) bool { return r.HasValidSignature() }`,
		`func Check(r *web.Request) func() bool { return r.HasValidSignature }`,
		`func Check(r *web.Request) error { return urls.Verify(r, r.URL) }`,
		`func Check(g *urls.Generator, link *url.URL) error { return g.Verify(link) }`,
		`func Check(r *web.Request) { _, _ = workflow.Accept[int](r) }`,
		`func Check(route *routing.Router) { workflow.Routes(route) }`,
		`type checker interface{ HasValidSignature() bool }; func Check(c checker) bool { return c.HasValidSignature() }`,
		`type checker interface{ Verify(*url.URL, ...string) error }; func Check(c checker, link *url.URL) error { return c.Verify(link) }`,
		`func Check(r *web.Request) string { return r.URL.Query().Get("signature") }`,
		`const parameter = "sign" + "ature"; func Check(link *url.URL) bool { return link.Query().Has(parameter) }`,
	},
	false: {
		`type checker interface{ Verify(string) error }; func Check(c checker) error { return c.Verify("") }`,
		`type checker interface{ Verify() error }; func Check(c checker) error { return c.Verify() }`,
		`type own struct{}; func (own) HasValidSignature() bool { return true }; func Check() bool { return own{}.HasValidSignature() }`,
		`func Check(r *web.Request) string { return r.URL.Query().Get("expires") + fmt() }; func fmt() string { return "a signature" }`,
		`var Other = middleware.TrimStrings{}`,
	},
}

const links = `func Routes(route *routing.Router) {
	route.Get("/unsubscribe", nil).Name("unsubscribe")
}

func Link(ctx context.Context) {
	_, _ = urls.SignedRoute(ctx, "unsubscribe")
}`

// TestWholePrograms runs the analyzer as go vet does, on programs whose links
// and what may check them are in packages that they import through another.
func TestWholePrograms(t *testing.T) {
	sources := map[string]string{
		folder + "links": source("links", links),
		folder + "above": source("above", "", "links"),
		// The routes of another program may check the link.
		folder + "foreign": source("foreign", `func Link(ctx context.Context) { _, _ = urls.SignedRoute(ctx, "elsewhere") }`),
		folder + "other":   source("main", "func main() {}", "foreign", "links"),
		folder + "plain":   source("main", "func main() {}", "above"),
		// A package that isn't main has no report, and no test binary.
		folder + "library": source("library", "", "above"),
	}
	want := map[string]int{folder + "plain": 1, folder + "other": 1}
	codes := map[string]string{}
	for checked, all := range others {
		for i, code := range all {
			name := map[bool]string{true: "checks", false: "keeps"}[checked] + string(rune('a'+i))
			sources[folder+name] = source(name, code)
			sources[folder+name+"above"] = source("above", "", name)
			sources[folder+name+"main"] = source("main", "func main() {}", "above", name+"above")
			codes[folder+name+"main"] = code
			if !checked {
				want[folder+name+"main"] = 1
			}
		}
	}
	got := vetted.Messages(t, signature.Analyzer, "example.com/app", sources)
	for name, count := range want {
		if len(got[name]) != count || !strings.HasPrefix(got[name][0], "the signed link that example.com/app/route/signature/links/links.go:") {
			t.Errorf("%s has the reports %q, with this code beside it: %s", name, got[name], codes[name])
		}
		delete(got, name)
	}
	for _, name := range slices.Sorted(maps.Keys(got)) {
		t.Errorf("%s has the reports %q, with this code beside it: %s", name, got[name], codes[name])
	}
}

// A driver prints a fact with String, as analysistest does when it compares it
// with a want.
func TestFactPrintsItsCounts(t *testing.T) {
	var fact analysis.Fact = &signature.Fact{Routes: []string{"a"}, Calls: []signature.Call{{}, {}}}
	fact.AFact()
	if got := fact.(*signature.Fact).String(); got != "false, 1 route names, 2 signed links" {
		t.Error(got)
	}
}

// TestCheckingIsTheFrameworks holds the table of what verifies a signature to the
// framework's source: it follows the uses of (*urls.Generator).Verify back
// through the framework's functions, to those that an application can name.
func TestCheckingIsTheFrameworks(t *testing.T) {
	found := map[string]bool{}
	reaches := map[types.Object]bool{}
	pkgs := framework.All(t)
	verify := func(fn *types.Func) bool { return fn.FullName() == "(*go.laravel.com/urls.Generator).Verify" }
	for grew := true; grew; {
		grew = false
		for _, pkg := range pkgs {
			// The application itself mounts its routes, and tells no
			// package apart.
			if pkg.PkgPath == "go.laravel.com" || pkg.PkgPath == "go.laravel.com/webtest" {
				continue
			}
			for _, file := range pkg.Syntax {
				for _, decl := range file.Decls {
					fd, ok := decl.(*ast.FuncDecl)
					if !ok || fd.Body == nil {
						continue
					}
					fn := pkg.TypesInfo.Defs[fd.Name].(*types.Func)
					if reaches[fn] {
						continue
					}
					ast.Inspect(fd.Body, func(n ast.Node) bool {
						id, ok := n.(*ast.Ident)
						if !ok {
							return true
						}
						if used, ok := pkg.TypesInfo.Uses[id].(*types.Func); ok && (reaches[used.Origin()] || verify(used)) {
							reaches[fn], grew = true, true
						}

						return true
					})
				}
			}
		}
	}
	for obj := range reaches {
		fn := obj.(*types.Func)
		name := fn.FullName()
		// A middleware is named by its type.
		if recv := fn.Signature().Recv(); recv != nil && fn.Name() == "Handle" {
			name = strings.TrimPrefix(types.TypeString(recv.Type(), nil), "*")
		}
		if fn.Exported() {
			found[name] = true
		}
	}
	found["(*go.laravel.com/urls.Generator).Verify"] = true
	// The local disk serves the links that it signs itself, of its own routes.
	for name := range found {
		if strings.HasPrefix(name, "go.laravel.com/storage") || strings.HasPrefix(name, "(*go.laravel.com/storage") {
			delete(found, name)
		}
	}
	if got, want := slices.Sorted(maps.Keys(found)), slices.Sorted(maps.Keys(signature.Checking)); !slices.Equal(got, want) {
		t.Errorf("the framework verifies a signature in %q, and the table has %q", got, want)
	}
}
