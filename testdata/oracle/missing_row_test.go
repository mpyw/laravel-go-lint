package oracle_test

import (
	"errors"
	"fmt"
	"reflect"
	"runtime"
	"testing"

	"go.laravel.com/db"
	"go.laravel.com/db/sqlite"

	"example.com/app/database/missing"
)

// TestAMissingRowIsNotErrNoRowsExactlyWhereItIsReported runs each case of
// package missing on an empty table. The error of each is a
// *db.NotFoundError, and the case takes it for a missing row exactly where no
// analyzer reports its comparison.
func TestAMissingRowIsNotErrNoRowsExactlyWhereItIsReported(t *testing.T) {
	conn, err := db.Open(db.Config{URL: "sqlite::memory:"}, sqlite.Driver)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = conn.Close() })
	ctx := conn.Context(t.Context())
	if _, err := conn.Exec(ctx, "create table users (id integer primary key, name text not null)"); err != nil {
		t.Fatal(err)
	}
	for _, c := range missing.Cases {
		fn := runtime.FuncForPC(reflect.ValueOf(c).Pointer())
		file, line := fn.FileLine(fn.Entry())
		t.Run(fmt.Sprintf("%d", line), func(t *testing.T) {
			taken, err := c(ctx)
			if _, ok := errors.AsType[*db.NotFoundError](err); !ok {
				t.Fatalf("the query fails with %v, not a missing row", err)
			}
			if reported := len(wantsAt(t, file, line)) > 0; reported == taken {
				t.Errorf("reported is %v, and the case takes the missing row for one: %v", reported, taken)
			}
		})
	}
}
