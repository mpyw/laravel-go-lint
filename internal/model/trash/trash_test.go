package trash_test

import (
	"go/types"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"golang.org/x/tools/go/analysis"
	"golang.org/x/tools/go/analysis/passes/inspect"
	"golang.org/x/tools/go/ast/inspector"
	"golang.org/x/tools/go/packages"

	"github.com/mpyw/laravel-go-lint/internal/model/trash"
)

// header starts an application that deletes a post, and runs the code of a case in set.
const header = `package app

import (
	"context"
	"database/sql"
	"fmt"
	"time"

	"go.laravel.com"
	"go.laravel.com/db"
	"go.laravel.com/model"

	"example.com/app/model/trashed/models"
)

type visit struct {
	ID        int64
	DeletedAt sql.NullTime
}

var (
	_ = fmt.Sprint
	_ = time.Now
	_ = db.Raw
)

func Options() laravel.Options { return laravel.Options{Logger: nil} }

func Remove(ctx context.Context, post *models.Post) error { return model.Delete(ctx, post) }

func set(ctx context.Context, post, other *models.Post, seen *visit) {
`

// cases are the statements of set, by whether they may set deleted_at.
var cases = map[bool][]string{
	true: {
		`_ = db.Values{"deleted_at": time.Now()}`,
		`_ = db.Values{"deleted_at": other.DeletedAt}`,
		`_ = map[string]any{"deleted_at": time.Now()}`,
		`post.DeletedAt = new(time.Now())`,
		`*post.DeletedAt = time.Now()`,
		`seen.DeletedAt.Time = time.Now()`,
		`fmt.Sscan("", &post.DeletedAt)`,
		`_ = models.Post{DeletedAt: new(time.Now())}`,
		`const column = "deleted_at"`,
		`column := "posts.deleted_at"; _ = column`,
		`fmt.Println("deleted_at")`,
		`_ = "deleted" + "_at" + "deleted_at"`,
		`db.Exec(ctx, "update posts set deleted_at = now()")`,
		`db.Exec(ctx, "UPDATE posts SET title = '', deleted_at = now()")`,
		`_ = fmt.Sprintf("update %s set deleted_at = ?", "posts")`,
		`_ = "deleted_at = current_timestamp"`,
		`db.Exec(ctx, "insert into posts (deleted_at) values (null)")`,
		`model.Upsert(ctx, []models.Post{}, []string{"id"}, "deleted_at")`,
	},
	false: {
		``,
		`model.Query[models.Post]().WhereNull("deleted_at").OrderBy("posts.deleted_at").Get(ctx)`,
		`db.Exec(ctx, "select id from posts where deleted_at is null")`,
		`_ = fmt.Sprintf("select id from %s where deleted_at is null", "posts")`,
		`_ = map[string]any{"deleted_at": post.DeletedAt}`,
		`_ = map[string]any{"at": post.DeletedAt}`,
		`_ = models.Post{DeletedAt: other.DeletedAt}`,
		`_ = models.Post{DeletedAt: nil}`,
		`_ = post.DeletedAt == other.DeletedAt`,
		`now := post.DeletedAt; _ = now`,
		`_ = -post.DeletedAt.Unix()`,
		`_ = post.Title == "deleted_at" || "deleted_at" != post.Title`,
		`switch post.Title { case "deleted_at": }`,
		`type row struct { At *time.Time ` + "`db:\"deleted_at\"`" + ` }`,
	},
}

// TestCodeThatSetsDeletedAt runs the analyzer on an application with each case. When the
// case sets the column, the post that the application deletes must have no report.
func TestCodeThatSetsDeletedAt(t *testing.T) {
	sources := map[string]string{}
	for _, sets := range []bool{true, false} {
		for i, code := range cases[sets] {
			sources[name(sets, i)] = header + code + "\n}\n"
		}
	}
	for _, pkg := range load(t, sources) {
		sets := strings.Contains(pkg.PkgPath, "/sets")
		fact, reports := run(t, pkg, "example.com/app", nil)
		if fact.Sets != sets || (len(reports) > 0) == sets || (len(fact.Deletes) > 0) == sets {
			t.Errorf("sets: %t, deletes: %d, reports: %d, for this code:\n%s", fact.Sets, len(fact.Deletes), len(reports), strings.TrimPrefix(sources[filepath.Base(pkg.PkgPath)], header))
		}
	}
}

func name(sets bool, i int) string {
	name := "reads"
	if sets {
		name = "sets"
	}

	return name + string(rune('a'+i))
}

