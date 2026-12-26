package database

import (
	"context"

	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"

	own "example.com/app/validation/own/rule"
	"example.com/app/validation/shared"
)

// looped points to itself, so the framework never gets out of it.
type looped *looped

var (
	exists = rule.Exists("tags", "id")
	find   = rule.Exists
)

// crate has a field whose type reflection prints in a way of its own.
type crate struct {
	Box shared.Page[struct{ ID int }]
}

// typed has a field whose type isn't known.
func typed[T ~[]int64](ctx context.Context) (validation.Errors, error) {
	var f struct{ IDs T }

	return validation.Validate(ctx, &f, rule.Field(&f.IDs, rule.Exists("tags", "id")))
}

// Unsure are calls that the analyzer leaves alone. In most of them the rule
// fails for every value. The oracle doesn't run them, and must not: one never
// returns.
var Unsure = []Case{
	// A method called Value may make the type a driver.Valuer.
	func(ctx context.Context) (validation.Errors, error) {
		var f struct{ IDs pointed }
		return validation.Validate(ctx, &f, rule.Field(&f.IDs, rule.Exists("tags", "id")))
	},
	func(ctx context.Context) (validation.Errors, error) {
		var f struct{ IDs strange }
		return validation.Validate(ctx, &f, rule.Field(&f.IDs, rule.Exists("tags", "id")))
	},
	// The type isn't known.
	func(ctx context.Context) (validation.Errors, error) {
		f := post{Extra: []int64{1}}
		return validation.Validate(ctx, &f, rule.Field(&f.Extra, rule.Exists("tags", "id")))
	},
	func(ctx context.Context) (validation.Errors, error) {
		f := post{Extra: []any{[]any{1}}}
		return validation.Validate(ctx, &f, rule.Field(&f.Extra, rule.Each(rule.Exists("tags", "id"))))
	},
	func(ctx context.Context) (validation.Errors, error) { return typed[[]int64](ctx) },
	func(ctx context.Context) (validation.Errors, error) {
		var f struct{ IDs looped }
		return validation.Validate(ctx, &f, rule.Field(&f.IDs, rule.Exists("tags", "id")))
	},
	// Its text isn't.
	func(ctx context.Context) (validation.Errors, error) {
		var f crate
		return validation.Validate(ctx, &f, rule.Field(&f.Box, rule.Exists("tags", "id")))
	},
	// The field isn't.
	func(ctx context.Context) (validation.Errors, error) {
		f := post{TagIDs: []int64{1}}
		p := &f.TagIDs
		return validation.Validate(ctx, &f, rule.Field(p, rule.Exists("tags", "id")))
	},
	// The rule isn't written in the call.
	func(ctx context.Context) (validation.Errors, error) {
		f := post{TagIDs: []int64{1}}
		return validation.Validate(ctx, &f, rule.Field(&f.TagIDs, exists))
	},
	func(ctx context.Context) (validation.Errors, error) {
		f := post{TagIDs: []int64{1}}
		return validation.Validate(ctx, &f, rule.Field(&f.TagIDs, exists.Where("team_id", 1)))
	},
	func(ctx context.Context) (validation.Errors, error) {
		f := post{TagIDs: []int64{1}}
		return validation.Validate(ctx, &f, rule.Field(&f.TagIDs, find("tags", "id")))
	},
	func(ctx context.Context) (validation.Errors, error) {
		f := post{TagIDs: []int64{1}}
		return validation.Validate(ctx, &f, rule.Field(&f.TagIDs, rule.ExistsRule.Where(rule.Exists("tags", "id"), "team_id", 1)))
	},
	func(ctx context.Context) (validation.Errors, error) {
		f := post{TagIDs: []int64{1}}
		return validation.Validate(ctx, &f, rule.Field(&f.TagIDs, model.ExistsRule[Tag]{}))
	},
	// It isn't the framework's.
	func(ctx context.Context) (validation.Errors, error) {
		f := post{TagIDs: []int64{1}}
		return validation.Validate(ctx, &f, rule.Field(&f.TagIDs, own.Exists("tags", "id")))
	},
	// The framework never gets it.
	func(ctx context.Context) (validation.Errors, error) {
		f := post{TagIDs: []int64{1}}
		return validation.Validate(ctx, &f, rule.Field(&f.TagIDs, rule.When(false, rule.Exists("tags", "id"))))
	},
}
