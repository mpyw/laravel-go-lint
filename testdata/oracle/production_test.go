package oracle_test

import (
	"bytes"
	"context"
	"database/sql"
	"database/sql/driver"
	"errors"
	"fmt"
	"io"
	"maps"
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

	"example.com/app/database/aliasedlock"
	"example.com/app/database/online"
	"example.com/app/database/placed"
	lists "example.com/app/database/seeded"
)

// The cases of packages placed, online, and aliasedlock pass on SQLite, and fail on MySQL or on
// PostgreSQL, which no test here has. So their SQL for that database goes to a
// recording driver, and the tests compare it with what the database refuses, by its
// manual, or, for a lock, as PostgreSQL 18.6 and MySQL 26.7.0 did when they were given it.

// A statement is SQL that the framework gave to a recorder.
type statement struct {
	sql string
	// inside is whether it is in a transaction.
	inside bool
}

// A recorder is a db.Driver of a database that takes every statement. Every count is
// 1, no other query finds a row, and nothing exists but a table.
type recorder struct {
	dialect    db.Dialect
	statements []statement
	// queries are the statements that return rows.
	queries []string
}

func (*recorder) Schemes() []string { return []string{"recorded"} }

func (r *recorder) Open(db.Config) (*sql.DB, db.Dialect, error) {
	return sql.OpenDB(connector{r}), r.dialect, nil
}

func (*recorder) Failure(error) db.Failure { return db.OtherFailure }

func (*recorder) Code(error) string { return "" }

type connector struct{ *recorder }

func (c connector) Connect(context.Context) (driver.Conn, error) {
	return &recorded{recorder: c.recorder}, nil
}

func (c connector) Driver() driver.Driver { return nil }

type recorded struct {
	*recorder
	inside bool
}

func (*recorded) Prepare(string) (driver.Stmt, error) { return nil, errors.New("nothing is prepared") }

func (*recorded) Close() error { return nil }

func (c *recorded) Begin() (driver.Tx, error) { c.inside = true; return c, nil }

// BeginTx takes any isolation level, which database/sql refuses for Begin alone.
func (c *recorded) BeginTx(context.Context, driver.TxOptions) (driver.Tx, error) { return c.Begin() }

func (c *recorded) Commit() error { c.inside = false; return nil }

func (c *recorded) Rollback() error { c.inside = false; return nil }

func (c *recorded) ExecContext(_ context.Context, sql string, _ []driver.NamedValue) (driver.Result, error) {
	c.statements = append(c.statements, statement{sql, c.inside})

	return driver.RowsAffected(1), nil
}

func (c *recorded) QueryContext(_ context.Context, sql string, _ []driver.NamedValue) (driver.Rows, error) {
	c.queries = append(c.queries, sql)
	switch {
	case strings.HasPrefix(sql, "select pg_try_advisory_xact_lock("), strings.HasPrefix(sql, "select count(*) from information_schema"):
		return &row{value: int64(1)}, nil
	case strings.HasPrefix(sql, "select exists("):
		return &row{value: false}, nil
	}

	return none{}, nil
}

// A row is the only one of its query.
type row struct {
	value driver.Value
	done  bool
}

func (*row) Columns() []string { return []string{"value"} }

func (*row) Close() error { return nil }

func (r *row) Next(dest []driver.Value) error {
	if r.done {
		return io.EOF
	}
	dest[0], r.done = r.value, true

	return nil
}

// none are the rows of the table of migrations when none has run.
type none struct{}

func (none) Columns() []string { return []string{"id", "migration", "batch"} }

func (none) Close() error { return nil }

func (none) Next([]driver.Value) error { return io.EOF }

// recording opens a database that records its statements.
func recording(t *testing.T, dialect db.Dialect) (*db.DB, *recorder) {
	t.Helper()
	r := &recorder{dialect: dialect}
	conn, err := db.Open(db.Config{URL: "recorded:"}, r)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = conn.Close() })

	return conn, r
}

// placement is a column's place, which MySQL and MariaDB have in alter table and not
// in create table.
var placement = regexp.MustCompile("^create table .* (?:after `\\w+`|first)[,)]")

