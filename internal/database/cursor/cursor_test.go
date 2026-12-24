package cursor

import (
	"go/ast"
	"slices"
	"strings"
	"testing"

	"github.com/mpyw/laravel-go-lint/internal/framework"
)

// loop is what the check takes from the framework, by package and function: a
// cursor holds the transaction until its loop ends, and refuses the other work of
// its context, a cursor whose query fails holds nothing, and what runs in a
// transaction.
var loop = map[string]map[string]string{
	"db": {
		"*level.take": `
		if holder.kind != statementHold && holder.branch == b {
			if holder.kind == cursorHold {
				return nil, ErrCursorOpen
			}
`,
		"Cursor": `
		rows, err := conn.query(ctx, cursorHold, query, args)
		yieldRows(rows, source{}, err, yield)
`,
		"*Query.Cursor": `
		rows, source, err := q.query(ctx, cursorHold)
		yieldRows(rows, source, err, yield)
`,
		"yieldRows": `
	if err != nil {
		yield(zero, err)
		return
	}
	defer rows.Close()
`,
		"Transaction":                  `.attempt(ctx, 1, fn)`,
		"TransactionValue":             `attemptValue(ctx, connection(ctx, "db.TransactionValue"), 1, fn)`,
		"TransactionWithAttempts":      `.attempt(ctx, attempts, fn)`,
		"TransactionValueWithAttempts": `attemptValue(ctx, connection(ctx, "db.TransactionValueWithAttempts"), attempts, fn)`,
		"*DB.attempt":                  `d.transaction(ctx, func(tx *DB) error { return fn(tx.Context(ctx)) })`,
		"Migrator.run": `
	if migration.NoTransaction {
		if err := migration.Run(m.DB.Context(ctx)); err != nil {
			return err
		}
`,
	},
	"model": {
		"*Builder[T].Cursor": `
	return b.query.Cursor[T](b.context(ctx))
`,
	},
	"laravel": {
		"*App.runSeeders": `
	err := db.Transaction(conn.Context(ctx), func(ctx context.Context) error {
		for _, seeder := range seeders {
			if err := run.call(ctx, seeder); err != nil {
				return err
			}
		}
`,
		"*seedRun.call": `
	err := seeder.Run(runCtx)
`,
	},
}

func TestTheLoopIsTheFrameworks(t *testing.T) {
	pkgs := framework.Builders(t)
	sources := map[string]map[string]string{
		"db":      framework.Sources(pkgs[0]),
		"model":   framework.Sources(pkgs[1]),
		"laravel": framework.Sources(framework.Root(t)),
	}
	for pkg, functions := range loop {
		for name, part := range functions {
			if got := sources[pkg][name]; !strings.Contains(got, part) {
				t.Errorf("%s of %s is\n%s\nwithout\n%s", name, pkg, got, part)
			}
		}
	}

	var cursors, transactions []string
	for name, source := range sources["db"] {
		if strings.Contains(source, "cursorHold") {
			cursors = append(cursors, name)
		}
		if ast.IsExported(name) && strings.HasPrefix(name, "Transaction") {
			transactions = append(transactions, name)
		}
	}
	slices.Sort(cursors)
	if want := []string{"*Query.Cursor", "*level.take", "Cursor"}; !slices.Equal(cursors, want) {
		t.Errorf("the functions with a cursor's hold are %v, want %v", cursors, want)
	}
	slices.Sort(transactions)
	want := []string{"Transaction", "TransactionOutcome.String", "TransactionValue", "TransactionValueWithAttempts", "TransactionWithAttempts"}
	if !slices.Equal(transactions, want) {
		t.Errorf("the functions named for a transaction are %v, want %v", transactions, want)
	}
}

func TestWordsAreTheFrameworks(t *testing.T) {
	words := ""
	for _, file := range framework.Builders(t)[0].Syntax {
		ast.Inspect(file, func(n ast.Node) bool {
			if spec, ok := n.(*ast.ValueSpec); ok && spec.Names[0].Name == "ErrCursorOpen" {
				words = spec.Values[0].(*ast.CallExpr).Args[0].(*ast.BasicLit).Value
			}

			return true
		})
	}
	if want := `"db: ` + openWords + `"`; words != want {
		t.Errorf("ErrCursorOpen is %s, want %s", words, want)
	}
}
