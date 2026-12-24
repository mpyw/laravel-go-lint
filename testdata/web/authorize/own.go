package authorize

import (
	"go.laravel.com/web"

	"example.com/app/web/shared"
)

// StorePost is given by two calls.
type StorePost struct {
	Title string
}

// Authorize gives no error.
func (f *StorePost) Authorize(r *web.Request) bool { return true } // want `the Authorize method of authorize\.StorePost has signature func\(\*authorize\.StorePost, \*web\.Request\) bool, so Laravel would ignore it: declare it as func \(\*authorize\.StorePost\) Authorize\(\*web\.Request\) error`

// Address is right as a form of its own.
type Address struct {
	City string
}

// Authorize lets everyone in.
func (Address) Authorize(*web.Request) error { return nil }

// StoreOrder holds two of them. The framework panics on the first.
type StoreOrder struct {
	Billing  Address // want `nested struct authorize\.Address defines Authorize, which only runs on the top-level form; call it from the root form's Authorize method or extract a struct without Authorize(?<hint> \(calling it isn't enough: this panics as long as authorize\.Address has an Authorize method\))$`
	Shipping Address
}

// StoreCart holds one too.
type StoreCart struct {
	Shipping *Address // want `nested struct authorize\.Address defines Authorize, which only runs on the top-level form; call it from the root form's Authorize method or extract a struct without Authorize(?<hint> \(calling it isn't enough: this panics as long as authorize\.Address has an Authorize method\))$`
}

type policyMixin struct {
	Reason string
}

func (policyMixin) Authorize(*web.Request) error { return nil }

// StoreNote embeds a struct that isn't exported.
type StoreNote struct {
	policyMixin // want `unexported embedded struct authorize\.policyMixin on authorize\.StoreNote defines Authorize, which Laravel cannot invoke; export authorize\.policyMixin or call it from authorize\.StoreNote's own Authorize method(?<hint> \(to call it, don't embed it: write the field as policyMixin policyMixin\))$`
}

// Scopes isn't a struct, and two forms embed it.
type Scopes []string

// Authorize takes nothing.
func (Scopes) Authorize() error { return nil } // want `the Authorize method of authorize\.StoreToken has signature func\(\*authorize\.StoreToken\) error, so Laravel would ignore it: declare it as func \(\*authorize\.StoreToken\) Authorize\(\*web\.Request\) error`

// StoreToken embeds it.
type StoreToken struct {
	Scopes
}

// StoreKey does too.
type StoreKey struct {
	Scopes
}

// Batch has the mistake for each of its instances.
type Batch[T any] struct {
	Items []T
}

// Authorize takes nothing.
func (Batch[T]) Authorize() error { return nil } // want `the Authorize method of authorize\.Batch\[int\] has signature func\(\*authorize\.Batch\[int\]\) error, so Laravel would ignore it: declare it as func \(\*authorize\.Batch\[int\]\) Authorize\(\*web\.Request\) error`

// Table has it in a field, whatever its type argument is.
type Table[T any] struct {
	Items []T
	Owner Address // want `nested struct authorize\.Address defines Authorize, which only runs on the top-level form; call it from the root form's Authorize method or extract a struct without Authorize(?<hint> \(calling it isn't enough: this panics as long as authorize\.Address has an Authorize method\))$`
}

// Pair embeds a struct that may hold its type argument, before one with the
// method.
type Pair[T any] struct {
	shared.Page[T]
	shared.Guard
}

// Crate has it in a field too.
type Crate[T any] struct {
	Pair Pair[T] // want `nested struct shared\.Guard defines Authorize, which only runs on the top-level form; call it from the root form's Authorize method or extract a struct without Authorize(?<hint> \(calling it isn't enough: this panics as long as shared\.Guard has an Authorize method\))$`
}

// Voter has a method that the framework ignores.
type Voter interface {
	Authorize(*web.Request) bool // want `the Authorize method of authorize\.Voter has signature func\(\*web\.Request\) bool, so Laravel would ignore it: declare it as Authorize\(\*web\.Request\) error`
}

// StoreVote embeds it.
type StoreVote struct {
	Voter
}

// StoreTeam holds a struct of another package, which embeds the one with the
// method.
type StoreTeam struct {
	Office shared.Address // want `nested struct shared\.Guard defines Authorize, which only runs on the top-level form; call it from the root form's Authorize method or extract a struct without Authorize(?<hint> \(calling it isn't enough: this panics as long as shared\.Guard has an Authorize method\))$`
}

// Author has a method that the framework calls.
type Author struct {
	ID int64
}

// Authorize lets everyone in.
func (*Author) Authorize(*web.Request) error { return nil }

// Draft embeds a pointer to one, and two forms embed it.
type Draft struct {
	*Author // want `embedded pointer struct \*authorize\.Author on authorize\.Draft defines Authorize, which cannot run on a nil pointer; embed authorize\.Author by value or initialize it before ValidateInto`
	Body    string
}

// StoreDraft embeds it.
type StoreDraft struct {
	Draft
}

// UpdateDraft does too.
type UpdateDraft struct {
	Draft
}

// Basket has the mistake for each of its instances.
type Basket[T any] struct {
	Items              []T
	*shared.Keyring[T] // want `embedded pointer struct \*shared\.Keyring\[int\] on authorize\.Basket\[int\] defines Authorize, which cannot run on a nil pointer; embed shared\.Keyring\[int\] by value or initialize it before ValidateInto`
}

// Report isn't a form. No call gives it to the framework.
type Report struct {
	Owner Address
}

// Authorize takes nothing.
func (Report) Authorize() error { return nil }

// Once are calls that panic, some on a mistake that another call meets too. The
// oracle doesn't run them: it finds a case's want inside the case.
var Once = []func(r *web.Request){
	func(r *web.Request) { _, _ = r.Validate[StorePost]() },
	func(r *web.Request) { _, _ = r.Query[StorePost]() },
	func(r *web.Request) { _, _ = r.Validate[Address]() },
	func(r *web.Request) { _, _ = r.Validate[StoreOrder]() },
	func(r *web.Request) { _, _ = r.Validate[StoreCart]() },
	func(r *web.Request) { _, _ = r.Validate[StoreNote]() },
	func(r *web.Request) { _, _ = r.Validate[StoreToken]() },
	func(r *web.Request) { _, _ = r.Validate[StoreKey]() },
	func(r *web.Request) { _, _ = r.Validate[Batch[int]]() },
	func(r *web.Request) { _, _ = r.Validate[Batch[string]]() },
	func(r *web.Request) { _, _ = r.Validate[Table[int]]() },
	func(r *web.Request) { _, _ = r.Validate[Table[string]]() },
	func(r *web.Request) { _, _ = r.Validate[Crate[int]]() },
	func(r *web.Request) { _ = r.ValidateInto(&StoreVote{}) },
	func(r *web.Request) { _, _ = r.Validate[StoreTeam]() },
	func(r *web.Request) { _, _ = r.Validate[StoreDraft]() },
	func(r *web.Request) { _, _ = r.Query[UpdateDraft]() },
	func(r *web.Request) { _, _ = r.Validate[Basket[int]]() },
	func(r *web.Request) { _, _ = r.Validate[Basket[string]]() },
	func(r *web.Request) { _, _ = r.Bind[Report]() },
}
