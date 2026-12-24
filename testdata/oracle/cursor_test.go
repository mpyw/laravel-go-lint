package oracle_test

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"go/ast"
	"go/parser"
	"go/token"
	"path/filepath"
	"regexp"
	"strings"
	"testing"

	"go.laravel.com"
	"go.laravel.com/config"
	"go.laravel.com/console"
	"go.laravel.com/crypt"
	"go.laravel.com/db"
	"go.laravel.com/db/sqlite"

	"example.com/app/database/bound"
	"example.com/app/database/cursor"
)

// TestAQueryInTheLoopOfACursorIsRefused runs each case of package cursor on a
// database with two members. One with a want must fail with the framework's
// words, and one without must pass. db:seed runs the seeders, and a db.Migrator
// the migrations, so that the test shows which of them have a transaction.
func TestAQueryInTheLoopOfACursorIsRefused(t *testing.T) {
	type loop struct {
		fixture any
		run     func(t *testing.T, conn *db.DB, url string) error
	}
	groups := map[string][]loop{}
	for _, c := range cursor.Transactions {
		groups["Transactions"] = append(groups["Transactions"], loop{c, func(t *testing.T, conn *db.DB, _ string) error {
			return c(conn.Context(t.Context()))
		}})
	}
	for _, seeder := range cursor.Seeders {
		groups["Seeders"] = append(groups["Seeders"], loop{seeder.Run, func(t *testing.T, _ *db.DB, url string) error {
			return seeded(t, url, seeder)
		}})
	}
	for _, migration := range cursor.Migrations {
		groups["Migrations"] = append(groups["Migrations"], loop{migration.Run, func(t *testing.T, conn *db.DB, _ string) error {
			_, err := db.Migrator{DB: conn, Migrations: []db.Migration{migration}}.Migrate(t.Context())

			return err
		}})
	}
	for group, loops := range groups {
		for i, l := range loops {
			file, line := placeOf(l.fixture)
			t.Run(fmt.Sprintf("%s:%d:%d", group, i, line), func(t *testing.T) {
				conn, url := openFile(t,
					"create table members (id integer primary key, name text not null)",
					"insert into members (id, name) values (1, 'a'), (2, 'b')")
				err := l.run(t, conn, url)
				want := wantsWithin(t, file, line)
				switch {
				case len(want) == 0 && err != nil:
					t.Errorf("no analyzer reports the loop, but it fails with %v", err)
				case len(want) > 0 && err == nil:
					t.Error("an analyzer reports the loop, but it passes")
				case len(want) > 0:
					// A migration's error, and the output of db:seed, name what failed first.
					text := err.Error()
					words, _, _ := strings.Cut(text[strings.LastIndex(text, "db: ")+len("db: "):], "\n")
					for _, w := range want {
						if matching([]*regexp.Regexp{w}, words) == nil {
							t.Errorf("the framework fails with %q, which isn't what the analyzer says, %v", words, w)
						}
					}
				}
			})
		}
	}
}

// seeded runs db:seed for one seeder, and gives what the command prints when it
// fails.
func seeded(t *testing.T, url string, seeder laravel.Seeder) error {
	t.Helper()
	cfg := config.Default()
	cfg.App.Env = config.Local
	cfg.App.Key = crypt.GenerateKey(cfg.App.Cipher)
	cfg.App.BasePath = t.TempDir()
	cfg.Database.URL = url
	application, err := laravel.New(laravel.Options{Config: cfg, Drivers: []db.Driver{sqlite.Driver}, Seeders: []laravel.Seeder{seeder}})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = application.Close() })
	var stdout, stderr bytes.Buffer
	if err := application.Call(t.Context(), console.New(nil, &stdout, &stderr), "db:seed"); err != nil {
		return errors.New(stdout.String() + stderr.String())
	}

	return nil
}

// TestASliceIsBoundAsOneValue runs each case of package bound on SQLite. The
// reports are in our words. One with a want must fail since the driver gets the
// whole slice as one value, and one without must pass.
func TestASliceIsBoundAsOneValue(t *testing.T) {
	refused := regexp.MustCompile(`unsupported type \S.*, a slice of `)
	for _, c := range bound.Queries {
		file, line := placeOf(c)
		t.Run(fmt.Sprint(line), func(t *testing.T) {
			conn, _ := openFile(t,
				"create table bound_tags (id integer primary key, name text not null)",
				"insert into bound_tags (id, name) values (1, 'a'), (2, 'b')")
			err := c(conn.Context(t.Context()))
			switch want := wantsWithin(t, file, line); {
			case len(want) == 0 && err != nil:
				t.Errorf("no analyzer reports the query, but it fails with %v", err)
			case len(want) > 0 && (err == nil || !refused.MatchString(err.Error())):
				t.Errorf("an analyzer reports the query, but the driver doesn't refuse a slice: %v", err)
			}
		})
	}
}

// openFile opens a new database in a file, as transactionConn says why, runs the
// statements, and gives its URL too.
func openFile(t *testing.T, statements ...string) (*db.DB, string) {
	t.Helper()
	url := "sqlite:" + filepath.Join(t.TempDir(), "database.sqlite")
	conn, err := db.Open(db.Config{URL: url}, sqlite.Driver)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = conn.Close() })
	for _, statement := range statements {
		if _, err := conn.Exec(context.Background(), statement); err != nil {
			t.Fatal(err)
		}
	}

	return conn, url
}

// wantsWithin returns the wants of the function that starts on a line of file,
// with those of the function literals in it.
func wantsWithin(t *testing.T, file string, line int) (wants []*regexp.Regexp) {
	t.Helper()
	fset := token.NewFileSet()
	f, err := parser.ParseFile(fset, file, nil, 0)
	if err != nil {
		t.Fatal(err)
	}
	starts := map[int]bool{}
	ast.Inspect(f, func(n ast.Node) bool {
		switch n.(type) {
		case *ast.FuncDecl, *ast.FuncLit:
			if fset.Position(n.Pos()).Line != line {
				return true
			}
			ast.Inspect(n, func(n ast.Node) bool {
				switch n.(type) {
				case *ast.FuncDecl, *ast.FuncLit:
					starts[fset.Position(n.Pos()).Line] = true
				}

				return true
			})

			return false
		}

		return true
	})
	for start := range starts {
		wants = append(wants, wantsAt(t, file, start)...)
	}

	return wants
}
