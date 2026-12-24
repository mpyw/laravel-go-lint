package naming

import (
	"go.laravel.com/validation"
	"go.laravel.com/web"

	"example.com/app/validation/shared"
)

func validateOf[T any]() {
	type form struct {
		Name  string
		Title string `json:"Name"`
		Value T
	}
	_, _ = validation.Validate(ctx, &form{})
}

func validateHidden[T any](r *web.Request) {
	type form struct {
		shared.Page[T] `json:"-"`
		Line           shared.Clashing
	}
	_, _ = r.Validate[form]()
}

// Unsure are calls that the analyzer leaves alone. The framework panics on each.
// The oracle doesn't run them.
var Unsure = []func(r *web.Request){
	// The words would name a type declared in a generic function.
	func(*web.Request) { validateOf[int]() },
	// What takes the place of the type parameter may have a mistake too, which
	// comes first.
	func(r *web.Request) { validateHidden[shared.Paged[int]](r) },
	// The analyzer doesn't follow an Authorize method that the form gets from
	// another type. The two names come first here.
	func(r *web.Request) {
		type form struct {
			shared.Gate
			Name  string
			Title string `json:"Name"`
		}
		_, _ = r.Validate[form]()
	},
	// The form isn't read.
	func(*web.Request) {
		_, _ = validation.Validator{}.Validate(ctx, validation.Input{Target: &shared.Clashing{}})
	},
}
