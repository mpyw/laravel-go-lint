// Package request holds the cases of forms that a call of web.Request is given.
package request

import (
	"context"

	"go.laravel.com/web"

	"example.com/app/validation/shared"
)

var ctx = context.Background()

// Requests are the forms that a call of web.Request is given.
var Requests = []func(r *web.Request){
	func(r *web.Request) {
		_, _ = r.Validate[shared.Listed]() // want `the Rules method of shared\.Listed returns \[\]validation\.Rule, so Laravel would ignore it: declare it as func \(\*shared\.Listed\) Rules\(\) validation\.Rules`
	},
	func(r *web.Request) {
		var form shared.Counting
		_ = r.ValidateInto(&form) // want `the Rules method of shared\.Counting has signature func\(\*shared\.Counting\) \(validation\.Rules, error\), which cannot be called here: declare it as func \(\*shared\.Counting\) Rules\(\) validation\.Rules or validate through web\.Request when using Rules\(\*web\.Request\) \(validation\.Rules, error\)`
	},
	func(r *web.Request) {
		_, _ = r.ValidateIn[shared.Asking]("ask") // want `the Rules method of shared\.Asking has signature func\(\*shared\.Asking, \*web\.Request\) validation\.Rules, which cannot be called here: declare it as func \(\*shared\.Asking\) Rules\(\) validation\.Rules or validate through web\.Request when using Rules\(\*web\.Request\) \(validation\.Rules, error\)`
	},
	func(r *web.Request) {
		var form shared.Telling
		_ = r.ValidateIntoBag("tell", &form) // want `the Rules method of shared\.Telling has signature func\(\*shared\.Telling, \*web\.Request\) \(validation\.Rules, \*web\.Error\), which cannot be called here: declare it as func \(\*shared\.Telling\) Rules\(\) validation\.Rules or validate through web\.Request when using Rules\(\*web\.Request\) \(validation\.Rules, error\)`
	},
	func(r *web.Request) {
		_, _ = r.Query[shared.Waiting]() // want `the Rules method of shared\.Waiting has signature func\(\*shared\.Waiting, context\.Context\) \(validation\.Rules, error\), which cannot be called here: declare it as func \(\*shared\.Waiting\) Rules\(\) validation\.Rules or validate through web\.Request when using Rules\(\*web\.Request\) \(validation\.Rules, error\)`
	},
	func(r *web.Request) {
		var form shared.Paired
		_ = (*web.Request).QueryInto(r, &form) // want `the Rules method of shared\.Paired has signature func\(\*shared\.Paired, \*web\.Request, string\) \(validation\.Rules, error\), which cannot be called here: declare it as func \(\*shared\.Paired\) Rules\(\) validation\.Rules or validate through web\.Request when using Rules\(\*web\.Request\) \(validation\.Rules, error\)`
	},

	// These calls can also give the method the request.
	func(r *web.Request) { _, _ = r.Validate[shared.Requested]() },
	func(r *web.Request) { _, _ = r.Query[shared.Requested]() },
	func(r *web.Request) {
		type form struct {
			Rows []shared.Requested
			More *shared.Good
		}
		_, _ = r.Validate[form]()
	},

	// Binding a form reads no rules.
	func(r *web.Request) { _, _ = r.Bind[shared.Pointed]() },
	func(r *web.Request) { _ = r.BindInto(&shared.Pointed{}) },

	// The framework authorizes the request first, when it can.
	func(r *web.Request) {
		_, _ = r.Validate[shared.Allowed]() // want `the Rules method of shared\.Allowed returns \[\]validation\.Rule, so Laravel would ignore it: declare it as func \(\*shared\.Allowed\) Rules\(\) validation\.Rules`
	},
	func(r *web.Request) {
		_, _ = r.Validate[shared.Barred]() // want `the Rules method of shared\.Barred returns \[\]validation\.Rule, so Laravel would ignore it: declare it as func \(\*shared\.Barred\) Rules\(\) validation\.Rules`
	},
	func(r *web.Request) {
		_, _ = r.Validate[shared.Carried]() // want `the Rules method of shared\.Carried returns \[\]validation\.Rule, so Laravel would ignore it: declare it as func \(\*shared\.Carried\) Rules\(\) validation\.Rules`
	},
	// A field isn't a method.
	func(r *web.Request) {
		_, _ = r.Validate[shared.Permitted]() // want `the Rules method of shared\.Permitted returns \[\]validation\.Rule, so Laravel would ignore it: declare it as func \(\*shared\.Permitted\) Rules\(\) validation\.Rules`
	},
	// It panics on these first. webform reports a method that it can't call, and
	// one that it runs on nil, unless the form's own method may set the pointer.
	func(r *web.Request) { _, _ = r.Validate[shared.Guarded]() },
	func(r *web.Request) { _, _ = r.Validate[shared.Judged]() },
	func(r *web.Request) { _, _ = r.Validate[shared.Waved]() },
	func(r *web.Request) { _, _ = r.Validate[shared.Named]() },
	func(r *web.Request) { _, _ = r.Validate[shared.Thread]() },
	func(r *web.Request) { _, _ = r.Validate[shared.Gated]() },
	func(r *web.Request) { _, _ = r.Validate[shared.Regated]() },
	func(r *web.Request) { _, _ = r.Validate[shared.Bolted]() },
	func(r *web.Request) { _, _ = r.Validate[shared.Granted]() },
	func(r *web.Request) { _, _ = r.Validate[shared.Inner]() },

	// It also looks for fields that it can't bind. webform reports those.
	func(r *web.Request) {
		_, _ = r.Validate[shared.Cased]() // want `the Rules method of shared\.Cased returns \[\]validation\.Rule, so Laravel would ignore it: declare it as func \(\*shared\.Cased\) Rules\(\) validation\.Rules`
	},
	func(r *web.Request) { _, _ = r.Validate[shared.Calling]() },
	func(r *web.Request) { _, _ = r.Validate[shared.Reading]() },
	func(r *web.Request) { _, _ = r.Validate[shared.Imagined]() },
	func(r *web.Request) { _, _ = r.Validate[shared.Retitled]() },
	func(r *web.Request) { _, _ = r.Validate[shared.Recased]() },
	func(r *web.Request) { _, _ = r.Validate[shared.Moved]() },

	// And for two fields of one name, also in an embedded struct.
	func(r *web.Request) {
		_, _ = r.Validate[shared.Skipping]() // want `struct shared\.Clashing has multiple fields with JSON name "Name"; rename one or tag it json:"-"`
	},
	func(r *web.Request) {
		_, _ = r.Validate[shared.Covering]() // want `struct shared\.Crossing has multiple fields with JSON name "Name"; rename one or tag it json:"-"`
	},
}
