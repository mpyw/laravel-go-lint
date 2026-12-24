package naming

import (
	"go.laravel.com/validation"
	"go.laravel.com/web"

	"example.com/app/validation/shared"
)

// Signup and Login embed one struct with two fields of one name.
type Signup struct {
	Contact
	Name string `json:"name"`
}

// Login embeds it too.
type Login struct {
	Contact
}

// Contact has the mistake. The report names the form of the first call.
type Contact struct {
	Phone  string `json:"phone"`
	Mobile string `json:"phone"` // want `struct naming\.Signup has multiple fields with JSON name "phone"; rename one or tag it json:"-"`
}

// List has the mistake for each of its instances.
type List[T any] struct {
	Items []T `json:"items"`
	Rows  []T `json:"items"` // want `struct naming\.List\[int\] has multiple fields with JSON name "items"; rename one or tag it json:"-"`
}

// Table has a name with a dot for each of its.
type Table[T any] struct {
	Items []T `json:"table.items"` // want `JSON name "table\.items" in naming\.Table\[int\]\.table\.items contains validation path syntax; use a JSON name without dots or a literal \*`
}

// Shipment holds two structs of another package with one mistake.
type Shipment struct {
	From shared.Clashing // want `struct shared\.Clashing has multiple fields with JSON name "Name"; rename one or tag it json:"-"`
	To   shared.Clashing
}

// Return holds one too, which is a mistake of its own here.
type Return struct {
	From shared.Clashing // want `struct shared\.Clashing has multiple fields with JSON name "Name"; rename one or tag it json:"-"`
}

// Export isn't a form. No call gives it to the framework.
type Export struct {
	City string `json:"address.city"`
	Name string `json:"name"`
	Also string `json:"name"`
}

// Once are calls that panic, some on a mistake that another call meets too. The
// oracle doesn't run them: it finds a case's want inside the case.
var Once = []func(r *web.Request){
	func(r *web.Request) { _, _ = r.Validate[Signup]() },
	func(r *web.Request) { _, _ = r.Validate[Login]() },
	func(*web.Request) { _, _ = validation.Validate(ctx, &Contact{}) },
	func(*web.Request) { _, _ = validation.Validate(ctx, &List[int]{}) },
	func(*web.Request) { _, _ = validation.Validate(ctx, &List[string]{}) },
	func(*web.Request) { _, _ = validation.Validate(ctx, &Table[int]{}) },
	func(*web.Request) { _, _ = validation.Validate(ctx, &Table[string]{}) },
	func(r *web.Request) { _, _ = r.Validate[Shipment]() },
	func(r *web.Request) { _, _ = r.Validate[Return]() },
	func(r *web.Request) { _, _ = r.Bind[Export]() },
	func(r *web.Request) {
		_, _ = r.Validate[shared.Doubled]() // want `struct shared\.Doubled has multiple fields with JSON name "Name"; rename one or tag it json:"-"`
	},
	func(r *web.Request) { _, _ = r.Query[shared.Doubled]() },
}
