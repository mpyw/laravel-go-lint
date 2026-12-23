package migrations

import (
	"bytes"
	"go/ast"
	"go/format"
	"go/token"
	"go/types"
	"strings"
	"testing"

	"github.com/mpyw/laravel-go-lint/internal/framework"
)

// source gives the source of n on one line, without its comments.
func source(t *testing.T, n ast.Node) string {
	t.Helper()
	var b bytes.Buffer
	if err := format.Node(&b, token.NewFileSet(), n); err != nil {
		t.Fatal(err)
	}

	return strings.Join(strings.Fields(b.String()), " ")
}

// TestEntriesAreTheFrameworks holds the check of an entry, its words, when it
// runs, and the fields that an entry without keys gives to db's source.
func TestEntriesAreTheFrameworks(t *testing.T) {
	db := framework.Builders(t)[:1]
	bodies := map[string]string{}
	for fn, fd := range framework.Declared(db) {
		if strings.HasPrefix(fn.FullName(), "(go.laravel.com/db.Migrator).") {
			bodies[fn.Name()] = source(t, fd.Body)
		}
	}
	want := `{ seen := map[string]bool{} for _, migration := range m.Migrations { switch { ` +
		`case migration.Name == "": return errors.New("db: ` + namelessFormat + `") ` +
		`case migration.Run == nil: return fmt.Errorf("db: ` + runlessFormat + `", migration.Name) ` +
		`case seen[migration.Name]: return fmt.Errorf("db: ` + repeatedFormat + `", migration.Name) } ` +
		`seen[migration.Name] = true } return nil }`
	if got := bodies["check"]; got != want {
		t.Errorf("check is\n%s\nnot\n%s", got, want)
	}
	for name, start := range map[string]string{
		"Status":  "{ if err := m.check(); err != nil { return nil, err }",
		"lock":    "{ if err := m.check(); err != nil { return nil, err }",
		"migrate": "{ m.DB = m.DB.Writer() unlock, err := m.lock(ctx) if err != nil { return 0, err }",
	} {
		if !strings.HasPrefix(bodies[name], start) {
			t.Errorf("%s is\n%s\nand doesn't start with\n%s", name, bodies[name], start)
		}
	}

	fields := db[0].Types.Scope().Lookup("Migration").Type().Underlying().(*types.Struct)
	for place, name := range map[int]string{nameField: "Name", runField: "Run"} {
		if got := fields.Field(place).Name(); got != name {
			t.Errorf("field %d of db.Migration is %s, not %s", place, got, name)
		}
	}
}

// TestFilesAreTheFrameworks holds the directory, the names of the files that
// the framework warns of, and the words of the warning to its source.
func TestFilesAreTheFrameworks(t *testing.T) {
	found := map[string]string{}
	for _, f := range framework.Root(t).Syntax {
		ast.Inspect(f, func(n ast.Node) bool {
			switch n := n.(type) {
			case *ast.ValueSpec:
				if len(n.Values) == 1 {
					found[n.Names[0].Name] = source(t, n.Values[0])
				}
			case *ast.FuncDecl:
				if n.Name.Name == "unlistedMigrations" || n.Name.Name == "migrationStatus" {
					found[n.Name.Name] = source(t, n.Body)
				}
			}

			return true
		})
	}
	for name, want := range map[string]string{
		"migrationsDir": `filepath.Join("` + strings.ReplaceAll(directory, "/", `", "`) + `")`,
		"migrationFile": "regexp.MustCompile(`" + file.String() + "`)",
		"unlistedMigrations": `{ entries, err := os.ReadDir(filepath.Join(a.Config().App.BasePath, migrationsDir)) if err != nil { return nil } ` +
			`var unlisted []string for _, entry := range entries { name := strings.TrimSuffix(entry.Name(), ".go") ` +
			`listed := slices.ContainsFunc(a.migrations, func(m db.Migration) bool { return m.Name == name }) ` +
			`if migrationFile.MatchString(entry.Name()) && !strings.HasSuffix(name, "_test") && !listed { unlisted = append(unlisted, name) } } ` +
			`return unlisted }`,
	} {
		if found[name] != want {
			t.Errorf("%s is\n%s\nnot\n%s", name, found[name], want)
		}
	}
	before, after, _ := strings.Cut(unlistedFormat, directory+"/%s.go")
	end := "for _, name := range a.unlistedMigrations() { c.Warn(\"" + before + "\" + filepath.ToSlash(filepath.Join(migrationsDir, name+\".go\")) + \"" + after + "\") } return nil }"
	if !strings.HasSuffix(found["migrationStatus"], end) {
		t.Errorf("migrationStatus is\n%s\nand doesn't end with\n%s", found["migrationStatus"], end)
	}
}