// TestAPlaceInANewTableIsInItsSQL runs each case of package placed. SQLite must take
// it. MySQL and MariaDB must get a create table with a column's place exactly when it
// has a want.
func TestAPlaceInANewTableIsInItsSQL(t *testing.T) {
	for i, c := range placed.Tables {
		file, line := placeOf(c)
		t.Run(fmt.Sprintf("%d:%d", i, line), func(t *testing.T) {
			conn, _ := openFile(t, "create table users (id integer primary key, name text not null)")
			if err := c(conn.Context(t.Context())); err != nil {
				t.Errorf("SQLite refuses the case with %v", err)
			}
			reported := len(wantsWithin(t, file, line)) > 0
			for _, dialect := range []db.Dialect{db.MySQL, db.MariaDB} {
				conn, r := recording(t, dialect)
				if err := c(conn.Context(t.Context())); err != nil {
					t.Fatal(err)
				}
				if places := placement.MatchString(r.statements[0].sql); places != reported {
					t.Errorf("the case has a report: %t, but %s gets %q", reported, dialect, r.statements[0].sql)
				}
			}
		})
	}
}

// TestAnIndexBuiltOnlineIsInATransaction migrates each case of package online. SQLite
// must take it. PostgreSQL must get a create index concurrently in a transaction, which
// it refuses there, exactly when the case has a want.
func TestAnIndexBuiltOnlineIsInATransaction(t *testing.T) {
	for i, migration := range online.Migrations {
		file, line := placeOf(migration.Run)
		t.Run(fmt.Sprintf("%d:%s", i, migration.Name), func(t *testing.T) {
			migrate := func(conn *db.DB) {
				t.Helper()
				if ran, err := (db.Migrator{DB: conn, Migrations: []db.Migration{migration}}).Migrate(t.Context()); err != nil || ran != 1 {
					t.Fatalf("%s runs %d migrations: %v", conn.Dialect(), ran, err)
				}
			}
			conn, _ := openFile(t, "create table posts (id integer primary key, slug text not null, title text not null)")
			migrate(conn)
			conn, r := recording(t, db.Postgres)
			migrate(conn)
			refused := false
			for _, s := range r.statements {
				refused = refused || s.inside && strings.Contains(s.sql, "index concurrently ")
			}
			if reported := len(wantsWithin(t, file, line)) > 0; reported != refused {
				t.Errorf("the case has a report: %t, but PostgreSQL gets %+v", reported, r.statements)
			}
		})
	}
}

var (
	// lockedNames are the names of a lock.
	lockedNames = regexp.MustCompile("for (?:update|share) of ([^ ]+(?:, [^ ]+)*)")
	// tableNames are what a query calls a table: its alias in the second group, or its own
	// name in the first. A subquery has its alias in the third.
	tableNames = regexp.MustCompile("(?:from|join) (?:[\"`]\\w+[\"`]\\.)?([\"`]\\w+[\"`])(?: as ([\"`]\\w+[\"`]))?|\\) as ([\"`]\\w+[\"`])")
)

// unresolved reports whether a query locks a name that it gives no table.
func unresolved(sql string) bool {
	lock := lockedNames.FindStringSubmatch(sql)
	if lock == nil {
		return false
	}
	named := map[string]bool{}
	for _, m := range tableNames.FindAllStringSubmatch(sql, -1) {
		switch {
		case m[3] != "":
			named[m[3]] = true
		case m[2] != "":
			named[m[2]] = true
		default:
			named[m[1]] = true
		}
	}

	return slices.ContainsFunc(strings.Split(lock[1], ", "), func(name string) bool { return !named[strings.TrimSuffix(name, ")")] })
}

// TestALockOfANameThatIsntTheAliasIsInItsSQL runs each case of package aliasedlock. SQLite
// must take it, and so must MariaDB, whose lock has no names. PostgreSQL and MySQL must get
// a lock of a name that the query gives no table exactly when the case has a want.
func TestALockOfANameThatIsntTheAliasIsInItsSQL(t *testing.T) {
	for i, c := range aliasedlock.Queries {
		file, line := placeOf(c)
		t.Run(fmt.Sprintf("%d:%d", i, line), func(t *testing.T) {
			conn, _ := openFile(t, "create table orders (id integer primary key, customer_id integer)", "create table customers (id integer primary key)",
				"insert into customers values (1)", "insert into orders values (1, 1)")
			if err := c(conn.Context(t.Context())); err != nil {
				t.Errorf("SQLite refuses the case with %v", err)
			}
			reported := len(wantsWithin(t, file, line)) > 0
			for _, dialect := range []db.Dialect{db.Postgres, db.MySQL, db.MariaDB} {
				conn, r := recording(t, dialect)
				// No query finds a row, which some of the cases take for an error.
				_ = c(conn.Context(t.Context()))
				if len(r.queries)+len(r.statements) == 0 {
					t.Fatalf("%s gets no statement", dialect)
				}
				if refused := slices.ContainsFunc(r.queries, unresolved); refused != (reported && dialect != db.MariaDB) {
					t.Errorf("the case has a report: %t, but %s gets %q", reported, dialect, r.queries)
				}
			}
		})
	}
}

