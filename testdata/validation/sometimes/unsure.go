package sometimes

import (
	"context"

	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"
)

// Request isn't the framework's.
type Request struct{}

// Bind isn't the framework's.
func (Request) Bind[T any]() (T, error) { return *new(T), nil }

// A binder is any type with a BindInto.
type binder interface {
	BindInto(dst any) error
}

func bindAny[T any](r *web.Request) (T, error) { return r.Bind[T]() }

func bindList[T any](r *web.Request) {
	type form struct {
		Items []T
		Tags  []validation.Sometimes[string]
	}
	_, _ = r.Bind[form]()
}

func bindMap[K ~string](r *web.Request) {
	type form struct {
		Items map[K]validation.Sometimes[int]
		Tags  []validation.Sometimes[string]
	}
	_, _ = r.Bind[form]()
}

func bindOf[T any](r *web.Request) {
	var form struct {
		Items []validation.Sometimes[T]
	}
	_ = r.BindInto(&form)
}

func target() (context.Context, *Unbound) { return ctx, &Unbound{} }

func bag() (string, *Unbound) { return "", &Unbound{} }

// Ruled is an interface that a form may embed.
type Ruled interface{ Rules() validation.Rules }

// Rules builds the rules of a form, which walks no type.
func (f *Unbound) Rules() validation.Rules {
	return validation.For(f, rule.Field(&f.Tags, rule.Required))
}

// Unsure are calls that the analyzer leaves alone. The framework panics on
// most of them. The oracle doesn't run them, and must not: the walk of a
// tree in validation.Validate ends the process.
var Unsure = []func(r *web.Request){
	// The type isn't known at the call.
	func(r *web.Request) { _, _ = bindAny[Unbound](r) },
	func(r *web.Request) { bindList[validation.Sometimes[int]](r) },
	func(r *web.Request) { bindMap[string](r) },
	func(r *web.Request) { bindOf[int](r) },
	func(r *web.Request) {
		var form any = &Unbound{}
		_ = r.BindInto(form)
	},
	func(r *web.Request) { _ = r.ValidateIntoBag(bag()) },
	func(r *web.Request) { _, _ = validation.Validate(target()) },
	func(*web.Request) { _, _ = validation.Validator{}.Validate(ctx, validation.Input{Target: &Unbound{}}) },

	// The function isn't known at the call, or isn't the framework's.
	func(r *web.Request) {
		bind := r.Bind[Unbound]
		_, _ = bind()
	},
	func(r *web.Request) { _ = binder(r).BindInto(&Unbound{}) },
	func(*web.Request) { _, _ = Request{}.Bind[Unbound]() },
	func(*web.Request) { _ = (&Unbound{}).Rules() },

	// The framework refuses nil first, in other words.
	func(r *web.Request) { _ = r.BindInto(nil) },
	func(*web.Request) { _, _ = validation.Validate[Unbound](ctx, nil) },

	// The words would hold a number that the compiler gives the type, also in
	// a function that isn't generic.
	func(r *web.Request) {
		type row struct{ ID int }
		var form struct {
			Rows []validation.Sometimes[row]
		}
		_ = r.BindInto(&form)
	},

	// Validate walks the tree until the stack overflows.
	func(*web.Request) {
		type tree []tree
		var form struct {
			Tree tree
			Tags []validation.Sometimes[string]
		}
		_, _ = validation.Validate(ctx, &form)
	},
	// The embedded interface has a Rules method that Validate can call.
	func(*web.Request) {
		var form struct {
			Ruled
			Tags []validation.Sometimes[string]
		}
		_, _ = validation.Validate(ctx, &form)
	},
}
