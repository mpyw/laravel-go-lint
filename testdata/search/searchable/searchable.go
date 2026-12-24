// Package searchable holds the cases of the values that an application lists as its
// searchable models. Each of those with a report stops the boot.
package searchable

import (
	"go.laravel.com"

	"example.com/app/search/models"
)

// An Alias is another name of a pointer.
type Alias = *models.Post

// A Pointer has a name of its own.
type Pointer *models.Post

// Lists are the lists of an application.
var Lists = []func() laravel.Options{
	func() laravel.Options {
		return laravel.Options{Searchable: []any{&models.Post{}}} // want `laravel.Options.Searchable lists \*models.Post, which isn't a model: list a zero value of each model type, such as models.Post{}`
	},
	func() laravel.Options {
		return laravel.Options{Searchable: []any{new(models.Post)}} // want `laravel.Options.Searchable lists \*models.Post, which isn't a model: list a zero value of each model type, such as models.Post{}`
	},
	func() laravel.Options {
		return laravel.Options{Searchable: []any{Alias(nil)}} // want `laravel.Options.Searchable lists \*models.Post, which isn't a model: list a zero value of each model type, such as models.Post{}`
	},
	func() laravel.Options {
		return laravel.Options{Searchable: []any{Pointer(nil)}} // want `laravel.Options.Searchable lists searchable.Pointer, which isn't a model: list a zero value of each model type, such as models.Post{}`
	},
	func() laravel.Options {
		return laravel.Options{Searchable: []any{nil}} // want `laravel.Options.Searchable lists <nil>, which isn't a model: list a zero value of each model type, such as models.Post{}`
	},
	func() laravel.Options {
		return laravel.Options{Searchable: []any{"posts"}} // want `laravel.Options.Searchable lists string, which isn't a model: list a zero value of each model type, such as models.Post{}`
	},
	func() laravel.Options {
		return laravel.Options{Searchable: []any{0: []models.Post{}}} // want `laravel.Options.Searchable lists \[\]models.Post, which isn't a model: list a zero value of each model type, such as models.Post{}`
	},
	func() laravel.Options {
		options := &laravel.Options{
			Searchable: ([]any{
				models.Post{},
				&models.Ticket{}, // want `laravel.Options.Searchable lists \*models.Ticket, which isn't a model: list a zero value of each model type, such as models.Post{}`
				&models.Ticket{}, // want `laravel.Options.Searchable lists \*models.Ticket, which isn't a model: list a zero value of each model type, such as models.Post{}`
			}),
		}
		return *options
	},
	func() laravel.Options {
		post := models.Post{}
		return laravel.Options{Searchable: []any{post, *new(models.Ticket)}}
	},
}

// Unsure lists values whose type isn't known.
func Unsure[T any](value T, model any) laravel.Options {
	type row struct{ ID int64 }

	return laravel.Options{Searchable: []any{model, value, &value, &row{}}}
}
