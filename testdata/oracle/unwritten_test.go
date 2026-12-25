package oracle_test

import (
	"context"
	"go/parser"
	"go/token"
	"reflect"
	"testing"
	"time"

	"go.laravel.com/db"
	"go.laravel.com/db/sqlite"
	"go.laravel.com/model"

	"example.com/app/model/unwritten"
)

// TestWhatAnUpdatingHookSetsIsNotWritten runs model.Update, or model.Save, with each
// hook of package unwritten, which modelwrite reports in words of ours, since the
// framework says nothing. A row must hold what a hook without a report sets, and
// not what one with a report does.
func TestWhatAnUpdatingHookSetsIsNotWritten(t *testing.T) {
	lost, written := false, true
	old := time.Date(1999, 1, 1, 0, 0, 0, 0, time.UTC)
	hooked[unwritten.Embedded](t, (*unwritten.Embedded).Updating, lost, map[string]any{"posted_by": "someone"})
	hooked[unwritten.Plain](t, (*unwritten.Plain).Updating, lost, map[string]any{"slug": "old"})
	hooked[unwritten.ByValue](t, unwritten.ByValue.Updating, lost, map[string]any{"slug": "x"})
	hooked[unwritten.Counted](t, (*unwritten.Counted).Updating, lost, map[string]any{"views": int64(1)})
	hooked[unwritten.Added](t, (*unwritten.Added).Updating, lost, map[string]any{"views": int64(1)})
	hooked[unwritten.Itself](t, (*unwritten.Itself).Updating, lost, map[string]any{"slug": "none"})
	hooked[unwritten.Stamped](t, (*unwritten.Stamped).Updating, lost, map[string]any{"updated_at": old})
	hooked[unwritten.Ignored](t, (*unwritten.Ignored).Updating, lost, nil)
	hooked[unwritten.Read](t, (*unwritten.Read).Updating, lost, map[string]any{"slug": "old", "title": "x"})
	hooked[unwritten.Written](t, (*unwritten.Written).Updating, written, map[string]any{"slug": "old"})
	hooked[unwritten.Before](t, (*unwritten.Before).Updating, written, map[string]any{"slug": "old"})
	hooked[unwritten.Synced](t, (*unwritten.Synced).Updating, written, map[string]any{"title": "New"})
	hooked[unwritten.Helped](t, (*unwritten.Helped).Updating, written, map[string]any{"slug": "x"})
	hooked[unwritten.Passed](t, (*unwritten.Passed).Updating, written, map[string]any{"slug": "x"})
	hooked[unwritten.Keyed](t, (*unwritten.Keyed).Updating, written, map[string]any{"slug": "x"})
	hooked[unwritten.Aliased](t, (*unwritten.Aliased).Updating, written, map[string]any{"slug": "x"})
	hooked[unwritten.Outer](t, (*unwritten.Outer).Updating, written, map[string]any{"slug": "x"})
}

// hooked updates a row of T, whose hook is method, and reads the columns of values,
// which the hook sets to them. They are in the row only when written, and the model
// in memory has them either way.
func hooked[T any](t *testing.T, method any, written bool, values map[string]any) {
	t.Helper()
	file, line := placeOf(method)
	name := reflect.TypeFor[T]().Name()
	t.Run(name, func(t *testing.T) {
		if reported := len(wantsWithin(t, file, declAt(t, file, line))) > 0; reported == written {
			t.Errorf("the hook has a want: %t", reported)
		}
		conn, err := db.Open(db.Config{URL: "sqlite::memory:"}, sqlite.Driver)
		if err != nil {
			t.Fatal(err)
		}
		t.Cleanup(func() { _ = conn.Close() })
		ctx := conn.Context(context.Background())
		table := db.TableName(name)
		for _, statement := range []string{
			"create table " + table + " (id integer primary key, title text default 'Old', slug text default 'NONE', views integer default 0, updated_at datetime default '2000-01-01 00:00:00', posted_by text default '')",
			"insert into " + table + " (id) values (1)",
		} {
			if _, err := conn.Exec(ctx, statement); err != nil {
				t.Fatal(err)
			}
		}
		m, err := model.Find[T](ctx, 1)
		if err != nil {
			t.Fatal(err)
		}
		fields := db.Fields(reflect.TypeFor[T]())
		if err := model.Update(ctx, &m, db.Values{fields[1].Column: "New"}); err != nil && name != "Ignored" {
			t.Fatal(err)
		}
		row, err := model.Find[T](ctx, 1)
		if err != nil {
			t.Fatal(err)
		}
		for _, f := range fields {
			value, ok := values[f.Column]
			if !ok {
				continue
			}
			stored := f.Value(reflect.ValueOf(row)).Interface()
			if got := same(stored, value); got != written {
				t.Errorf("the row's %s is %v, and the hook set %v: written is %t", f.Column, stored, value, got)
			}
		}
	})
}

// same reports whether a column holds value.
func same(stored, value any) bool {
	if at, ok := stored.(time.Time); ok {
		return at.Equal(value.(time.Time))
	}

	return stored == value
}

// declAt returns the line on which the function of file that holds line starts.
func declAt(t *testing.T, file string, line int) int {
	t.Helper()
	fset := token.NewFileSet()
	f, err := parser.ParseFile(fset, file, nil, 0)
	if err != nil {
		t.Fatal(err)
	}
	for _, decl := range f.Decls {
		if fset.Position(decl.Pos()).Line <= line && line <= fset.Position(decl.End()).Line {
			return fset.Position(decl.Pos()).Line
		}
	}
	t.Fatalf("no function of %s holds line %d", file, line)

	return 0
}
