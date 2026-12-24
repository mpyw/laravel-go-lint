// Package target holds the cases of the destinations that web.Request is given.
package target

import (
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"
)

// Form is a form.
type Form struct {
	Name string
}

// Pointer is a pointer type with a name.
type Pointer *Form

// A Context embeds the request.
type Context struct {
	*web.Request
}

// A Binder has a method with the name of one of the request's.
type Binder struct{}

// BindInto takes anything.
func (Binder) BindInto(any) error { return nil }

func rules(form *Form) (*Form, validation.FieldRules) {
	return form, rule.Field(&form.Name, rule.Required)
}

func pick(form *Form) *Form { return &Form{} }

func bindNew[T any](r *web.Request) {
	form := new(T)
	_ = r.BindInto(form)
	_, _ = r.Bind[T]()
}

// Destinations are the calls that are given a destination.
var Destinations = []func(r *web.Request){
	func(r *web.Request) {
		var form Form
		_ = r.BindInto(form) // want `Bind and Validate need a non-nil pointer, not target\.Form`
	},
	func(r *web.Request) {
		_ = r.BindInto(nil) // want `Bind and Validate need a non-nil pointer, not <nil>`
	},
	func(r *web.Request) {
		_ = r.BindInto((*Form)(nil)) // want `Bind and Validate need a non-nil pointer, not \*target\.Form`
	},
	func(r *web.Request) {
		_ = r.BindInto(map[string]any{}) // want `Bind and Validate need a non-nil pointer, not map\[string\]interface \{\}`
	},
	func(r *web.Request) {
		_ = Context{r}.BindInto(Form{}) // want `Bind and Validate need a non-nil pointer, not target\.Form`
	},
	func(r *web.Request) {
		_ = (*web.Request).BindInto(r, 1) // want `Bind and Validate need a non-nil pointer, not int`
	},
	func(r *web.Request) {
		var form Form
		_ = r.ValidateInto(form, rule.Field(&form.Name, rule.Required)) // want `Validate needs a non-nil pointer to a struct, not target\.Form`
	},
	func(r *web.Request) {
		_ = r.ValidateInto(nil) // want `Validate needs a non-nil pointer to a struct, not <nil>`
	},
	func(r *web.Request) {
		_ = r.ValidateInto((Pointer(nil))) // want `Validate needs a non-nil pointer to a struct, not target\.Pointer`
	},
	func(r *web.Request) {
		var ids []int
		_ = r.ValidateInto(&ids) // want `Validate needs a non-nil pointer to a struct, not \*\[\]int$`
	},
	func(r *web.Request) {
		form := &Form{}
		_ = r.ValidateInto(&form) // want `Validate needs a non-nil pointer to a struct, not \*\*target\.Form(?<hint> \(give it a \*target\.Form that isn't nil, not a pointer to one\))$`
	},
	func(r *web.Request) {
		_ = r.ValidateIntoBag("login", Form{}) // want `Validate needs a non-nil pointer to a struct, not target\.Form`
	},
	func(r *web.Request) {
		_ = r.QueryInto(Form{}) // want `Query needs a non-nil pointer to a struct, not target\.Form$`
	},
	func(r *web.Request) {
		_ = r.QueryInto(new(string)) // want `Query needs a non-nil pointer to a struct, not \*string(?<hint> \(declare a struct with a field for each name in the query\))$`
	},

	// The call makes a pointer to its type argument.
	func(r *web.Request) {
		_, _ = r.Validate[[]Form]() // want `Validate needs a non-nil pointer to a struct, not \*\[\]target\.Form$`
	},
	func(r *web.Request) {
		_, _ = r.ValidateIn[*Form]("login") // want `Validate needs a non-nil pointer to a struct, not \*\*target\.Form(?<hint> \(write ValidateIn\[target\.Form\], which makes the pointer itself\))$`
	},
	func(r *web.Request) {
		_, _ = r.Query[any]() // want `Query needs a non-nil pointer to a struct, not \*interface \{\}(?<hint> \(declare a struct with a field for each name in the query\))$`
	},

	func(r *web.Request) {
		_, _ = r.Query[*Form]() // want `Query needs a non-nil pointer to a struct, not \*\*target\.Form(?<hint> \(write Query\[target\.Form\], which makes the pointer itself\))$`
	},
	func(r *web.Request) {
		_, _ = r.Query[**Form]() // want `Query needs a non-nil pointer to a struct, not \*\*\*target\.Form$`
	},
	func(r *web.Request) {
		_ = r.QueryInto(nil) // want `Query needs a non-nil pointer to a struct, not <nil>$`
	},
	func(r *web.Request) {
		_ = r.QueryInto([]int{}) // want `Query needs a non-nil pointer to a struct, not \[\]int(?<hint> \(declare a struct with a field for each name in the query\))$`
	},

	// The framework takes these.
	func(r *web.Request) {
		var form struct {
			IDs []int64 `json:"ids"`
		}
		_ = r.QueryInto(&form)
	},
	func(r *web.Request) { _ = r.BindInto(&Form{}) },
	func(r *web.Request) { _ = r.BindInto(new([]int)) },
	func(r *web.Request) {
		form := &Form{}
		_ = r.BindInto(&form)
	},
	func(r *web.Request) { _, _ = r.Bind[[]string]() },
	func(r *web.Request) { _, _ = r.Bind[*Form]() },
	func(r *web.Request) { _ = r.ValidateInto(new(Form)) },
	func(r *web.Request) { _ = r.ValidateInto(Pointer(&Form{})) },
	func(r *web.Request) { _ = r.ValidateInto(pick(nil)) },
	func(r *web.Request) { _ = r.ValidateInto(any(&Form{})) },
	func(r *web.Request) { _ = r.ValidateInto(rules(&Form{})) },
	func(r *web.Request) { _ = r.ValidateInto(&struct{ Page int }{Page: 1}) },
	func(r *web.Request) { _ = r.QueryInto(&Form{}) },
	func(r *web.Request) { _, _ = r.Validate[Form]() },
	func(r *web.Request) { bindNew[Form](r) },
	func(*web.Request) { _ = Binder{}.BindInto(Form{}) },
}
