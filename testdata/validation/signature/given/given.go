// Package given holds the cases of calls that give rules.
package given

import (
	"context"

	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"example.com/app/validation/shared"
)

var ctx = context.Background()

// Given are calls that give rules, in place of the form's own method.
var Given = []func(r *web.Request){
	func(*web.Request) {
		var form shared.Listed
		_, _ = validation.Validate(ctx, &form, rule.Field(&form.Count, rule.Required))
	},
	func(r *web.Request) {
		var form shared.Listed
		_ = r.ValidateInto(&form, rule.Field(&form.Count, rule.Required))
	},
	func(r *web.Request) {
		var form shared.Listed
		_ = (*web.Request).ValidateIntoBag(r, "list", &form, rule.Field(&form.Count, rule.Required))
	},
	func(r *web.Request) {
		var form shared.Listed
		_ = r.QueryInto(&form, rule.Field(&form.Count, rule.Required))
	},
	func(*web.Request) {
		var form shared.Listed
		rules := []validation.FieldRules{rule.Field(&form.Count, rule.Required)}
		_, _ = validation.Validate(ctx, &form, rules...)
	},

	// They take the place of no other method.
	func(r *web.Request) {
		var form struct {
			Name    string
			Address shared.Address // want `the Rules method of shared\.Address returns \[\]validation\.Rule, so Laravel would ignore it: declare it as func \(\*shared\.Address\) Rules\(\) validation\.Rules`
		}
		_ = r.ValidateInto(&form, rule.Field(&form.Name, rule.Required))
	},
	func(*web.Request) {
		var form struct {
			Name string
			Row  shared.Counting // want `the Rules method of shared\.Counting has signature func\(\*shared\.Counting\) \(validation\.Rules, error\), which cannot be called here: declare it as func \(\*shared\.Counting\) Rules\(\) validation\.Rules or validate through web\.Request when using Rules\(\*web\.Request\) \(validation\.Rules, error\)`
		}
		rules := []validation.FieldRules{rule.Field(&form.Name, rule.Required)}
		_, _ = validation.Validate(ctx, &form, rules...)
	},
	func(*web.Request) {
		var form shared.Replies
		_, _ = validation.Validate(ctx, &form, rule.Field(&form.Replies, rule.Required)) // want `the Rules method of shared\.Replies returns \[\]validation\.Rule, so Laravel would ignore it: declare it as func \(\*shared\.Replies\) Rules\(\) validation\.Rules`
	},
}
