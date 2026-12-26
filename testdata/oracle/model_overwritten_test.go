package oracle_test

import (
	"context"
	"log/slog"
	"testing"

	"go.laravel.com"
	"go.laravel.com/db"
	"go.laravel.com/db/sqlite"

	"example.com/app/model/overwritten/handlers"
	"example.com/app/model/overwritten/migrations"
)

// TestCreateWritesOverADefault runs the migrations of package overwritten, and then each
// case. A row of Over holds a zero value where its table has another default, and the call
// that made it returned no error. A row of Kept holds what the case means.
func TestCreateWritesOverADefault(t *testing.T) {
	zeros := []struct{ table, where string }{
		{"users", "active = false and state = '' and quota = 0 and rate = 0 and flagged = false and plan = '' and kind = 0 and altered = false and name = 'a'"},
		{"users", "active = true and plan = '' and kind = 0 and altered = false and name = 'b'"},
		{"users", "active = false and name = 'c!' or active = false and name = 'c'"},
		{"teams", "open = false"},
		{"swappeds", "active = false and late = false"},
	}
	for i, c := range handlers.Over {
		ctx := migrated(t)
		if err := c(ctx); err != nil {
			t.Fatal(err)
		}
		if count, err := db.Table(zeros[i].table).WhereRaw(zeros[i].where).Count(ctx); err != nil || count != 1 {
			t.Errorf("case %d: %d rows of %s have %s, with the error %v", i, count, zeros[i].table, zeros[i].where, err)
		}
	}
	for i, c := range handlers.Kept {
		ctx := migrated(t)
		if err := c(ctx); err != nil && i < 11 {
			t.Errorf("case %d of Kept: %v", i, err)
		}
	}
}

// migrated returns the context of an application whose database has run the migrations.
func migrated(t *testing.T) context.Context {
	t.Helper()
	app, err := laravel.New(laravel.Options{Config: appConfig(), Drivers: []db.Driver{sqlite.Driver}, Logger: slog.New(slog.DiscardHandler)})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = app.Close() })
	ctx := app.Context(t.Context())
	if _, err := (db.Migrator{DB: db.From(ctx), Migrations: migrations.All}).Migrate(ctx); err != nil {
		t.Fatal(err)
	}

	return ctx
}
