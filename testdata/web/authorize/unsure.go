package authorize

import (
	"go.laravel.com/web"

	"example.com/app/web/shared"
)

func validateOf[T any](r *web.Request) {
	_, _ = r.Validate[T]()
	_, _ = r.Validate[shared.List[T]]()
	_, _ = r.Validate[shared.Page[T]]()
}

func validateLater[T any](r *web.Request) {
	type form struct {
		Value T
		Guard shared.Guard
	}
	_, _ = r.Validate[form]()
}

func validateHidden[T any](r *web.Request) {
	type form struct {
		shared.Page[T] `json:"-"`
		Guard          shared.Guard
	}
	_, _ = r.Validate[form]()
}

func newOffice() *shared.Office { return &shared.Office{} }

// Unsure are calls that the analyzer leaves alone. The framework panics on most
// of them. The oracle doesn't run them, and must not: it never gets out of the
// types that hold themselves.
var Unsure = []func(r *web.Request){
	// The form is a type parameter, or holds one, which may have a method too.
	func(r *web.Request) { validateOf[shared.Open](r) },
	func(r *web.Request) { validateLater[shared.Desk](r) },
	func(r *web.Request) { validateHidden[shared.Desk](r) },
	// The words would name a type whose text isn't known.
	func(r *web.Request) {
		type row struct{ ID int }
		_, _ = r.Validate[shared.List[row]]()
	},
	// The call doesn't show the form's type.
	func(r *web.Request) {
		var form any = &shared.Open{}
		_ = r.ValidateInto(form)
	},
	func(r *web.Request) {
		validate := r.Validate[shared.Open]
		_, _ = validate()
	},
	// An embedded pointer is nil in each of these. The form's own method runs first,
	// and could set it.
	func(r *web.Request) { _, _ = r.Validate[shared.Idle]() },
	// The call doesn't show that the pointer is nil.
	func(r *web.Request) {
		var form struct{ *shared.Desk }
		_ = r.ValidateInto(&form)
	},
	func(r *web.Request) {
		_ = r.ValidateInto(&shared.Cart[int]{Items: []int{1}})
	},
	func(r *web.Request) {
		_ = r.ValidateInto(newOffice())
	},
	// The framework never comes to the method.
	func(r *web.Request) { _, _ = r.Validate[shared.Tied]() },
	func(r *web.Request) { _, _ = r.Validate[shared.Planted]() },
}
