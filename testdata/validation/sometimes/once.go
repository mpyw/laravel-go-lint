package sometimes

import (
	"go.laravel.com/validation"
	"go.laravel.com/web"

	"example.com/app/validation/shared"
)

// Signup and Login embed one struct with a mistake.
type Signup struct {
	Contact
	Name string `json:"name"`
}

// Login embeds it too.
type Login struct {
	Contact *Contact
}

// Contact has the mistake.
type Contact struct {
	Phones []validation.Sometimes[string] `json:"phones"` // want `validation\.Sometimes\[string\] can only be used as a direct struct field(?<hint> \(declare Phones as validation\.Sometimes\[\[\]string\]\))$`
}

// List has the mistake for each of its instances.
type List[T any] struct {
	Items []validation.Sometimes[T] `json:"items"` // want `validation\.Sometimes\[int\] can only be used as a direct struct field(?<hint> \(declare Items as validation\.Sometimes\[\[\]T\]\))$`
}

// Nested has it too, inside a Sometimes that is well placed.
type Nested[T any] struct {
	Items validation.Sometimes[validation.Sometimes[T]] `json:"items"` // want `validation\.Sometimes\[int\] can only be used as a direct struct field(?<hint> \(declare Items as validation\.Sometimes\[T\]\))$`
}

// Wrapper gives the mistake to another type.
type Wrapper[T any] struct {
	Inner shared.Page[validation.Sometimes[T]] // want `validation\.Sometimes\[string\] can only be used as a direct struct field$`
}

// Paired does so past a type parameter.
type Paired[T any] struct {
	Inner shared.Pair[T, validation.Sometimes[T]] // want `validation\.Sometimes\[string\] can only be used as a direct struct field$`
}

// A Sack's Items have a mistake that Pouch declares.
type Sack[T any] struct {
	Items Pouch[T] // want `validation\.Sometimes\[int\] can only be used as a direct struct field$`
}

// Pouch is a mistake outside any field.
type Pouch[T any] []validation.Sometimes[T]

// Table has the mistake in a map whose key is any string.
type Table[K ~string] struct {
	Items map[K]validation.Sometimes[int] // want `validation\.Sometimes\[int\] can only be used as a direct struct field(?<hint> \(declare Items as validation\.Sometimes\[map\[K\]int\]\))$`
}

// Unbound has a mistake. The calls that give it are in Unsure.
type Unbound struct {
	Tags []validation.Sometimes[string] `json:"tags"`
}

// Once are calls that panic, most on a mistake that another call meets too.
// The report is at the field, or, when another package declares the field,
// at the first call. The oracle doesn't run them: it finds a case's want
// inside the case.
var Once = []func(r *web.Request){
	func(r *web.Request) { _, _ = r.Validate[Signup]() },
	func(r *web.Request) { _, _ = r.ValidateIn[Signup]("signup") },
	func(r *web.Request) { _, _ = r.Validate[Login]() },
	func(r *web.Request) { _, _ = validation.Validate(ctx, &Contact{}) },
	func(r *web.Request) { _, _ = r.Bind[List[int]]() },
	func(r *web.Request) { _, _ = r.Bind[List[string]]() },
	func(r *web.Request) { _, _ = r.Bind[Nested[int]]() },
	func(r *web.Request) { _, _ = r.Bind[Wrapper[string]]() },
	func(r *web.Request) {
		var form struct{ Wrapped Wrapper[int] }
		_ = r.BindInto(&form)
	},
	func(r *web.Request) { _, _ = r.Bind[Paired[string]]() },
	func(r *web.Request) { _, _ = r.Bind[Sack[int]]() },
	func(r *web.Request) { _, _ = r.Bind[Table[string]]() },
	func(r *web.Request) { _, _ = r.Bind[shared.Codes]() }, // want `validation\.Sometimes\[int\] can only be used as a direct struct field$`
	func(r *web.Request) { _, _ = r.Bind[shared.Codes]() },
	func(r *web.Request) { _, _ = r.Bind[shared.Settings]() }, // want `validation\.Sometimes\[bool\] can only be used as a direct struct field(?<hint> \(declare Flags as validation\.Sometimes\[map\[string\]bool\]\))$`
	func(r *web.Request) { _, _ = r.Query[shared.Settings]() },
}
