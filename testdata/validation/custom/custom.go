// Package custom holds the cases of a form's own rules whose Implicit method
// validation never calls, since it has a pointer receiver and the rule is a
// value, or another signature. The framework says nothing, so the wants are in
// our words. The oracle runs each case: a rule whose want names its method
// doesn't run on a blank field.
package custom

import (
	"context"

	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"example.com/app/validation/custom/shared"
)

// A Case validates a form with a form's own rules on one field.
type Case = func(r *web.Request) (validation.Errors, error)

type post struct {
	Terms string `json:"terms"`
}

// failing is a rule that always fails.
type failing struct{}

func (failing) Validate(_ context.Context, f validation.Field) error { return f.Fail("No.") }

// other always fails too, with another message, since validation gives each once.
type other struct{}

func (other) Validate(_ context.Context, f validation.Field) error { return f.Fail("Other.") }

type agree struct{ failing }

func (*agree) Implicit() bool { return true }

type stop struct{ failing }

func (*stop) Bail() bool { return true }

type wrong struct{ failing }

func (wrong) Implicit() error { return nil }

type flag bool

type named struct{ failing }

func (named) Implicit() flag { return true }

type halted struct{ failing }

func (halted) Bail() error { return nil }

// quit would run on a blank field as a pointer, but for its Bail, which turns it off.
type quit struct{ failing }

func (*quit) Implicit() bool { return true }

func (*quit) Bail() bool { return true }

type lax struct{ failing }

func (*lax) Implicit() bool { return false }

type idle struct{ failing }

func (*idle) Implicit() (ok bool) { return }

type unwritten struct{ failing }

func (*unwritten) Implicit() bool { panic("not written yet") }

type refusing struct{ failing }

func (refusing) Implicit() (bool, error) { return false, nil }

// reason is an error that a constant can be.
type reason string

func (r reason) Error() string { return string(r) }

type reasoned struct{ failing }

func (reasoned) Implicit() error { return reason("no") }

type strict struct {
	failing
	on bool
}

func (s *strict) Implicit() bool {
	if !s.on {
		return false
	}

	return true
}

type demand bool

// demanding says to the application itself, through asker, whether it is needed.
type demanding struct{ failing }

func (demanding) Implicit() demand { return true }

type asker interface{ Implicit() demand }

// Needed reports whether a rule asks for a value.
func Needed(a asker) bool { return bool(a.Implicit()) }

type pair struct{ failing }

func (*pair) Implicit() (bool, error) { return true, nil }

// checked shadows the Implicit of the rule that it embeds.
type checked struct{ rule.Check }

func (*checked) Implicit() bool { return true }

type both struct{ failing }

func (both) Implicit() (bool, error) { return true, nil }

type builder struct{ failing }

func (b builder) Implicit() validation.Rule { return b }

func (b builder) Bail(bool) builder { return b }

type configured struct{ failing }

func (configured) Implicit(bool) error { return nil }

type implicit struct{ failing }

func (implicit) Implicit() bool { return true }

type bailing struct{ failing }

func (bailing) Bail() bool { return true }

type wrapper struct{ implicit }

type generic[T any] struct{ failing }

func (*generic[T]) Implicit() bool { return true }

// made returns a form whose field is blank, or holds value.
func made() post { return post{} }

// Unseen are the rules whose method validation never calls.
var Unseen = []Case{
	func(r *web.Request) (validation.Errors, error) {
		f := made()
		return validation.Validate(r.Context(), &f,
			rule.Field(&f.Terms, agree{})) // want `^custom\.agree is skipped on a blank field, since its Implicit method has a pointer receiver and the rule is a value: give a pointer to the rule$`
	},
	func(r *web.Request) (validation.Errors, error) {
		f := made()
		return validation.Validate(r.Context(), &f,
			rule.Field(&f.Terms, wrong{})) // want `^custom\.wrong is skipped on a blank field, since its Implicit method has the wrong signature: declare it as Implicit\(\) bool$`
	},
	func(r *web.Request) (validation.Errors, error) {
		f := made()
		return validation.Validate(r.Context(), &f,
			rule.Field(&f.Terms, named{})) // want `^custom\.named is skipped on a blank field, since its Implicit method has the wrong signature: declare it as Implicit\(\) bool$`
	},
	func(r *web.Request) (validation.Errors, error) {
		f := made()
		return validation.Validate(r.Context(), &f,
			rule.Field(&f.Terms, &both{})) // want `^custom\.both is skipped on a blank field, since its Implicit method has the wrong signature: declare it as Implicit\(\) bool$`
	},
	func(r *web.Request) (validation.Errors, error) {
		f := made()
		return validation.Validate(r.Context(), &f,
			rule.Field(&f.Terms, rule.When(true, rule.Message(agree{}, "Accept.")))) // want `custom\.agree is skipped on a blank field, since its Implicit method has a pointer receiver and the rule is a value: give a pointer to the rule`
	},
	func(r *web.Request) (validation.Errors, error) {
		f := made()
		return validation.Validate(r.Context(), &f,
			rule.Field(&f.Terms, generic[int]{})) // want `custom\.generic\[int\] is skipped on a blank field, since its Implicit method has a pointer receiver and the rule is a value: give a pointer to the rule`
	},
	func(r *web.Request) (validation.Errors, error) {
		f := made()
		return validation.Validate(r.Context(), &f,
			rule.Field(&f.Terms, strict{on: true})) // want `custom\.strict is skipped on a blank field, since its Implicit method has a pointer receiver and the rule is a value: give a pointer to the rule`
	},
	func(r *web.Request) (validation.Errors, error) {
		f := made()
		return validation.Validate(r.Context(), &f,
			rule.Field(&f.Terms, shared.Accepted{})) // want `shared\.Accepted is skipped on a blank field, since its Implicit method has a pointer receiver and the rule is a value: give a pointer to the rule`
	},
	func(r *web.Request) (validation.Errors, error) {
		f := made()
		return validation.Validate(r.Context(), &f,
			rule.Field(&f.Terms, unwritten{})) // want `custom\.unwritten is skipped on a blank field, since its Implicit method has a pointer receiver and the rule is a value: give a pointer to the rule`
	},
	func(r *web.Request) (validation.Errors, error) {
		f := made()
		return validation.Validate(r.Context(), &f,
			rule.Field(&f.Terms, reasoned{})) // want `custom\.reasoned is skipped on a blank field, since its Implicit method has the wrong signature: declare it as Implicit\(\) bool`
	},
	func(r *web.Request) (validation.Errors, error) {
		f := made()
		return validation.Validate(r.Context(), &f,
			rule.Field(&f.Terms, struct{ wrong }{})) // want `struct \{ custom\.wrong \} is skipped on a blank field, since its Implicit method has the wrong signature: declare the Implicit method of custom\.wrong as Implicit\(\) bool$`
	},
}

