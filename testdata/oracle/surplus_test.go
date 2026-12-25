package oracle_test

import (
	"fmt"
	"testing"

	"go.laravel.com/db"

	"example.com/app/database/bound"
)

// TestSQLiteRunsAQueryWithAValueWithoutAPlaceholder runs each query of
// bound.Surplus on SQLite. Each must run without an error, those with a want too,
// which is what a report says of them.
func TestSQLiteRunsAQueryWithAValueWithoutAPlaceholder(t *testing.T) {
	for _, c := range bound.Surplus {
		file, line := placeOf(c)
		t.Run(fmt.Sprint(line), func(t *testing.T) {
			conn, _ := openFile(t,
				"create table bound_tags (id integer primary key, name text not null)",
				"insert into bound_tags (id, name) values (1, 'a'), (2, 'b')")
			// The wants of this case are read so that TestMain knows that it ran.
			wantsWithin(t, file, line)
			if err := c(conn.Context(t.Context())); err != nil {
				t.Errorf("the query fails with %v", err)
			}
		})
	}
}

// TestAValueWithoutAPlaceholderGoesToALaterOne shows what SQLite does with such a
// value that a later ? of the query takes: the condition compares with it.
func TestAValueWithoutAPlaceholderGoesToALaterOne(t *testing.T) {
	conn, _ := openFile(t,
		"create table bound_tags (id integer primary key, name text not null)",
		"insert into bound_tags (id, name) values (1, 'a')")
	found, err := db.Table("bound_tags").WhereRaw("id > ?", 0, 5).Where("name", "=", "a").Exists(conn.Context(t.Context()))
	if err != nil || found {
		t.Errorf("the query finds %t, %v, but name should get the value 5 and find nothing", found, err)
	}
}
