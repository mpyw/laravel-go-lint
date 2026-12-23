package oracle_test

import (
	"context"
	"errors"
	"fmt"
	"path/filepath"
	"runtime"
	"testing"

	"go.laravel.com/db"
	"go.laravel.com/db/sqlite"

	"example.com/app/database/transaction"
)

// Where a query runs, when a transaction is around it.
const (
	runsInside  = "runs inside the transaction"
	runsOutside = "runs outside the transaction"
	runsRefused = "is refused"
)

// TestAQueryWithAnOuterContextRunsOutside runs each case of package transaction
// against the framework. The reports are in txbypass's words, since the
// framework says nothing of a query outside the transaction. A query with a
// want must run outside it, or be refused since a nested transaction is open,
// and one without must run inside. Those of Deliberate have no want, and run
// outside.
func TestAQueryWithAnOuterContextRunsOutside(t *testing.T) {
	for group, cases := range map[string][]transaction.Case{"Contexts": transaction.Contexts, "Deliberate": transaction.Deliberate} {
		if len(cases) == 0 {
			t.Errorf("%s has no cases", group)
		}
		for _, c := range cases {
			_, line := startOf(c)
			t.Run(fmt.Sprintf("%s:%d", group, line), func(t *testing.T) {
				ran := false
				err := c(transactionConn(t).Context(t.Context()), func(ctx context.Context) error {
					ran = true
					// The wants of a function are read by the line it starts on.
					pc, _, _, _ := runtime.Caller(1)
					fn := runtime.FuncForPC(pc)
					file, line := fn.FileLine(fn.Entry())
					got, wants := whereRuns(t, ctx), wantsAt(t, file, line)
					if group == "Deliberate" {
						if got != runsOutside || len(wants) > 0 {
							t.Errorf("the function on line %d: the query %s, with %d wants, but it should run outside with none", line, got, len(wants))
						}
					} else if (got == runsInside) != (len(wants) == 0) {
						t.Errorf("the function on line %d: the query %s, but it has %d wants", line, got, len(wants))
					}

					return nil
				})
				if err != nil {
					t.Fatal(err)
				}
				if !ran {
					t.Error("the case runs no query")
				}
			})
		}
	}
}

// transactionConn opens a database in a file. One in memory has a single
// connection, for which a query outside a transaction would wait forever.
func transactionConn(t *testing.T) *db.DB {
	t.Helper()
	conn, err := db.Open(db.Config{URL: "sqlite:" + filepath.Join(t.TempDir(), "database.sqlite")}, sqlite.Driver)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = conn.Close() })

	return conn
}

// whereRuns runs a query with ctx, and tells where it runs.
func whereRuns(t *testing.T, ctx context.Context) string {
	t.Helper()
	_, err := db.SelectOne[int](ctx, "select 1")
	switch {
	case errors.Is(err, db.ErrSavepointOpen):
		return runsRefused
	case err != nil:
		t.Fatal(err)
	case db.InTransaction(ctx):
		return runsInside
	}

	return runsOutside
}
