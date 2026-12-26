package overwritten_test

import (
	"path/filepath"
	"strings"
	"testing"

	"golang.org/x/tools/go/analysis"
	"golang.org/x/tools/go/analysis/passes/inspect"
	"golang.org/x/tools/go/ast/inspector"
	"golang.org/x/tools/go/packages"

	"github.com/mpyw/laravel-go-lint/internal/model/overwritten"
	"github.com/mpyw/laravel-go-lint/internal/model/tables"
)

func TestFact(*testing.T) { new(overwritten.Fact).AFact() }

const program = `package main

import (
	"context"

	"go.laravel.com/model"
	"go.laravel.com/schema"
)

type Subscriber struct {
	ID     int64
	Active bool
}

func create(ctx context.Context) error {
	return schema.Create(ctx, "subscribers", func(t *schema.Blueprint) { t.Boolean("active").Default(true) })
}

func main() { _ = model.Create(context.Background(), &Subscriber{ID: 1}) }
`

// A drop whose table isn't known may be of any table.
func TestADropOfAnUnknownTable(t *testing.T) {
	source := strings.Replace(program, "func main() {", "func dropped() (context.Context, string) { return nil, \"\" }\n\nvar _ = func() error { return schema.Drop(dropped()) }\n\nfunc main() {", 1)
	if got := run(t, source, "example.com/app"); len(got) != 0 {
		t.Errorf("the reports are %v", got)
	}
}

// A model of another module can't be tagged, so its report names no fix.
func TestAModelOfAnotherModuleHasNoFix(t *testing.T) {
	for module, fix := range map[string]string{
		"example.com/app":   ": tag Subscriber.Active `db:\",default\"`, and make it a pointer if Create must still write false",
		"example.com/other": "",
	} {
		want := "model.Create writes false to subscribers.active, not the column's default true, since its literal leaves out Subscriber.Active" + fix
		if got := run(t, program, module); len(got) != 1 || got[0].Message != want {
			t.Errorf("in the module %s, the reports are %v", module, got)
		}
	}
}

// run runs the analyzer on a program of a module.
func run(t *testing.T, source, module string) overwritten.Reports {
	t.Helper()
	dir, err := filepath.Abs("../../../testdata")
	if err != nil {
		t.Fatal(err)
	}
	overlay := map[string][]byte{filepath.Join(dir, "model/subscribers/main.go"): []byte(source)}
	pkgs, err := packages.Load(&packages.Config{Mode: packages.LoadAllSyntax, Dir: dir, Overlay: overlay}, "example.com/app/model/subscribers")
	if err != nil {
		t.Fatal(err)
	}
	if packages.PrintErrors(pkgs) > 0 {
		t.Fatal("the package doesn't build")
	}
	pkg := pkgs[0]
	reports, err := overwritten.Analyzer.Run(&analysis.Pass{
		Analyzer: overwritten.Analyzer, Fset: pkg.Fset, Files: pkg.Syntax, Pkg: pkg.Types, TypesInfo: pkg.TypesInfo,
		Module:          &analysis.Module{Path: module},
		ResultOf:        map[*analysis.Analyzer]any{inspect.Analyzer: inspector.New(pkg.Syntax), tables.Analyzer: tables.Tables{}},
		AllPackageFacts: func() []analysis.PackageFact { return nil },
	})
	if err != nil {
		t.Fatal(err)
	}

	return reports.(overwritten.Reports)
}
