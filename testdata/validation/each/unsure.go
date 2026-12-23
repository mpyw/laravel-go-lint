package each

import (
	"context"

	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"example.com/app/validation/shared"
)

var (
	items = rule.Each(rule.Max(10))
	build = rule.Each
	for_  = validation.For[note]
)

func tagged() rule.EachRule { return rule.Each(rule.Max(10)) }

func form() *note { return &note{} }

func target() (context.Context, *note) { return ctx, &note{} }

func titled() (*string, validation.Rule) {
	var s string
	return &s, rule.Each()
}

func long() (bool, validation.Rule) { return true, rule.Each() }

// Rules builds the rules of a form whose name isn't known.
func (f *page[T]) Rules() validation.Rules {
	return validation.For(f, rule.Field(&f.Total, rule.Each(rule.Max(10))))
}

// locally declares a form, which reflection prints as each.form with T's type
// in brackets.
func locally[T any]() {
	type form struct{ Title string }
	var f form
	_ = validation.For(&f, rule.Field(&f.Title, rule.Each(rule.Max(10))))
}

// Locally does so in a method of a generic type.
func (page[_]) Locally() {
	type form struct{ Title string }
	var f form
	_ = validation.For(&f, rule.Field(&f.Title, rule.Each(rule.Max(10))))
}

// titledBy has a field of a type that it declares.
func titledBy[T any]() {
	type title struct{ Text string }
	var f struct{ Title *title }
	_ = validation.For(&f, rule.Field(&f.Title, rule.Each(rule.Max(10))))
}

// crate has a field whose type reflection prints in a way of its own.
type crate struct {
	Box shared.Page[struct{ ID int }]
}

// loop points to itself, so the framework never gets out of it.
type loop *loop

// Unsure are calls that the analyzer leaves alone. The framework panics on
// most of them. The oracle doesn't run them, and must not: two never return.
var Unsure = []func(r *web.Request){
	// The rule isn't written in the call.
	func(*web.Request) {
		var f note
		_ = validation.For(&f, rule.Field(&f.Title, items))
	},
	func(*web.Request) {
		var f note
		_ = validation.For(&f, rule.Field(&f.Title, tagged().Label("tag")))
	},
	func(*web.Request) {
		var f note
		_ = validation.For(&f, rule.Field(&f.Title, build(rule.Max(10))))
	},
	func(*web.Request) {
		var f note
		_ = validation.For(&f, rule.Field(&f.Title, []validation.Rule{rule.Each(rule.Max(10))}...))
	},
	func(*web.Request) {
		var f note
		_ = validation.For(&f, []validation.FieldRules{rule.Field(&f.Title, rule.Each(rule.Max(10)))}...)
	},
	func(*web.Request) {
		var f note
		_ = validation.For(&f, rule.Field(&f.Title, rule.EachRule.Label(rule.Each(rule.Max(10)), "tag")))
	},
	func(*web.Request) {
		var f note
		_ = validation.For(&f, rule.Field(titled()))
	},
	func(*web.Request) {
		var f note
		_ = validation.For(&f, rule.Field(&f.Title, rule.When(long())))
	},

	// The field isn't.
	func(*web.Request) {
		var f note
		p := &f.Title
		_ = validation.For(&f, rule.Field(p, rule.Each(rule.Max(10))))
	},
	func(*web.Request) {
		var f note
		_ = validation.For(&f, rule.Field(&f.Tags[0], rule.Each(rule.Max(10))))
	},
	func(*web.Request) {
		var f struct{ Names chan *string }
		_ = validation.For(&f, rule.Field(<-f.Names, rule.Each(rule.Max(10))))
	},

	// The form isn't, or its type isn't known.
	func(*web.Request) {
		_ = validation.For(form(), rule.Field(&form().Title, rule.Each(rule.Max(10))))
	},
	func(r *web.Request) {
		var f note
		var dst any = &f
		_ = r.ValidateInto(dst, rule.Field(&f.Title, rule.Each(rule.Max(10))))
	},
	func(*web.Request) { _, _ = validation.Validate(target()) },
	func(*web.Request) { _ = (&page[int]{}).Rules() },
	func(*web.Request) { locally[int]() },
	func(*web.Request) { page[int]{}.Locally() },
	func(*web.Request) { titledBy[int]() },

	// The call isn't read.
	func(*web.Request) {
		var f note
		_ = for_(&f, rule.Field(&f.Title, rule.Each(rule.Max(10))))
	},
	func(*web.Request) {
		var f note
		_, _ = validation.Validator{}.Validate(ctx, validation.Input{
			Target: &f,
			Fields: []validation.FieldRules{rule.Field(&f.Title, rule.Each(rule.Max(10)))},
		})
	},

	// The field may be read through a pointer that is nil.
	func(*web.Request) {
		f := stamped{Stamp: &Stamp{}}
		_ = validation.For(&f, rule.Field(&f.Owner, rule.Each(rule.Max(10))))
	},
	func(*web.Request) {
		f := stamped{Stamp: &Stamp{}}
		_ = validation.For(&f, rule.Field(&f.Color, rule.Each(rule.Max(10))))
	},
	func(*web.Request) {
		f := post{Editor: &author{}}
		_ = validation.For(&f, rule.Field(&f.Editor.Name, rule.Each(rule.Max(10))))
	},
	// Another field without a size may have the field's address.
	func(*web.Request) {
		var f struct{ Only struct{} }
		_ = validation.For(&f, rule.Field(&f.Only, rule.Each(rule.Max(10))))
	},
	// The words aren't known.
	func(*web.Request) {
		var f crate
		_ = validation.For(&f, rule.Field(&f.Box, rule.Each(rule.Max(10))))
	},
	func(*web.Request) {
		var f struct{ Loop loop }
		_ = validation.For(&f, rule.Field(&f.Loop, rule.Each(rule.Max(10))))
	},
}
