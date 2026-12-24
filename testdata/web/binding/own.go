package binding

import (
	"fmt"
	"io"

	"go.laravel.com/web"

	"example.com/app/web/shared"
)

// StoreHook is given by three calls.
type StoreHook struct {
	Name string
	Then func() `json:"then"` // want `field then on binding\.StoreHook has unbindable type func\(\); tag it json:"-", unexport it, or use a supported type`
}

// StoreHooks holds two of a struct of this package, whose field is the mistake.
type StoreHooks struct {
	First  StoreHook
	Second StoreHook
}

// StoreWire holds a struct of another package, which holds the one with the
// mistake.
type StoreWire struct {
	Wire shared.Wired // want `field Then on shared\.Hooked has unbindable type shared\.Hook; tag it json:"-", unexport it, or use a supported type`
}

// UpdateWire does too.
type UpdateWire struct {
	Wire shared.Wired // want `field Then on shared\.Hooked has unbindable type shared\.Hook; tag it json:"-", unexport it, or use a supported type`
}

// Crate holds its type argument.
type Crate[T any] struct {
	Items []T
}

// Pallet embeds one of its own type argument.
type Pallet[T any] struct {
	Crate[T]
}

// StoreCrate gives a type argument that input can't bind to.
type StoreCrate struct {
	Crate Crate[shared.Hook] // want `field Items on binding\.Crate\[example\.com/app/web/shared\.Hook\] has unbindable type shared\.Hook; tag it json:"-", unexport it, or use a supported type`
}

// StorePallet does too.
type StorePallet struct {
	Pallet Pallet[shared.Hook] // want `field Items on binding\.Pallet\[example\.com/app/web/shared\.Hook\] has unbindable type shared\.Hook; tag it json:"-", unexport it, or use a supported type`
}

// StoreMixed embeds a struct with one.
type StoreMixed[T any] struct {
	Crate[shared.Hook] // want `field Items on binding\.StoreMixed\[int\] has unbindable type shared\.Hook; tag it json:"-", unexport it, or use a supported type`
	Value              T
}

// Table has the mistake whatever its type argument is.
type Table[T any] struct {
	Items []T
	Then  []func() // want `field Then on binding\.Table\[int\] has unbindable type func\(\); tag it json:"-", unexport it, or use a supported type`
}

// Keyed has it under keys that are strings.
type Keyed[K ~string] struct {
	Hooks map[K]func() // want `field Hooks on binding\.Keyed\[string\] has unbindable type func\(\); tag it json:"-", unexport it, or use a supported type`
}

// Printed has none, though its type argument has a method.
type Printed[T fmt.Stringer] struct {
	Items []T
}

// StorePrinted gives an interface.
type StorePrinted struct {
	Printed Printed[fmt.Stringer] // want `field Items on binding\.Printed\[fmt\.Stringer\] has unbindable non-empty interface type fmt\.Stringer; tag it json:"-", unexport it, or use a concrete type`
}

// Lowered has a tag that is right for text.
type Lowered[T any] struct {
	Value T `transform:"lowercase"`
}

// StoreAge gives a number.
type StoreAge struct {
	Age Lowered[int] // want `field Value on binding\.Lowered\[int\] has transform "lowercase", which only supports string fields \(or pointers, Sometimes, slices, arrays, or maps of strings\), not int`
}

// Trimmed has a tag that is wrong for any type.
type Trimmed[T any] struct {
	Value T `transform:"trim"` // want `field Value on binding\.Trimmed\[int\] has unknown transform "trim"; use "lowercase" or "uppercase"`
}

// Counted has one that is.
type Counted[T any] struct {
	Values map[string]T
	Counts [][2]int `transform:"uppercase"` // want `field Counts on binding\.Counted\[int\] has transform "uppercase", which only supports string fields \(or pointers, Sometimes, slices, arrays, or maps of strings\), not \[\]\[2\]int`
}

// Rack has it in a struct of another package, whatever its type argument is.
type Rack[T any] struct {
	Row shared.Mixed[T] // want `field Then on shared\.Mixed\[int\] has unbindable type shared\.Hook; tag it json:"-", unexport it, or use a supported type`
}

// Case has a mistake of its own after its type argument.
type Case[T any] struct {
	Items []T
	Then  func()
}

// Stack embeds one, and Shelf holds one.
type Stack[T any] struct {
	Case[T]
}

// Shelf does.
type Shelf[T any] struct {
	Cases []Case[T]
}

// StoreStack gives a type argument that is a mistake too, and comes first.
type StoreStack struct {
	Stack Stack[io.Reader] // want `field Items on binding\.Stack\[io\.Reader\] has unbindable non-empty interface type io\.Reader; tag it json:"-", unexport it, or use a concrete type`
}

// StoreShelf does too.
type StoreShelf struct {
	Shelf Shelf[io.Reader] // want `field Items on binding\.Case\[io\.Reader\] has unbindable non-empty interface type io\.Reader; tag it json:"-", unexport it, or use a concrete type`
}

// Report isn't a form. No call gives it to the framework.
type Report struct {
	Then func()
	Name string `transform:"trim"`
}

// Once are calls that panic, some on a mistake that another call meets too. The
// oracle doesn't run them: it finds a case's want inside the case.
var Once = []func(r *web.Request){
	func(r *web.Request) { _, _ = r.Bind[StoreHook]() },
	func(r *web.Request) { _, _ = r.Validate[StoreHook]() },
	func(r *web.Request) { _, _ = r.Query[StoreHook]() },
	func(r *web.Request) { _, _ = r.Bind[StoreHooks]() },
	func(r *web.Request) { _, _ = r.Bind[StoreWire]() },
	func(r *web.Request) { _, _ = r.Bind[UpdateWire]() },
	func(r *web.Request) { _, _ = r.Bind[StoreCrate]() },
	func(r *web.Request) { _, _ = r.Bind[StorePallet]() },
	func(r *web.Request) { _, _ = r.Bind[StoreMixed[int]]() },
	func(r *web.Request) { _, _ = r.Bind[Table[int]]() },
	func(r *web.Request) { _, _ = r.Bind[Table[string]]() },
	func(r *web.Request) { _, _ = r.Bind[Keyed[string]]() },
	func(r *web.Request) { _, _ = r.Bind[StorePrinted]() },
	func(r *web.Request) { _, _ = r.Bind[StoreAge]() },
	func(r *web.Request) { _, _ = r.Bind[Trimmed[int]]() },
	func(r *web.Request) { _, _ = r.Bind[Trimmed[string]]() },
	func(r *web.Request) { _, _ = r.Bind[Counted[int]]() },
	func(r *web.Request) { _, _ = r.Bind[Rack[int]]() },
	func(r *web.Request) { _, _ = r.Bind[StoreStack]() },
	func(r *web.Request) { _, _ = r.Bind[StoreShelf]() },
	// No field gives the type argument, so the form's type itself has the mistake.
	func(r *web.Request) {
		_, _ = r.Bind[Crate[shared.Hook]]() // want `field Items on binding\.Crate\[example\.com/app/web/shared\.Hook\] has unbindable type shared\.Hook; tag it json:"-", unexport it, or use a supported type`
	},
	func(r *web.Request) { _, _ = r.Validate[Crate[shared.Hook]]() },
}