// TestAnIndexOnAMissingColumnFailsOnSQLite shows why no analyzer reports an index on a
// column that a new table doesn't have: a test on SQLite fails too.
func TestAnIndexOnAMissingColumnFailsOnSQLite(t *testing.T) {
	conn, _ := openFile(t)
	err := conn.Schema().Create(t.Context(), "posts", func(table *db.Blueprint) {
		table.ID()
		table.Index("slug")
	})
	if err == nil || !strings.Contains(err.Error(), "slug") {
		t.Errorf("SQLite takes an index on a column that isn't there: %v", err)
	}
}

// TestASeederWithTheNameOfAnotherNeverRuns runs db:seed with each list of package
// seeded, and with each function that registers a package's. A list with a want has a
// seeder that is reported, so fewer functions run than the list has entries.
func TestASeederWithTheNameOfAnotherNeverRuns(t *testing.T) {
	both := map[string]int{"users": 1, "teams": 1}
	for _, c := range []struct {
		name string
		list []laravel.Seeder
		// ran are the runs of each function.
		ran map[string]int
	}{
		{"All", lists.All, both},
		{"Twice", lists.Twice, map[string]int{"users": 1}},
		{"Literals", lists.Literals, map[string]int{"first": 1}},
		{"Methods", lists.Methods, map[string]int{"a": 1}},
		{"Options", lists.Options.Seeders, map[string]int{"shared": 1}},
		{"Fixed", lists.Fixed, both},
	} {
		t.Run(c.name, func(t *testing.T) {
			ran := seeding(t, laravel.Options{Seeders: c.list})
			if !maps.Equal(ran, c.ran) {
				t.Errorf("db:seed runs %v, not %v", ran, c.ran)
			}
			file, lines := listLines(t, "../database/seeded/seeded.go", c.name)
			reported := 0
			for _, line := range lines {
				reported += len(wantsAt(t, file, line))
			}
			runs := 0
			for _, n := range c.ran {
				runs += n
			}
			if len(c.list)-runs != reported {
				t.Errorf("%d of %d seeders run, but %d are reported", runs, len(c.list), reported)
			}
		})
	}
	for _, register := range []registering{lists.Register, lists.RegisterList} {
		file, line := placeOf(register)
		t.Run(fmt.Sprint(line), func(t *testing.T) {
			if ran := seeding(t, laravel.Options{Packages: []laravel.Package{register}}); !maps.Equal(ran, map[string]int{"users": 1}) {
				t.Errorf("db:seed runs %v, not only users", ran)
			}
			if len(wantsAt(t, file, line)) != 1 {
				t.Error("the later seeder has no want")
			}
		})
	}
}

// A registering is a package that is only what it registers.
type registering func(app *laravel.Registrar)

func (r registering) Register(app *laravel.Registrar) error { r(app); return nil }

// seeding runs db:seed on an application with the options, and gives the runs of each
// function of package seeded.
func seeding(t *testing.T, options laravel.Options) map[string]int {
	t.Helper()
	clear(lists.Ran)
	cfg := config.Default()
	cfg.App.Env = config.Local
	cfg.App.Key = crypt.GenerateKey(cfg.App.Cipher)
	cfg.App.BasePath = t.TempDir()
	_, cfg.Database.URL = openFile(t)
	options.Config, options.Drivers = cfg, []db.Driver{sqlite.Driver}
	application, err := laravel.New(options)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = application.Close() })
	var out bytes.Buffer
	if err := application.Call(t.Context(), console.New(nil, &out, &out), "db:seed"); err != nil {
		t.Fatalf("%v: %s", err, &out)
	}

	return lists.Ran
}
