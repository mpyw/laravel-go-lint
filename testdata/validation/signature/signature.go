// Package signature holds the cases of forms with a Rules method that the
// framework can't call, which validationform reports. A case gives one
// form's type to the framework, given a request without input. The oracle runs
// each and holds its panic to the case's want.
//
// A method gets one report in a package, at its name when that package declares
// it. So the structs here are of package shared, and no two cases of a package
// have a want of one method. The packages inside this one hold other cases.
package signature

import (
	"context"

	"go.laravel.com/validation"
	"go.laravel.com/web"

	"example.com/app/validation/shared"
)

var ctx = context.Background()

// Signatures are the forms that validation.Validate is given.
var Signatures = []func(r *web.Request){
	func(*web.Request) {
		_, _ = validation.Validate(ctx, &shared.Listed{}) // want `the Rules method of shared\.Listed returns \[\]validation\.Rule, so Laravel would ignore it: declare it as func \(\*shared\.Listed\) Rules\(\) validation\.Rules`
	},
	func(*web.Request) {
		_, _ = validation.Validate(ctx, &shared.Valued{}) // want `the Rules method of shared\.Valued returns \[\]validation\.Rule, so Laravel would ignore it: declare it as func \(\*shared\.Valued\) Rules\(\) validation\.Rules`
	},
	func(*web.Request) {
		_, _ = validation.Validate(ctx, &shared.Pointed{}) // want `the Rules method of shared\.Pointed returns \*validation\.Rules, so Laravel would ignore it: declare it as func \(\*shared\.Pointed\) Rules\(\) validation\.Rules`
	},
	func(*web.Request) {
		_, _ = validation.Validate(ctx, &shared.Failing{}) // want `the Rules method of shared\.Failing returns error, so Laravel would ignore it: declare it as func \(\*shared\.Failing\) Rules\(\) validation\.Rules`
	},
	func(*web.Request) {
		_, _ = validation.Validate(ctx, &shared.Counting{}) // want `the Rules method of shared\.Counting has signature func\(\*shared\.Counting\) \(validation\.Rules, error\), which cannot be called here: declare it as func \(\*shared\.Counting\) Rules\(\) validation\.Rules or validate through web\.Request when using Rules\(\*web\.Request\) \(validation\.Rules, error\)`
	},
	func(*web.Request) {
		_, _ = validation.Validate(ctx, &shared.Silent{}) // want `the Rules method of shared\.Silent has signature func\(\*shared\.Silent\), which cannot be called here: declare it as func \(\*shared\.Silent\) Rules\(\) validation\.Rules or validate through web\.Request when using Rules\(\*web\.Request\) \(validation\.Rules, error\)`
	},
	func(*web.Request) {
		_, _ = validation.Validate(ctx, &shared.Counted{}) // want `the Rules method of shared\.Counted has signature func\(\*shared\.Counted, int\) validation\.Rules, which cannot be called here: declare it as func \(\*shared\.Counted\) Rules\(\) validation\.Rules or validate through web\.Request when using Rules\(\*web\.Request\) \(validation\.Rules, error\)`
	},
	func(*web.Request) {
		_, _ = validation.Validate(ctx, &shared.Listing{}) // want `the Rules method of shared\.Listing has signature func\(\*shared\.Listing, \.\.\.string\) validation\.Rules, which cannot be called here: declare it as func \(\*shared\.Listing\) Rules\(\) validation\.Rules or validate through web\.Request when using Rules\(\*web\.Request\) \(validation\.Rules, error\)`
	},
	func(*web.Request) {
		_, _ = validation.Validate(ctx, &shared.Requested{}) // want `the Rules method of shared\.Requested has signature func\(\*shared\.Requested, \*web\.Request\) \(validation\.Rules, error\), which cannot be called here: declare it as func \(\*shared\.Requested\) Rules\(\) validation\.Rules or validate through web\.Request when using Rules\(\*web\.Request\) \(validation\.Rules, error\)`
	},
	func(*web.Request) {
		_, _ = validation.Validate(ctx, &shared.Filter[string]{}) // want `the Rules method of shared\.Filter\[string\] returns \[\]string, so Laravel would ignore it: declare it as func \(\*shared\.Filter\[string\]\) Rules\(\) validation\.Rules`
	},

	// The framework calls the method, or finds none.
	func(*web.Request) { _, _ = validation.Validate(ctx, &shared.Good{}) },
	func(*web.Request) { _, _ = validation.Validate(ctx, &shared.Chosen{}) },
	func(*web.Request) { _, _ = validation.Validate(ctx, &shared.Written{}) },
}
