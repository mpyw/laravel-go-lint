package distinct

import (
	"context"

	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"

	own "example.com/app/validation/own/rule"
)

var distinct = rule.Distinct

// page is a form whose type isn't known.
type page[T any] struct {
	Items []T
}

func (p *page[T]) Rules() validation.Rules {
	return validation.For(p, rule.Field(&p.Items, rule.Distinct))
}

// draft has a form whose name the framework writes with the function's type
// arguments, which aren't known.
func draft[T any](ctx context.Context) (validation.Errors, error) {
	type form struct{ Tags []string }
	f := form{Tags: []string{"a", "a"}}

	return validation.Validate(ctx, &f, rule.Field(&f.Tags, rule.Distinct))
}

// Unsure are calls that the analyzer leaves alone. The rule fails for no value
// in any of them, and the oracle doesn't run them.
var Unsure = []Case{
	// The rule isn't written in the call.
	func(ctx context.Context) (validation.Errors, error) {
		f := post{Tags: []string{"a", "a"}}
		return validation.Validate(ctx, &f, rule.Field(&f.Tags, distinct))
	},
	func(ctx context.Context) (validation.Errors, error) {
		f := post{Tags: []string{"a", "a"}}
		rules := []validation.Rule{rule.Distinct}
		return validation.Validate(ctx, &f, rule.Field(&f.Tags, rules[0], nil))
	},
	// It isn't the framework's.
	func(ctx context.Context) (validation.Errors, error) {
		f := post{Tags: []string{"a", "a"}}
		return validation.Validate(ctx, &f, rule.Field(&f.Tags, own.Distinct))
	},
	// The field isn't known.
	func(ctx context.Context) (validation.Errors, error) {
		f := post{Tags: []string{"a", "a"}}
		p := &f.Tags
		return validation.Validate(ctx, &f, rule.Field(p, rule.Distinct))
	},
	// The form isn't.
	func(ctx context.Context) (validation.Errors, error) {
		return validation.Validate(ctx, &page[string]{Items: []string{"a", "a"}})
	},
	draft[int],
	// The framework never gets it.
	func(ctx context.Context) (validation.Errors, error) {
		f := post{Tags: []string{"a", "a"}}
		return validation.Validate(ctx, &f, rule.Field(&f.Tags, rule.When(false, rule.Distinct)))
	},
}
