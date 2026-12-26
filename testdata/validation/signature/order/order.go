// Package order holds the cases of forms with two problems.
package order

import (
	"context"

	"go.laravel.com/validation"
	"go.laravel.com/web"

	"example.com/app/validation/shared"
)

var ctx = context.Background()

// Order holds forms with two problems. The report is of the first that the
// framework comes to.
var Order = []func(r *web.Request){
	// validation.Validate reads a struct's method before its fields.
	func(*web.Request) {
		_, _ = validation.Validate(ctx, &shared.Tagged{}) // want `the Rules method of shared\.Tagged returns \[\]validation\.Rule, so Laravel would ignore it: declare it as func \(\*shared\.Tagged\) Rules\(\) validation\.Rules`
	},
	func(*web.Request) {
		_, _ = validation.Validate(ctx, &shared.Doubled{}) // want `the Rules method of shared\.Doubled returns \[\]validation\.Rule, so Laravel would ignore it: declare it as func \(\*shared\.Doubled\) Rules\(\) validation\.Rules`
	},
	func(*web.Request) {
		_, _ = validation.Validate(ctx, &shared.Dotted{}) // want `the Rules method of shared\.Dotted returns \[\]validation\.Rule, so Laravel would ignore it: declare it as func \(\*shared\.Dotted\) Rules\(\) validation\.Rules`
	},
	// A form that reads text is no scalar.
	func(*web.Request) {
		_, _ = validation.Validate(ctx, &shared.Noted{}) // want `the Rules method of shared\.Noted returns \[\]validation\.Rule, so Laravel would ignore it: declare it as func \(\*shared\.Noted\) Rules\(\) validation\.Rules`
	},
	func(*web.Request) {
		type form struct {
			Name  string
			Title string `json:"Name"` // want `struct order\.form has multiple fields with JSON name "Name"; rename one or tag it json:"-"`
			Row   shared.Listed
		}
		_, _ = validation.Validate(ctx, &form{})
	},
	func(*web.Request) {
		var form struct{ Note shared.Noted } // want `nested struct shared\.Noted implements encoding\.TextUnmarshaler and defines Rules; TextUnmarshaler types bind as scalar text, so validate the enclosing field instead(?<hint> \(also give the field Note a type without a Rules method\))$`
		_, _ = validation.Validate(ctx, &form)
	},
	func(*web.Request) {
		var form struct {
			Row  shared.Valued // want `the Rules method of shared\.Valued returns \[\]validation\.Rule, so Laravel would ignore it: declare it as func \(\*shared\.Valued\) Rules\(\) validation\.Rules`
			Rows shared.Listed
		}
		_, _ = validation.Validate(ctx, &form)
	},

	// A call of web.Request looks for a Sometimes in the whole form first, and
	// then for two fields of one name.
	func(r *web.Request) {
		type form struct {
			Row  shared.Listed
			Tags []validation.Sometimes[string] // want `validation\.Sometimes\[string\] can only be used as a direct struct field(?<hint> \(declare Tags as validation\.Sometimes\[\[\]string\]\))$`
		}
		_, _ = r.Validate[form]()
	},
	func(r *web.Request) {
		_, _ = r.Validate[shared.Redoubled]() // want `struct shared\.Redoubled has multiple fields with JSON name "Name"; rename one or tag it json:"-"`
	},
	func(r *web.Request) {
		_, _ = r.Validate[shared.Starred]() // want `the Rules method of shared\.Starred returns \[\]validation\.Rule, so Laravel would ignore it: declare it as func \(\*shared\.Starred\) Rules\(\) validation\.Rules`
	},
}