// Seen are the rules whose methods validation calls.
var Seen = []Case{
	func(r *web.Request) (validation.Errors, error) {
		f := made()
		return validation.Validate(r.Context(), &f, rule.Field(&f.Terms, &agree{}))
	},
	func(r *web.Request) (validation.Errors, error) {
		f := made()
		return validation.Validate(r.Context(), &f, rule.Field(&f.Terms, implicit{}))
	},
	func(r *web.Request) (validation.Errors, error) {
		f := made()
		f.Terms = "x"
		return validation.Validate(r.Context(), &f, rule.Field(&f.Terms, bailing{}, other{}, failing{}))
	},
	func(r *web.Request) (validation.Errors, error) {
		f := made()
		return validation.Validate(r.Context(), &f, rule.Field(&f.Terms, wrapper{}, other{}))
	},
}

// Checked are the rules with a Bail method that validation never calls. It never
// runs the check of a rule whose Bail gives true, so these check the field only
// since it doesn't find the method, and to give it the method would turn them off.
var Checked = []Case{
	func(r *web.Request) (validation.Errors, error) {
		f := made()
		f.Terms = "x"
		return validation.Validate(r.Context(), &f,
			rule.Field(&f.Terms, stop{}))
	},
	func(r *web.Request) (validation.Errors, error) {
		f := made()
		f.Terms = "x"
		return validation.Validate(r.Context(), &f,
			rule.Field(&f.Terms, halted{}))
	},
	func(r *web.Request) (validation.Errors, error) {
		f := made()
		f.Terms = "x"
		return validation.Validate(r.Context(), &f,
			rule.Field(&f.Terms, quit{}))
	},
	func(r *web.Request) (validation.Errors, error) {
		f := made()
		f.Terms = "x"
		return validation.Validate(r.Context(), &f,
			rule.Field(&f.Terms, rule.Message(stop{}, "No.")))
	},
}

// Off are the rules of Checked with a Bail that validation finds, and which is
// the only rule that could fail.
var Off = []Case{
	func(r *web.Request) (validation.Errors, error) {
		f := made()
		f.Terms = "x"
		return validation.Validate(r.Context(), &f,
			rule.Field(&f.Terms, &stop{}))
	},
	func(r *web.Request) (validation.Errors, error) {
		f := made()
		f.Terms = "x"
		return validation.Validate(r.Context(), &f,
			rule.Field(&f.Terms, &quit{}))
	},
	func(r *web.Request) (validation.Errors, error) {
		f := made()
		f.Terms = "x"
		return validation.Validate(r.Context(), &f,
			rule.Field(&f.Terms, bailing{}))
	},
}

// Blank are the rules that a blank field skips, whether validation finds their
// Implicit or not.
var Blank = []Case{
	func(r *web.Request) (validation.Errors, error) {
		f := made()
		return validation.Validate(r.Context(), &f,
			rule.Field(&f.Terms, quit{}))
	},
	func(r *web.Request) (validation.Errors, error) {
		f := made()
		return validation.Validate(r.Context(), &f,
			rule.Field(&f.Terms, lax{}))
	},
	func(r *web.Request) (validation.Errors, error) {
		f := made()
		return validation.Validate(r.Context(), &f,
			rule.Field(&f.Terms, &lax{}))
	},
	func(r *web.Request) (validation.Errors, error) {
		f := made()
		return validation.Validate(r.Context(), &f,
			rule.Field(&f.Terms, idle{}, &idle{}))
	},
	func(r *web.Request) (validation.Errors, error) {
		f := made()
		return validation.Validate(r.Context(), &f,
			rule.Field(&f.Terms, refusing{}))
	},
	func(r *web.Request) (validation.Errors, error) {
		f := made()
		return validation.Validate(r.Context(), &f,
			rule.Field(&f.Terms, demanding{}))
	},
}
