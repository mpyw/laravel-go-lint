// Package handlers creates models. The reports are on the function main of package server.
package handlers

import (
	"context"

	"go.laravel.com/db"
	"go.laravel.com/model"

	"example.com/app/model/overwritten/models"
)

// Over are the cases whose row has a zero value where the table has another default.
var Over = []func(context.Context) error{
	func(ctx context.Context) error { return model.Create(ctx, &models.User{Name: "a"}) },
	func(ctx context.Context) error {
		u := &models.User{Name: "b", Active: true, State: "new", Quota: 1, Rate: 2, Flagged: true, Role: models.Admin}

		return model.Create(ctx, u)
	},
	func(ctx context.Context) error {
		var u = models.User{Name: "c", State: "new", Quota: 1, Rate: 2, Flagged: true, Role: models.Admin, Kind: 1, Locale: "ja", Plan: models.Pro}
		if err := model.Create(ctx, &u); err != nil {
			return err
		}
		// What the function reads says nothing of the column.
		u.Name = u.Name + "!"

		return nil
	},
	func(ctx context.Context) error {
		return model.Create(ctx, &models.Team{Name: "t"})
	},
	func(ctx context.Context) error {
		return model.Create(ctx, &models.Swapped{Name: "s"})
	},
}

// Kept are the cases without a report, whose row holds what the code means.
var Kept = []func(context.Context) error{
	// The field is set in the literal, or after it.
	func(ctx context.Context) error {
		u := &models.User{Name: "d", State: "new"}
		u.Quota = 0

		return model.Create(ctx, u)
	},
	// The model is given to another function first.
	func(ctx context.Context) error {
		u := models.User{Name: "e"}
		fill(&u)

		return model.Create(ctx, &u)
	},
	// A literal without keys.
	func(ctx context.Context) error { return model.Create(ctx, &models.User{}) },
	// The model has a hook.
	func(ctx context.Context) error { return model.Create(ctx, &models.Hooked{Name: "f"}) },
	// The column is set after the row is made.
	func(ctx context.Context) error {
		u := &models.Swapped{Name: "g", Active: true}
		if err := model.Create(ctx, u); err != nil {
			return err
		}
		u.Late = true

		return model.Save(ctx, u)
	},
	func(ctx context.Context) error {
		u := &models.Swapped{Name: "h", Late: true}
		if err := model.Create(ctx, u); err != nil {
			return err
		}

		return model.Update(ctx, u, db.Values{"active": true})
	},
	// Another function makes the model.
	func(ctx context.Context) error { return model.Create(ctx, blank()) },
	func(ctx context.Context) error {
		u := blank()

		return model.Create(ctx, u)
	},
	// The variable holds another value in each turn of a loop.
	func(ctx context.Context) error {
		u := &models.Swapped{Name: "i"}
		for range 1 {
			if err := model.Create(ctx, u); err != nil {
				return err
			}
		}

		return nil
	},
	// Another process, or a function in between.
	func(ctx context.Context) error {
		u := &models.Swapped{Name: "j"}
		create := func() error { return model.Create(ctx, u) }

		return create()
	},
	// The model was made elsewhere.
	func(ctx context.Context) error {
		var u models.Swapped
		u.Name = "k"

		return model.Create(ctx, &u)
	},
	// Each of the other tables is changed, or made twice.
	func(ctx context.Context) error { return model.Create(ctx, &models.Removed{Name: "l"}) },
	func(ctx context.Context) error { return model.Create(ctx, &models.Doubled{Name: "m"}) },
	func(ctx context.Context) error { return model.Create(ctx, &models.Helped{Name: "n"}) },
	func(ctx context.Context) error { return model.Create(ctx, &models.Indirect{Name: "o"}) },
	func(ctx context.Context) error { return model.Create(ctx, &models.Unsettled{Active: false}) },
}

// Unread are the cases that aren't read.
var Unread = []func(context.Context) error{
	func(ctx context.Context) error { return model.Create(ctx, &models.Assigned{Name: "a"}) },
	func(ctx context.Context) error { return model.Create(ctx, &models.Morph{Name: "m"}) },
	func(ctx context.Context) error { return model.Create(ctx, &models.Odd{Name: "o"}) },
	func(ctx context.Context) error {
		return model.Create(ctx, &struct {
			ID   int64
			Name string
		}{Name: "n"})
	},
	func(ctx context.Context) error {
		return model.Create(ctx, &models.Team{0, model.Model{}, "p", false, false})
	},
	func(ctx context.Context) error { return model.Create(ctx, shared) },
	later,
}

var shared = &models.Team{Name: "shared"}

func later(ctx context.Context) error {
	var u *models.Team
	u = &models.Team{Name: "q"}

	return model.Create(ctx, u)
}

func fill(u *models.User) { u.Active = true }

func blank() *models.Swapped { return &models.Swapped{Name: "blank", Active: true, Late: true} }
