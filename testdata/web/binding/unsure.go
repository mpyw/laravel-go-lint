package binding

import (
	"go.laravel.com/web"

	"example.com/app/web/shared"
)

func bindOf[T any](r *web.Request) {
	_, _ = r.Bind[T]()
	_, _ = r.Bind[[]T]()
	_, _ = r.Bind[shared.Page[T]]()
	_, _ = r.Bind[shared.Shouted[T]]()
}

func bindKeyed[K ~string](r *web.Request) {
	_, _ = r.Bind[map[K]shared.Hook]()
}

// Loose holds what may come before the mistake that is known.
type Loose[T any] struct {
	Value T
	Wired shared.Wired
}

// LooseText does too.
type LooseText[T any] struct {
	Value T `transform:"lowercase"`
	Wired shared.Wired
}

func bindLoose[T any](r *web.Request) {
	_, _ = r.Bind[Loose[T]]()
	_, _ = r.Bind[LooseText[T]]()
}

func bindLocal[T any](r *web.Request) {
	type form struct {
		Then func()
	}
	_, _ = r.Bind[form]()
}

// Bound holds a pointer to itself before a field that input can't bind to.
type Bound struct {
	Knot shared.Knot
	Then func()
}

// Unsure are calls that the analyzer leaves alone. The framework panics on most
// of them. The oracle doesn't run them, and must not: it never gets out of the
// type that points to itself.
var Unsure = []func(r *web.Request){
	// The form is a type parameter, or holds one, which may be any type.
	func(r *web.Request) { bindOf[shared.Hook](r) },
	func(r *web.Request) { bindKeyed[string](r) },
	func(r *web.Request) { bindLoose[chan int](r) },
	// The words would name a type whose text isn't known.
	func(r *web.Request) { bindLocal[int](r) },
	func(r *web.Request) {
		type hook func()
		_, _ = r.Bind[shared.Page[hook]]()
	},
	// The call doesn't show the form's type.
	func(r *web.Request) {
		var form any = &StoreHook{}
		_ = r.BindInto(form)
	},
	func(r *web.Request) {
		bind := r.Bind[shared.Hooked]
		_, _ = bind()
	},
	// The framework never comes to the field.
	func(r *web.Request) { _, _ = r.Bind[Bound]() },
}
