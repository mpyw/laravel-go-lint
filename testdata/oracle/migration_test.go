package oracle_test

import (
	"bytes"
	"go/ast"
	"go/parser"
	"go/token"
	"maps"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"testing"

	"go.laravel.com"
	"go.laravel.com/config"
	"go.laravel.com/console"
	"go.laravel.com/crypt"
	"go.laravel.com/db"
	"go.laravel.com/db/sqlite"

	app "example.com/app/database/migration/app/database/migrations"
	completed "example.com/app/database/migration/completed/database/migrations"
	"example.com/app/database/migration/refused"
	shared "example.com/app/database/migration/shared/database/migrations"
	unknown "example.com/app/database/migration/unknown/database/migrations"
)

// The lists of migrations aren't an area: a list fails once, for its first
// wrong entry, and a file that isn't in it is a warning. The packages indexed,
// appended, pointers, and tests aren't here, since the analyzer is silent on
// them (see their comments), and neither is tagged, whose other build the
// oracle isn't.

// TestMigratorRefusesExactlyTheEntriesReported adds the entries of
// refused.All to a list one by one. The framework must refuse the list exactly
// when the entry has a want, in its words. A refused entry is left out of the
// next list.
func TestMigratorRefusesExactlyTheEntriesReported(t *testing.T) {
	conn, err := db.Open(db.Config{URL: "sqlite::memory:"}, sqlite.Driver)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = conn.Close() })
	refuses := func(list []db.Migration) string {
		_, err := db.Migrator{DB: conn, Migrations: list}.Status(t.Context())
		if err == nil {
			return ""
		}

		return strings.TrimPrefix(err.Error(), "db: ")
	}

	file, lines := listLines(t, "../database/migration/refused/refused.go", "All")
	if len(lines) != len(refused.All) {
		t.Fatalf("the source has %d entries, and All %d", len(lines), len(refused.All))
	}
	var kept []db.Migration
	for i, entry := range refused.All {
		list := append(slices.Clone(kept), entry)
		got, want := refuses(list), wantsAt(t, file, lines[i])
		switch {
		case got == "" && len(want) == 0:
			kept = list
		case len(want) != 1 || matching(want, got) == nil:
			t.Errorf("%s:%d: the framework says %q, but the wants are %v", file, lines[i], got, want)
		}
	}

	if got := refuses(completed.All); got != "" {
		t.Errorf("the framework refuses the list that init completes with %q", got)
	}
}

// listLines gives the absolute path of a file, and the line of each entry of the
// first list in its variable of a name.
func listLines(t *testing.T, path, name string) (string, []int) {
	t.Helper()
	file, err := filepath.Abs(path)
	if err != nil {
		t.Fatal(err)
	}
	fset := token.NewFileSet()
	f, err := parser.ParseFile(fset, file, nil, 0)
	if err != nil {
		t.Fatal(err)
	}
	var lines []int
	for _, decl := range f.Decls {
		gen, ok := decl.(*ast.GenDecl)
		if !ok || gen.Tok != token.VAR {
			continue
		}
		for _, spec := range gen.Specs {
			if spec := spec.(*ast.ValueSpec); spec.Names[0].Name == name {
				ast.Inspect(spec.Values[0], func(n ast.Node) bool {
					list, ok := n.(*ast.CompositeLit)
					if !ok {
						return true
					}
					if _, ok := list.Type.(*ast.ArrayType); !ok {
						return true
					}
					for _, elt := range list.Elts {
						lines = append(lines, fset.Position(elt.Pos()).Line)
					}

					return false
				})
			}
		}
	}

	return file, lines
}

// unwarned are the files that the framework warns of and the analyzer leaves
// alone, by the reason.
var unwarned = map[string]string{
	"2026_11_10_110000_create_keys_table.go":  "the migration of another file runs it",
	"2026_11_10_140000_create_teams_table.go": "its migration runs under another name",
	"2026_11_10_150000_create_roles_table.go": "its migration runs under another name",
	"2026_11_11_100000_table_names.go":        "it holds no migration",
	"2026_11_11_110000_create_plans_table.go": "another package may list its migration",
	"2026_11_11_120000_seed_plans.go":         "init gives its function to the program",
	"2026_11_11_130000_seed_roles.go":         "the program runs its function when it starts",
	"2026_11_11_160000_seed_tags.go":          "another package may call its exported method",
}

// TestStatusWarnsOfTheFilesReported runs migrate:status on an application of
// the fixtures. Its warnings must be the wants of the files' package clauses,
// and those of the files in unwarned.
func TestStatusWarnsOfTheFilesReported(t *testing.T) {
	const base = "../database/migration/app"
	warnings := statusWarnings(t, base, app.All)
	files, err := filepath.Glob(base + "/database/migrations/*.go")
	if err != nil {
		t.Fatal(err)
	}
	wanted := 0
	for _, file := range files {
		if file, err = filepath.Abs(file); err != nil {
			t.Fatal(err)
		}
		name := filepath.Base(file)
		warning, warned := warnings[name]
		want := wantsAt(t, file, 1)
		wanted += len(want)
		_, left := unwarned[name]
		switch {
		case len(want) == 0 && warned != left:
			t.Errorf("%s has no want: the framework warns of it: %t, but unwarned names it: %t", name, warned, left)
		case len(want) > 0 && (left || len(want) != 1 || matching(want, warning) == nil):
			t.Errorf("the framework says %q of %s, but the wants are %v", warning, name, want)
		}
		delete(warnings, name)
	}
	if wanted == 0 || len(warnings) > 0 {
		t.Errorf("%d files have wants, and the framework warns of files that aren't there: %v", wanted, slices.Collect(maps.Values(warnings)))
	}

	if got := statusWarnings(t, "../database/migration/completed", completed.All); len(got) > 0 {
		t.Errorf("the framework warns of a file that init lists: %v", got)
	}
	if got := statusWarnings(t, "../database/migration/shared", shared.All); len(got) > 0 {
		t.Errorf("the framework warns of a file whose entry a variable holds: %v", got)
	}
	if got := statusWarnings(t, "../database/migration/unknown", unknown.All[:1]); len(got) > 0 {
		t.Errorf("the framework warns of a file whose name a variable gives: %v", got)
	}
}

var warnedFile = regexp.MustCompile("^The migration in `database/migrations/([^`]+)`")

// statusWarnings gives the warnings of migrate:status, by the file that each
// names, for an application with the files of base. It copies them, so that the
// framework can't write beside them.
func statusWarnings(t *testing.T, base string, list []db.Migration) map[string]string {
	t.Helper()
	dir := t.TempDir()
	if err := os.CopyFS(dir, os.DirFS(base)); err != nil {
		t.Fatal(err)
	}
	cfg := config.Default()
	cfg.App.Env = config.Local
	cfg.App.Key = crypt.GenerateKey(cfg.App.Cipher)
	cfg.App.BasePath = dir
	cfg.Database.URL = "sqlite:" + filepath.Join(dir, "database.sqlite")
	application, err := laravel.New(laravel.Options{Config: cfg, Drivers: []db.Driver{sqlite.Driver}, Migrations: list})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = application.Close() })
	var stdout, stderr bytes.Buffer
	if err := application.Call(t.Context(), console.New(nil, &stdout, &stderr), "migrate:status"); err != nil {
		t.Fatal(err)
	}
	warnings := map[string]string{}
	for line := range strings.Lines(stderr.String()) {
		line = strings.TrimSuffix(line, "\n")
		if m := warnedFile.FindStringSubmatch(line); m != nil {
			warnings[m[1]] = line
		}
	}

	return warnings
}
