// Package pages writes texts with placeholders.
package pages

import (
	"context"

	"go.laravel.com/lang"
)

const (
	user     = "user"
	greeting = "Welcome back, :name!"
)

// Name is a type of name that lang refuses.
type Name string

// Unfilled are texts that show a placeholder.
var Unfilled = []func(context.Context) string{
	func(ctx context.Context) string {
		return lang.Get(ctx, "Welcome, :name!", user, "Ann") // want `lang\.Get shows ":name" as it is, since nothing fills it: rename "user" to "name"`
	},
	func(ctx context.Context) string {
		return lang.Get(ctx, greeting, ":name", "Ann") // want `lang\.Get shows ":name" as it is, since nothing fills it: rename ":name" to "name"`
	},
	func(ctx context.Context) string {
		return lang.Get(ctx, "Welcome, :Name!", "nme", "Ann") // want `lang\.Get shows ":Name" as it is, since nothing fills it: rename "nme" to "name"`
	},
	func(ctx context.Context) string {
		return lang.Get(ctx, "Welcome, :NAME!", "nme", "Ann") // want `lang\.Get shows ":NAME" as it is, since nothing fills it: rename "nme" to "name"`
	},
	func(ctx context.Context) string {
		return lang.Get(ctx, "Hello :first_name and :last_name", "first", "Ann", "last", "Lee") // want `lang\.Get shows ":first_name" and ":last_name" as they are, since "first" and "last" fill nothing`
	},
	func(ctx context.Context) string {
		return lang.Get(ctx, "Hello :a, :b, and :c", "x", 1, "y", 2, "z", 3) // want `lang\.Get shows ":a", ":b", and ":c" as they are, since "x", "y", and "z" fill nothing`
	},
	func(ctx context.Context) string {
		return lang.Get(ctx, "Hi :name, :name", "name", "Ann", "when", "now") + lang.Get(ctx, "Hi :name at :time", "name", "Ann", "tim", "now") // want `lang\.Get shows ":time" as it is, since nothing fills it: rename "tim" to "time"`
	},
	func(ctx context.Context) string {
		return lang.Choice(ctx, 2, ":count comment by :author", ":count comments by :author", "name", "Ann") // want `lang\.Choice shows ":author" as it is, since nothing fills it: rename "name" to "author"`
	},
	func(ctx context.Context) string {
		return lang.Choice(ctx, 1, "One file of :total", ":count files of :total", "sum", 3) // want `lang\.Choice shows ":total" as it is, since nothing fills it: rename "sum" to "total"`
	},
}

// Filled are texts whose placeholders are filled, or may be.
var Filled = []func(context.Context) string{
	func(ctx context.Context) string { return lang.Get(ctx, "Welcome, :name!", "name", "Ann") },
	func(ctx context.Context) string { return lang.Get(ctx, "Welcome, :Name!", "name", "ann") },
	func(ctx context.Context) string { return lang.Get(ctx, "Welcome, :NAME!", "name", "ann") },
	// Code may fill the text afterwards.
	func(ctx context.Context) string { return lang.Get(ctx, "Welcome, :name!") },
	// Every name is used, and the other may be filled afterwards.
	func(ctx context.Context) string { return lang.Get(ctx, "From :name at :time", "name", "Ann") },
	// A translation reads the name.
	func(ctx context.Context) string { return lang.Get(ctx, "Hi there, :name", user, "Ann") },
	func(ctx context.Context) string {
		return lang.Choice(ctx, 1, "Kept :count of :total files", "Kept :count of :total files", "all", 3)
	},
	func(ctx context.Context) string {
		return lang.Choice(ctx, 2, "Signed :who today", "Signed :who today", "signer", "Ann")
	},
	// A time isn't a placeholder.
	func(ctx context.Context) string { return lang.Get(ctx, "Starts at 10:30", "name", "Ann") },
	// A name is used, and nothing is left.
	func(ctx context.Context) string { return lang.Get(ctx, "Hello there", "name", "Ann") },
	func(ctx context.Context) string { return lang.Get(ctx, "Ends: :", "name", "Ann") },
	// A key without a space may be a line of a file.
	func(ctx context.Context) string { return lang.Get(ctx, "quotes:greeting", "name", "Ann") },
	func(ctx context.Context) string {
		return lang.Choice(ctx, 2, ":count file", ":count files", "name", "Ann")
	},
}

// Unknown are calls whose texts or names aren't written out.
func Unknown(ctx context.Context, text, name string, pairs []any) {
	_ = lang.Get(ctx, text, user, "Ann")
	_ = lang.Get(ctx, "Welcome, :name!", name, "Ann")
	_ = lang.Get(ctx, "Welcome, :name!", pairs...)
	// These panic.
	_ = lang.Get(ctx, "Welcome, :name!", user)
	_ = lang.Get(ctx, "Welcome, :name!", Name("user"), "Ann")
	_ = lang.Get(ctx, "Welcome, :name!", 1, "Ann")
	_ = lang.Choice(ctx, 2, text, ":count comments by :author", "name", "Ann")
	_ = lang.Choice(ctx, 2, ":count comment by :author", text, "name", "Ann")
	get := lang.Get
	_ = get(ctx, "Welcome, :name!", user, "Ann")
}
