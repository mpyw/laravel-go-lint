package size

import (
	"go.laravel.com/numeric"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"

	own "example.com/app/validation/own/rule"
	"example.com/app/validation/shared"
)

// looped points to itself, so the framework never gets out of it.
type looped *looped

// amount is a struct of its own, without the methods of a decimal.
type amount numeric.Decimal

type rare struct {
	Active   bool
	Copies   int
	Title    string
	Loop     looped
	Amount   amount
	Shipping parcel
	Done     func()
	Complex  complex128
	Address  uintptr
	Boxes    []shared.Page[struct{ ID int }]
	secret   bool
}

// typed has a field whose type isn't known.
type typed[T any] struct {
	Value  T
	Copies int
}

var (
	most  = rule.Max(1)
	above = rule.Max[int]
)

// Unsure are calls that the analyzer leaves alone. In most of them the rule
// fails for every value. The oracle doesn't run them, and must not: one never
// returns.
func Unsure(f, other *rare) []validation.Rules {
	active, copies := &f.Active, &f.Copies

	return []validation.Rules{
		// The type isn't known.
		validation.For(f, rule.Field(&f.Loop, rule.Max(1))),
		// A request gives the rule the struct as a map, which has items.
		validation.For(f, rule.Field(&f.Amount, rule.Max(1))),
		validation.For(f, rule.Field(&f.Shipping, rule.Max(1))),
		validation.For(f, rule.Field(&f.Shipping, rule.GT(&f.Copies))),
		validation.For(f, rule.Field(&f.Copies, rule.GT(&f.Shipping))),
		// A request can't bind the type.
		validation.For(f, rule.Field(&f.Done, rule.Max(1))),
		validation.For(f, rule.Field(&f.Complex, rule.Max(1))),
		validation.For(f, rule.Field(&f.Address, rule.GT(&f.Title))),
		// Its text isn't known.
		validation.For(f, rule.Field(&f.Boxes, rule.GT(&f.Copies))),
		// The field isn't.
		validation.For(f, rule.Field(active, rule.Max(1))),
		validation.For(f, rule.Field(&f.Title, rule.GT(copies))),
		validation.For(f, rule.Field(&f.Title, rule.GT(&other.Copies))),
		// The rule isn't written in the call.
		validation.For(f, rule.Field(&f.Active, most)),
		validation.For(f, rule.Field(&f.Active, above(1))),
		// It isn't the framework's.
		validation.For(f, rule.Field(&f.Active, own.Max(1))),
		// The framework never gets it.
		validation.For(f, rule.Field(&f.Active, rule.When(false, rule.Max(1)))),
		// It checks no size.
		validation.For(f, rule.Field(&f.Active, rule.Different(&f.Title))),
	}
}

// Generic are the rules of a form with a type parameter.
func (f *typed[T]) Generic() []validation.Rules {
	return []validation.Rules{
		validation.For(f, rule.Field(&f.Value, rule.Max(1))),
		validation.For(f, rule.Field(&f.Value, rule.GT(&f.Copies))),
	}
}

// refused has a pointer that validation.For refuses, and a rule that fails once
// the pointer is right.
func refused() {
	var f, g rare
	_ = validation.For(&f,
		rule.Field(&f.secret, rule.Max(1)),       // want `field pointer of type \*bool on size\.rare refers to an unexported or json:"-" field`
		rule.Field(&f.Title, rule.GT(&g.Active)), // want `field pointer of type \*bool does not point to a field of size\.rare \(pass pointers to fields of the struct given to validation\.For\)`
		rule.Field(&f.Active, rule.GT(&g.Title)), // want `rule\.GT on size\.rare\.Active fails for every value: it needs a size, and bool has none$` `field pointer of type \*string does not point to a field of size\.rare \(pass pointers to fields of the struct given to validation\.For\)`
	)
}