// go vet gives a package the package facts of its direct imports alone, so the fact of a
// package must also have what it imports only through another. The analyzer's own test
// can't tell, since its driver gives a package the facts of all that it imports.
func TestFactHasTheDeletesOfIndirectImports(t *testing.T) {
	handlers := `package handlers

import (
	"context"

	"go.laravel.com/model"

	"example.com/app/model/trashed/models"
)

func Remove(ctx context.Context, post *models.Post) error { return model.Delete(ctx, post) }
`
	routes := `package routes

import _ "example.com/app/model/trashed/handlersof"
`
	kept := `package kept

const Column = "deleted_at"
`
	options := `
var Options = []laravel.Options{{}, {Logger: nil}, {Logger: nil}}
`
	pkgs := load(t, map[string]string{
		"handlersof": handlers, "routesof": routes, "keptof": kept,
		"lostof":  "package lost\n\nimport (\n\t\"go.laravel.com\"\n\n\t_ \"example.com/app/model/trashed/routesof\"\n\t_ \"example.com/app/model/trashed/handlersof\"\n)\n" + options,
		"savedof": "package saved\n\nimport (\n\t\"go.laravel.com\"\n\n\t_ \"example.com/app/model/trashed/keptof\"\n\t_ \"example.com/app/model/trashed/routesof\"\n)\n" + options,
		"emptyof": "package empty\n\nimport (\n\t\"go.laravel.com\"\n\n\t_ \"example.com/app/model/trashed/routesof\"\n)\n\nvar Options = laravel.Options{}\n",
		"library": "package library\n\nimport _ \"example.com/app/model/trashed/routesof\"\n",
	})
	for _, pkg := range pkgs {
		var want []string
		if strings.HasSuffix(pkg.PkgPath, "/lostof") {
			want = []string{"model.Delete at example.com/app/model/trashed/handlersof/handlersof.go:11 removes the rows of models.Post for good, since Laravel Go has no soft deletes, and nothing in the application sets deleted_at"}
			// The deletes of another module's code are not the user's.
			if _, reports := runAll(t, pkg, "example.com/other"); len(reports) > 0 {
				t.Errorf("a delete of another module has the reports %v", reports)
			}
		}
		_, reports := runAll(t, pkg, "example.com/app")
		var got []string
		for _, report := range reports {
			got = append(got, report.Message)
		}
		if !slices.Equal(got, want) {
			t.Errorf("%s has the reports %q, not %q", pkg.PkgPath, got, want)
		}
	}
}

// TestTheFrameworkSetsNothing: the framework has functions that name the column, which
// aren't the program's.
func TestTheFrameworkSetsNothing(t *testing.T) {
	for _, path := range []string{"go.laravel.com", "go.laravel.com/db"} {
		_, err := trash.Analyzer.Run(&analysis.Pass{Pkg: types.NewPackage(path, "laravel")})
		if err != nil {
			t.Error(err)
		}
	}
}

// load loads packages beside those of the fixtures, by their folder.
func load(t *testing.T, sources map[string]string) []*packages.Package {
	t.Helper()
	dir, err := filepath.Abs("../../../testdata")
	if err != nil {
		t.Fatal(err)
	}
	overlay, paths := map[string][]byte{}, []string{}
	for name, source := range sources {
		overlay[filepath.Join(dir, "model/trashed", name, name+".go")] = []byte(source)
		paths = append(paths, "example.com/app/model/trashed/"+name)
	}
	pkgs, err := packages.Load(&packages.Config{Mode: packages.LoadAllSyntax, Dir: dir, Overlay: overlay}, paths...)
	if err != nil {
		t.Fatal(err)
	}
	if packages.PrintErrors(pkgs) > 0 {
		t.Fatal("a package doesn't build")
	}

	return pkgs
}

// runAll runs the analyzer on a package as go vet does, after those that it imports.
func runAll(t *testing.T, pkg *packages.Package, module string) (*trash.Fact, trash.Reports) {
	t.Helper()
	var direct []analysis.PackageFact
	for path, imported := range pkg.Imports {
		if strings.HasPrefix(path, "example.com/app/") {
			fact, _ := runAll(t, imported, module)
			direct = append(direct, analysis.PackageFact{Package: imported.Types, Fact: fact})
		}
	}

	return run(t, pkg, module, direct)
}

// run runs the analyzer on a package of a module that has the facts of its imports.
func run(t *testing.T, pkg *packages.Package, module string, direct []analysis.PackageFact) (*trash.Fact, trash.Reports) {
	t.Helper()
	exported := &trash.Fact{}
	exported.AFact()
	reports, err := trash.Analyzer.Run(&analysis.Pass{
		Analyzer:          trash.Analyzer,
		Fset:              pkg.Fset,
		Files:             pkg.Syntax,
		Pkg:               pkg.Types,
		TypesInfo:         pkg.TypesInfo,
		Module:            &analysis.Module{Path: module},
		ResultOf:          map[*analysis.Analyzer]any{inspect.Analyzer: inspector.New(pkg.Syntax)},
		AllPackageFacts:   func() []analysis.PackageFact { return direct },
		ExportPackageFact: func(fact analysis.Fact) { exported = fact.(*trash.Fact) },
	})
	if err != nil {
		t.Fatal(err)
	}

	return exported, reports.(trash.Reports)
}
