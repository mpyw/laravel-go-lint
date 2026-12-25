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
const header = `package main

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

type nullable struct{ DeletedAt *time.Time }

func main() { _ = laravel.Options{Logger: nil} }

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
		`seen.DeletedAt.Scan(time.Now())`,
		`_ = seen.DeletedAt.Scan`,
		`_ = nullable{new(time.Now())}`,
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
		`_ = !seen.DeletedAt.Valid`,
		`_ = post.DeletedAt.Unix()`,
		`_ = nullable{}`,
		`_ = struct{ At time.Time }{time.Now()}`,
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
	boot := `package boot

import (
	"go.laravel.com"

	_ "example.com/app/model/trashed/handlersof"
)

var Options = laravel.Options{Logger: nil}

// main is no program outside a package main.
func main() {}

var _ = main
`
	program := func(options string, imports ...string) string {
		source := "package main\n\nimport (\n\t\"go.laravel.com\"\n"
		for _, path := range imports {
			source += "\n\t_ \"example.com/app/model/trashed/" + path + "\""
		}

		return source + "\n)\n\nfunc main() { _ = laravel.Options{" + options + "} }\n"
	}
	pkgs := load(t, map[string]string{
		"handlersof": handlers, "routesof": routes, "keptof": kept, "bootof": boot,
		"lostof":  program("Logger: nil", "routesof", "handlersof"),
		"thinof":  program("", "bootof"),
		"savedof": program("", "bootof", "keptof"),
		"emptyof": program("", "routesof"),
	})
	place := "example.com/app/model/trashed/handlersof/handlersof.go:11"
	message := "model.Delete at " + place + " removes the rows of models.Post for good, since Laravel Go has no soft deletes, and nothing in the application sets deleted_at"
	for _, pkg := range pkgs {
		var want []string
		if strings.HasSuffix(pkg.PkgPath, "/lostof") || strings.HasSuffix(pkg.PkgPath, "/thinof") {
			want = []string{message}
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

// TestOnlyThePackagesOfThePrograms gives code that sets the column to packages that aren't the
// user's: those of the framework, which make it, and the program that go test writes.
func TestOnlyThePackagesOfThePrograms(t *testing.T) {
	source := header + cases[true][0] + "\n}\n"
	pkg := load(t, map[string]string{"setsz": source})[0]
	for path, sets := range map[string]bool{"go.laravel.com": false, "go.laravel.com/db": false, "go.laravel.community/db": true} {
		pkg.Types = types.NewPackage(path, "laravel")
		if fact, _ := run(t, pkg, "example.com/app", nil); fact.Sets != sets {
			t.Errorf("%s sets deleted_at: %t", path, fact.Sets)
		}
	}
	pkg = load(t, map[string]string{"readsz": header + "}\n"})[0]
	for path, count := range map[string]int{"example.com/app/readsz": 1, "example.com/app/readsz.test": 0} {
		pkg.Types = types.NewPackage(path, "main")
		pkg.Types.Scope().Insert(types.NewFunc(pkg.Syntax[0].Pos(), pkg.Types, "main", types.NewSignatureType(nil, nil, nil, nil, nil, false)))
		if _, reports := run(t, pkg, "example.com/app", nil); len(reports) != count {
			t.Errorf("%s has %d reports, not %d", path, len(reports), count)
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
