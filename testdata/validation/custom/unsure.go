package custom

import (
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"
)

func worded() (validation.Rule, string) { return agree{}, "No." }

type mistyped[T any] struct{ failing }

func (mistyped[T]) Implicit() error { return nil }

// generics are rules of a type whose text isn't known.
func generics[T any](r *web.Request) {
	var f post
	r.ValidateInto(&f, rule.Field(&f.Terms, generic[T]{}, mistyped[T]{}))
}

// strange has a method that no rule of the framework has. The value in it may have
// another method set than the interface.
type strange interface {
	validation.Rule
	Implicit() error
}

func interfaces[T strange](r *web.Request, o strange, t T) {
	var f post
	r.ValidateInto(&f, rule.Field(&f.Terms, o, t))
}

// Unsure are the rules whose value the analyzer doesn't know, and those whose
// methods are the application's own.
func Unsure[T validation.Rule](r *web.Request, t T, list []validation.Rule) {
	var f post
	var held validation.Rule = agree{}
	r.ValidateInto(&f,
		rule.Field(&f.Terms, held, t, nil, builder{}, configured{}, pair{}, checked{}.Check),
		rule.Field(&f.Terms, list...),
		rule.Field(&f.Terms, rule.When(true)),
		rule.Field(&f.Terms, rule.Message(worded())))
	rule.Field(&f.Terms)
}
