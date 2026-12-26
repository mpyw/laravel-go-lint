// Package nested holds the cases of the places of a struct in a form.
package nested

import (
	"context"

	"go.laravel.com/validation"
	"go.laravel.com/web"

	"example.com/app/validation/shared"
)

var ctx = context.Background()

// These are unexported names of embedded types.
type (
	base   = shared.Trunk
	stem   = shared.Stem
	leaf   = shared.Leaf
	knot   = shared.Knot
	lister = shared.Lister
)

// Places are the places of the struct in a form.
var Places = []func(r *web.Request){
	func(*web.Request) {
		var form struct {
			Name    string
			Address shared.Address // want `the Rules method of shared\.Address returns \[\]validation\.Rule, so Laravel would ignore it: declare it as func \(\*shared\.Address\) Rules\(\) validation\.Rules`
		}
		_, _ = validation.Validate(ctx, &form)
	},
	func(r *web.Request) {
		type form struct {
			Lines map[string][]*shared.Listed // want `the Rules method of shared\.Listed returns \[\]validation\.Rule, so Laravel would ignore it: declare it as func \(\*shared\.Listed\) Rules\(\) validation\.Rules`
		}
		_, _ = r.Validate[form]()
	},
	func(r *web.Request) {
		type form struct {
			Row validation.Sometimes[shared.Counted] // want `the Rules method of shared\.Counted has signature func\(\*shared\.Counted, int\) validation\.Rules, which cannot be called here: declare it as func \(\*shared\.Counted\) Rules\(\) validation\.Rules or validate through web\.Request when using Rules\(\*web\.Request\) \(validation\.Rules, error\)`
		}
		_, _ = r.Query[form]()
	},
	func(r *web.Request) {
		type form struct {
			Page shared.Page[shared.Valued] // want `the Rules method of shared\.Valued returns \[\]validation\.Rule, so Laravel would ignore it: declare it as func \(\*shared\.Valued\) Rules\(\) validation\.Rules`
		}
		_, _ = r.Validate[form]()
	},
	// The field is in another package.
	func(r *web.Request) {
		_, _ = r.Validate[shared.Order]() // want `the Rules method of shared\.Venue returns \[\]validation\.Rule, so Laravel would ignore it: declare it as func \(\*shared\.Venue\) Rules\(\) validation\.Rules`
	},
	// The framework goes to no field that input can't name.
	func(r *web.Request) {
		type form struct {
			row  shared.Pointed
			Rows []shared.Pointed `json:"-"`
			Row  map[int]shared.Pointed
		}
		_, _ = r.Validate[form]()
		_ = form{}.row
	},

	// The method of an embedded struct is the form's too, and is looked for
	// where it is declared.
	func(*web.Request) {
		type form struct {
			shared.Base // want `the Rules method of shared\.Base returns \[\]validation\.Rule, so Laravel would ignore it: declare it as func \(\*shared\.Base\) Rules\(\) validation\.Rules`
		}
		_, _ = validation.Validate(ctx, &form{})
	},
	func(*web.Request) {
		type form struct {
			*shared.Silent // want `the Rules method of shared\.Silent has signature func\(\*shared\.Silent\), which cannot be called here: declare it as func \(\*shared\.Silent\) Rules\(\) validation\.Rules or validate through web\.Request when using Rules\(\*web\.Request\) \(validation\.Rules, error\)`
			Name           string
		}
		_, _ = validation.Validate(ctx, &form{})
	},
	func(*web.Request) {
		_, _ = validation.Validate(ctx, &shared.Hiding{}) // want `the Rules method of shared\.Root returns \[\]validation\.Rule, so Laravel would ignore it: declare it as func \(\*shared\.Root\) Rules\(\) validation\.Rules`
	},
	func(*web.Request) {
		_, _ = validation.Validate(ctx, &shared.Hidden{}) // want `the Rules method of shared\.Hidden returns \[\]validation\.Rule, so Laravel would ignore it: declare it as func \(\*shared\.Hidden\) Rules\(\) validation\.Rules`
	},
	// The framework doesn't come to an embedded struct that input can't name.
	func(*web.Request) {
		type form struct{ base } // want `the Rules method of nested\.form returns \[\]validation\.Rule, so Laravel would ignore it: declare it as func \(\*nested\.form\) Rules\(\) validation\.Rules`
		_, _ = validation.Validate(ctx, &form{})
	},
	func(*web.Request) {
		type form struct {
			shared.Failing `json:"-"` // want `the Rules method of nested\.form returns error, so Laravel would ignore it: declare it as func \(\*nested\.form\) Rules\(\) validation\.Rules`
		}
		_, _ = validation.Validate(ctx, &form{})
	},
	func(*web.Request) {
		type form struct {
			shared.Pointed `json:"pointed"` // want `the Rules method of nested\.form returns \*validation\.Rules, so Laravel would ignore it: declare it as func \(\*nested\.form\) Rules\(\) validation\.Rules`
		}
		_, _ = validation.Validate(ctx, &form{})
	},
	// The form has the method of stem. The framework leaves it to the two structs in
	// Twice, and then panics on another problem.
	func(*web.Request) {
		type form struct {
			stem
			shared.Twice // want `struct nested\.form has multiple fields with JSON name "Count"; rename one or tag it json:"-"`
		}
		_, _ = validation.Validate(ctx, &form{})
	},
	// The interface's method is the form's, and the framework names the
	// interface.
	func(*web.Request) {
		type form struct{ shared.Lister } // want `the Rules method of shared\.Lister returns \[\]validation\.Rule, so Laravel would ignore it: declare it as Rules\(\) validation\.Rules`
		_, _ = validation.Validate(ctx, &form{})
	},
	func(*web.Request) {
		type form struct{ lister } // want `the Rules method of nested\.form returns \[\]validation\.Rule, so Laravel would ignore it: declare it as func \(\*nested\.form\) Rules\(\) validation\.Rules`
		_, _ = validation.Validate(ctx, &form{})
	},
	// A field that isn't embedded gives the form no method, and neither does a
	// struct that embeds itself.
	func(*web.Request) {
		type form struct {
			leaf // want `the Rules method of nested\.form returns \[\]validation\.Rule, so Laravel would ignore it: declare it as func \(\*nested\.form\) Rules\(\) validation\.Rules`
			Next shared.Lister
		}
		_, _ = validation.Validate(ctx, &form{})
	},
	func(*web.Request) {
		type form struct {
			knot // want `the Rules method of nested\.form returns \[\]validation\.Rule, so Laravel would ignore it: declare it as func \(\*nested\.form\) Rules\(\) validation\.Rules`
			*shared.Loop
		}
		_, _ = validation.Validate(ctx, &form{})
	},
}
