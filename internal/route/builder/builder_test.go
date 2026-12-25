package builder

import (
	"bytes"
	"flag"
	"go/ast"
	"go/printer"
	"go/types"
	"maps"
	"os"
	"slices"
	"strings"
	"testing"

	"golang.org/x/tools/go/packages"
	"golang.org/x/tools/go/types/typeutil"

	"github.com/mpyw/laravel-go-lint/internal/framework"
)

var update = flag.Bool("update", false, "write source.go.golden from the framework's source")

const changes = "changes its receiver"

// others are the functions and methods with a builder's signature that aren't
// in builders, with what they do besides returning a value.
var others = map[string]string{
	"(*go.laravel.com/routing.Route).Limits":       changes,
	"(*go.laravel.com/routing.Route).Middleware":   changes,
	"(*go.laravel.com/routing.Route).Name":         changes,
	"(*go.laravel.com/routing.Route).Precognitive": changes,
	"(*go.laravel.com/routing.Route).Timeout":      changes,
	"(*go.laravel.com/routing.Route).Where":        changes,
	"(*go.laravel.com/routing.Route).WithHead":     changes,
	"(*go.laravel.com/routing.Route).Without":      changes,
	"(*go.laravel.com/web.Response).Fragment":      changes,
	"(*go.laravel.com/web.Response).Then":          changes,
	"(*go.laravel.com/web.Response).With":          changes,
	"(*go.laravel.com/web.Response).WithBody":      changes,
	"(*go.laravel.com/web.Response).WithCookie":    changes,
	"(*go.laravel.com/web.Response).WithError":     changes,
	"(*go.laravel.com/web.Response).WithErrors":    changes,
	"(*go.laravel.com/web.Response).WithFragment":  changes,
	"(*go.laravel.com/web.Response).WithHeader":    changes,
	"(*go.laravel.com/web.Response).WithInput":     changes,
	"(*go.laravel.com/web.Response).WithQuery":     changes,
	"(*go.laravel.com/web.Response).WithStatus":    changes,
	"(*go.laravel.com/web.Response).WithoutCookie": changes,
	// It changes the record of the writes that a request's context holds.
	"go.laravel.com/db.ReadFromWriter": "changes its argument",
	// The checks of package lang are planned together.
	"go.laravel.com/lang.WithLocale": "is planned",
}

// TestBuildersAreTheFrameworks holds builders and others to the framework's
// source. Together they are every exported method that returns a value of its
// receiver's type and nothing else, and every exported function that returns
// one of its first parameter's, of the packages in read. Of every package, they are
// each that is given a context first and returns one.
func TestBuildersAreTheFrameworks(t *testing.T) {
	read := []string{"go.laravel.com/routing", "go.laravel.com/middleware", "go.laravel.com/web", "go.laravel.com/view"}
	var got []string
	for fn := range framework.Declared(framework.All(t)) {
		sig := fn.Signature()
		from := sig.Recv()
		if from == nil && sig.Params().Len() > 0 {
			from = sig.Params().At(0)
		}
		if !fn.Exported() || strings.Contains(fn.Pkg().Path(), "/internal/") || from == nil || sig.Results().Len() != 1 {
			continue
		}
		result := sig.Results().At(0).Type()
		derives := sig.Params().Len() > 0 && isContext(sig.Params().At(0).Type()) && isContext(result)
		if derives || slices.Contains(read, fn.Pkg().Path()) && types.Identical(result, from.Type()) {
			got = append(got, fn.FullName())
		}
	}
	slices.Sort(got)
	got = slices.Compact(got)
	want := slices.AppendSeq(slices.AppendSeq(slices.Collect(maps.Keys(builders)), maps.Keys(refusing)), maps.Keys(others))
	slices.Sort(want)
	if !slices.Equal(got, want) {
		t.Errorf("the framework's functions that may return a changed copy are\n%s\nwant\n%s", strings.Join(got, "\n"), strings.Join(want, "\n"))
	}
}

func isContext(t types.Type) bool { return types.TypeString(t, nil) == "context.Context" }

// TestBuildersDoNothingElse holds source.go.golden to the framework's source: each
// builder, and each function of the framework that one calls. A person
// read that source, and found that no builder changes a value it is given, and that
// only those in refusing panic for an argument that isn't nil. When an upgrade changes it, read it again, take a
// function that now does more out of builders, and write the file with
// go test ./internal/route/builder -args -update.
//
// A function literal in a builder, as in Handler.Within, runs only when the
// result is used, so what it calls isn't in the file.
func TestBuildersDoNothingElse(t *testing.T) {
	pkgs := framework.All(t)
	decls := framework.Declared(pkgs)
	source := map[string]string{}
	var add func(fn *types.Func)
	add = func(fn *types.Func) {
		fd := decls[fn]
		if fd == nil || source[fn.FullName()] != "" {
			return
		}
		pkg := pkgs[slices.IndexFunc(pkgs, func(p *packages.Package) bool { return p.Types == fn.Pkg() })]
		var b bytes.Buffer
		if err := printer.Fprint(&b, pkg.Fset, &ast.FuncDecl{Recv: fd.Recv, Name: fd.Name, Type: fd.Type, Body: fd.Body}); err != nil {
			t.Fatal(err)
		}
		source[fn.FullName()] = b.String()
		ast.Inspect(fd.Body, func(n ast.Node) bool {
			if call, ok := n.(*ast.CallExpr); ok {
				if callee := typeutil.StaticCallee(pkg.TypesInfo, call); callee != nil {
					add(callee)
				}
			}
			_, later := n.(*ast.FuncLit)

			return !later
		})
	}
	for fn := range decls {
		if builders[fn.FullName()] != "" || refusing[fn.FullName()] != "" {
			add(fn)
		}
	}
	var b strings.Builder
	for _, name := range slices.Sorted(maps.Keys(source)) {
		b.WriteString("// " + name + "\n" + source[name] + "\n\n")
	}
	got := strings.TrimSuffix(b.String(), "\n")
	if *update {
		if err := os.WriteFile("source.go.golden", []byte(got), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	want, err := os.ReadFile("source.go.golden")
	if err != nil {
		t.Fatal(err)
	}
	if got != string(want) {
		t.Errorf("source.go.golden isn't the framework's source, which is now\n%s", got)
	}
}
