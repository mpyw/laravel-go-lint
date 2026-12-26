// Command server migrates its database, and creates models.
package main

import (
	"context"

	"go.laravel.com/db"
	"go.laravel.com/model"

	"example.com/app/model/overwritten/handlers"
	"example.com/app/model/overwritten/migrations"
	"example.com/app/model/overwritten/models"
)

func main() { // want `^model\.Create at example\.com/app/model/overwritten/handlers/handlers\.go:15 writes false to users\.active, not the column's default true` `^model\.Create at example\.com/app/model/overwritten/handlers/handlers\.go:15 writes "" to users\.state, not the column's default "draft"` `^model\.Create at example\.com/app/model/overwritten/handlers/handlers\.go:15 writes 0 to users\.quota, not the column's default 10` `^model\.Create at example\.com/app/model/overwritten/handlers/handlers\.go:15 writes 0 to users\.rate, not the column's default 1\.5` `^model\.Create at example\.com/app/model/overwritten/handlers/handlers\.go:15 writes false to users\.flagged, not the column's default 1` `^model\.Create at example\.com/app/model/overwritten/handlers/handlers\.go:15 writes "" to users\.plan, not the column's default "free"` `^model\.Create at example\.com/app/model/overwritten/handlers/handlers\.go:15 writes 0 to users\.kind, not the column's default 2` `^model\.Create at example\.com/app/model/overwritten/handlers/handlers\.go:15 writes false to users\.altered, not the column's default true` `^model\.Create at example\.com/app/model/overwritten/handlers/handlers\.go:19 writes "" to users\.plan, not the column's default "free"` `^model\.Create at example\.com/app/model/overwritten/handlers/handlers\.go:19 writes 0 to users\.kind, not the column's default 2` `^model\.Create at example\.com/app/model/overwritten/handlers/handlers\.go:19 writes false to users\.altered, not the column's default true` `^model\.Create at example\.com/app/model/overwritten/handlers/handlers\.go:23 writes false to users\.active, not the column's default true` `^model\.Create at example\.com/app/model/overwritten/handlers/handlers\.go:23 writes false to users\.altered, not the column's default true` `^model\.Create at example\.com/app/model/overwritten/handlers/handlers\.go:32 writes false to teams\.open, not the column's default true` `^model\.Create at example\.com/app/model/overwritten/handlers/handlers\.go:35 writes false to swappeds\.active, not the column's default true` `^model\.Create at example\.com/app/model/overwritten/handlers/handlers\.go:35 writes false to swappeds\.late, not the column's default true`
	_ = db.Migrator{Migrations: migrations.All}
	_ = handlers.Over
}

// signUp is in the program itself, so it has the report.
func signUp(ctx context.Context, name string) error {
	return model.Create(ctx, &models.Team{Name: name, Public: true}) // want `^model\.Create writes false to teams\.open, not the column's default true, since its literal leaves out Team\.Open: tag Team\.Open .db:",default"., and make it a pointer if Create must still write false$`
}

var _ = signUp

// A call outside every function has the report too.
var _ = model.Create(context.Background(), &models.Team{Name: "v", Public: true}) // want `^model\.Create writes false to teams\.open`
