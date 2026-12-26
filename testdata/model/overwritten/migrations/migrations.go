// Package migrations creates the tables of package models, with defaults.
package migrations

import (
	"context"
	"database/sql"

	"go.laravel.com/db"
	"go.laravel.com/schema"
)

const table = "users"

func create(ctx context.Context) error {
	if err := schema.Create(ctx, table, func(t *schema.Blueprint) {
		t.ID()
		t.String("name")
		t.Boolean("active").Default(true)
		t.String("state").Default("draft").Index()
		t.Integer("quota").Default(10)
		t.Float("rate").Default(1.5)
		t.Boolean("flagged").Default(1)
		t.Boolean("banned").Default(false)
		t.Integer("role").Default(1)
		t.String("plan").Default("free")
		t.String("price").Default("free")
		t.Integer("kind").Default(2)
		t.String("note").Default("none").Nullable()
		t.String("locale").Default(db.Raw("'en'"))
		t.Boolean("changed").Default(true)
		t.Boolean("dropped").Default(true)
		t.Boolean("renamed").Default(true)
		t.Boolean("altered").Default(true)
		t.Boolean("redefined").Default(true)
		t.Boolean("tagged").Default(true)
		t.String("opted").Default("yes")
		t.String("untyped").Default("x")
		t.Timestamps()
	}); err != nil {
		return err
	}
	// The change creates this one again, where nothing runs it.
	if err := schema.Create(ctx, "doubleds", func(t *schema.Blueprint) {
		t.ID()
		t.String("name")
		t.Boolean("active").Default(true)
		t.Timestamps()
	}); err != nil {
		return err
	}
	// A blueprint of another connection, and a default that only some databases get.
	if err := db.From(ctx).Schema().Create(ctx, "teams", func(t *db.Blueprint) {
		t.ID()
		t.String("name")
		t.Boolean("open").Default(true)
		t.Timestamps()
		if sql.ErrNoRows != nil {
			t.Boolean("public").Default(true)
		}
		column := t.Boolean("listed")
		column.Nullable()
	}); err != nil {
		return err
	}
	for _, name := range []string{"helped"} {
		if err := createFlagged(ctx, name+"s"); err != nil {
			return err
		}
	}
	for _, create := range []func(context.Context, string, func(*schema.Blueprint)) error{schema.Create} {
		if err := create(ctx, "indirects", func(t *schema.Blueprint) { t.ID() }); err != nil {
			return err
		}
	}

	// Calls whose arguments come from another call, and defaults that aren't read.
	if db.From(ctx) == nil {
		if err := schema.Create(arguments(ctx)); err != nil {
			return err
		}
	}
	if err := schema.Create(ctx, "assigneds", func(t *schema.Blueprint) {
		t.ID()
		t.String("name")
		_ = t.Boolean("assigned").Default(true)
		column := t.Boolean("held")
		column.Default(true)
		t.Timestamps()
	}); err != nil {
		return err
	}
	if err := schema.Create(ctx, "morphs", func(t *schema.Blueprint) {
		t.ID()
		t.String("name")
		t.Boolean("open").Default(true)
		t.Timestamps()
	}); err != nil {
		return err
	}
	if err := schema.Alter(ctx, "morphs", func(t *schema.Blueprint) {
		if db.From(ctx) == nil {
			t.DropMorphs("taggable")
		}
	}); err != nil {
		return err
	}

	return nil
}

func arguments(ctx context.Context) (context.Context, string, func(*schema.Blueprint)) {
	return ctx, "spreads", func(t *schema.Blueprint) { t.ID() }
}

func createFlagged(ctx context.Context, name string) error {
	return schema.Create(ctx, name, flagged)
}

func flagged(t *schema.Blueprint) {
	t.ID()
	t.Timestamps()
	t.String("name")
	t.Boolean("shared").Default(true)
}

func change(ctx context.Context) error {
	if err := schema.Create(ctx, "moveds", func(t *schema.Blueprint) {
		t.ID()
		t.String("name")
		t.Boolean("active").Default(true)
		t.Timestamps()
	}); err != nil {
		return err
	}
	if err := schema.Create(ctx, "removeds", func(t *schema.Blueprint) {
		t.ID()
		t.String("name")
		t.Boolean("active").Default(true)
		t.Timestamps()
	}); err != nil {
		return err
	}
	if err := schema.Create(ctx, "swappeds", func(t *schema.Blueprint) {
		t.ID()
		t.String("name")
		t.Boolean("active").Default(true)
		t.Timestamps()
		t.Boolean("late").Default(true)
	}); err != nil {
		return err
	}
	if db.From(ctx) == nil {
		// Nothing runs this, but the analyzer can't tell.
		if _, err := db.Exec(ctx, "ALTER TABLE users ALTER COLUMN redefined SET DEFAULT false"); err != nil {
			return err
		}
		if err := schema.Create(ctx, "doubleds", func(t *schema.Blueprint) {
			t.ID()
			t.String("name")
			t.Boolean("active").Default(true)
		}); err != nil {
			return err
		}
	}
	if err := schema.Rename(ctx, "moveds", "moved_on"); err != nil {
		return err
	}
	if err := schema.DropIfExists(ctx, "removeds"); err != nil {
		return err
	}

	return schema.Alter(ctx, table, func(t *schema.Blueprint) {
		t.Boolean("changed").Default(false).Change()
		if db.From(ctx) == nil {
			// Nothing runs this either.
			t.DropColumn("dropped")
			t.RenameColumn("renamed", "moved_to")
		}
		t.String("untyped").Change()
		// An Alter may be there for the rows of the table, so its default doesn't count.
		t.Boolean("legacy").Default(true)
		t.Boolean("swapped_in").Nullable()
	})
}

var All = []db.Migration{
	{Name: "2026_01_01_000000_create", Run: create},
	{Name: "2026_01_02_000000_change", Run: change},
}
