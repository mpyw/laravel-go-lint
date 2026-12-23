package pointer

import (
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"example.com/app/validation/shared"
)

// form is a form of the application.
var form order

// tree is a form that holds a form.
type tree struct {
	Label  string
	Parent *tree
	secret string
}

// draft has a field that points to a struct like its Author.
type draft struct {
	Title  string
	Editor *writer
	Author writer
}

type writer struct {
	Name  string
	email string
}

// essay has such a struct at the start of another field.
type essay struct {
	Editor *writer
	lead   lead
}

type lead struct {
	Writer writer
	Words  int
}

// team holds its members in an array.
type team struct {
	Members [2]player
	Captain string
}

type player struct{ Name string }

// owned points to what may hold it.
type owned struct {
	Title  string
	Owner  *owner
	secret string
}

type owner struct {
	Item owned
	Name string
}

// shelf holds a request, whose first field is a form.
type shelf struct{ Request request }

// crate has a field whose type reflection prints in a way of its own.
type crate struct {
	Box   shared.Page[struct{ ID int }]
	title string
}

// boxed holds a generic value.
type boxed struct{ Box box[int] }

type box[T any] struct {
	Name string
	Item T
}

// inBox gives a part of b, which may be a part of f.
func inBox[T any](f *boxed, b *box[T]) validation.Rules {
	return validation.For(f, rule.Field(&b.Name, rule.Required))
}

// text is a type of its own, whose values may be a type argument's.
func text[T any](v T) validation.Rules {
	var f order
	return validation.For(&f, rule.Field(&v, rule.Required))
}

// locally declares a form, which reflection prints as pointer.form with T's
// type in brackets.
func locally[T any]() {
	type form struct{ secret string }
	var f form
	_ = validation.For(&f, rule.Field(&f.secret, rule.Required))
}

// Unsure are pointers that the analyzer leaves alone. The framework panics on
// most of them. The oracle doesn't run them.
var Unsure = []func(r *web.Request){
	// The variable may point to the form, or into it.
	func(*web.Request) {
		f, other := &order{}, &order{}
		_ = validation.For(f, rule.Field(&other.Title, rule.Required))
	},
	func(*web.Request) {
		f := &order{}
		_ = validation.For(f, rule.Field(&form.Title, rule.Required))
	},
	func(*web.Request) {
		var f order
		p := &parcel{}
		_ = validation.For(&f, rule.Field(&p.Weight, rule.Required))
	},
	func(*web.Request) {
		var f team
		p := &f.Members[0]
		_ = validation.For(&f, rule.Field(&p.Name, rule.Required))
	},
	func(*web.Request) {
		s := &shelf{}
		f := &s.Request.Form
		_ = validation.For(f, rule.Field(&s.Request, rule.Required))
	},
	func(*web.Request) {
		var f boxed
		_ = inBox(&f, &f.Box)
	},
	func(*web.Request) { _ = text("") },
	func(*web.Request) { locally[int]() },

	// A pointer field may lead to the same place, and the framework then
	// names that field.
	func(*web.Request) {
		f := checkout{Shipping: &person{}}
		_ = validation.For(&f, rule.Field(&f.Shipping.Name, rule.Required))
	},
	func(*web.Request) {
		f := &tree{Parent: &tree{}}
		_ = validation.For(f, rule.Field(&f.Parent.Label, rule.Required))
	},
	func(*web.Request) {
		f := &tree{}
		f.Parent = f
		_ = validation.For(f, rule.Field(&f.secret, rule.Required))
	},
	func(*web.Request) {
		var f draft
		f.Editor = &f.Author
		_ = validation.For(&f, rule.Field(&f.Author.email, rule.Required))
	},
	func(*web.Request) {
		var f essay
		f.Editor = &f.lead.Writer
		_ = validation.For(&f, rule.Field(&f.lead, rule.Required))
	},
	func(*web.Request) {
		var a writer
		f := draft{Editor: &a}
		_ = validation.For(&f, rule.Field(&a.Name, rule.Required))
	},
	func(*web.Request) {
		o := &owner{}
		o.Item.Owner = o
		f := &o.Item
		_ = validation.For(f, rule.Field(&f.secret, rule.Required))
	},

	func(*web.Request) {
		var a agent
		f := stamped{Stamp: &Stamp{Agent: &a}}
		_ = validation.For(&f, rule.Field(&a.Code, rule.Required))
	},

	// The pointer is of an element, which may be anywhere.
	func(*web.Request) {
		var f order
		_ = validation.For(&f, rule.Field(&f.Tags[0], rule.Required))
	},
	func(*web.Request) {
		var f team
		_ = validation.For(&f, rule.Field(&f.Members[0].Name, rule.Required))
	},
	// The pointer isn't written in the call.
	func(*web.Request) {
		var f order
		p := &f.secret
		_ = validation.For(&f, rule.Field(p, rule.Same(p)))
	},
	func(*web.Request) {
		var f checkout
		_ = validation.For(&f, rule.Field(&(*f.Billing).Name, rule.Required))
	},
	// The framework reads no rule in an Each on a field that it refuses.
	func(*web.Request) {
		var f, other order
		p := &f.Title
		_ = validation.For(&f, rule.Field(p, rule.Each(rule.Same(&other.Title))))
	},

	// The field may be read through a pointer that is nil.
	func(*web.Request) {
		var f stamped
		_ = validation.For(&f, rule.Field(&f.Spare, rule.Required))
	},
	// Two values without a size may have one address.
	func(*web.Request) {
		var f, other ruled
		_ = validation.For(&f, rule.Field(&other.Agreed, rule.Required))
	},
	// The words aren't known.
	func(*web.Request) {
		var f, other crate
		_ = validation.For(&f, rule.Field(&other.Box, rule.Required))
	},
}
