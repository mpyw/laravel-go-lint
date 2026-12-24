// Package own declares the methods that the framework can't call, where the
// report is. The oracle doesn't run its calls: it finds a case's want inside
// the case.
package own

import (
	"context"

	"go.laravel.com/validation"
	"go.laravel.com/web"

	"example.com/app/validation/shared"
)

// Signup is given by two calls.
type Signup struct {
	Name string
}

// Rules gives another type than validation.Rules.
func (f *Signup) Rules() []validation.Rule { return nil } // want `the Rules method of own\.Signup returns \[\]validation\.Rule, so Laravel would ignore it: declare it as func \(\*own\.Signup\) Rules\(\) validation\.Rules`

// Login holds a struct whose method takes the request. The mistake is a call
// that gives it to validation.Validate.
type Login struct {
	Device validation.Sometimes[Device]
}

// Device is a part of Login.
type Device struct {
	Name string
}

// Rules has the request.
func (Device) Rules(r *web.Request) (validation.Rules, error) {
	return validation.Rules{}, nil
}

// List has the mistake for each of its instances.
type List[T any] struct {
	Items []T
}

// Rules gives another type than validation.Rules.
func (List[T]) Rules() []T { return nil } // want `the Rules method of own\.List\[int\] returns \[\]int, so Laravel would ignore it: declare it as func \(\*own\.List\[int\]\) Rules\(\) validation\.Rules`

// timestamps is embedded in Post and in Page, where input can't name it.
type timestamps struct {
	Created string
}

func (timestamps) Rules() {} // want `the Rules method of own\.Post has signature func\(\*own\.Post\), which cannot be called here: declare it as func \(\*own\.Post\) Rules\(\) validation\.Rules or validate through web\.Request when using Rules\(\*web\.Request\) \(validation\.Rules, error\)`

// Post embeds timestamps.
type Post struct {
	timestamps
}

// Page does too.
type Page struct {
	timestamps
}

// Shipment holds two structs with one method, which another package
// declares.
type Shipment struct {
	From shared.Address // want `the Rules method of shared\.Address returns \[\]validation\.Rule, so Laravel would ignore it: declare it as func \(\*shared\.Address\) Rules\(\) validation\.Rules`
	To   shared.Address
}

// Token embeds a type of another package, whose method is the form's.
type Token struct {
	shared.Scopes // want `the Rules method of own\.Token returns \[\]validation\.Rule, so Laravel would ignore it: declare it as func \(\*own\.Token\) Rules\(\) validation\.Rules`
}

// Client does too, and panics in words of its own.
type Client struct {
	shared.Scopes // want `the Rules method of own\.Client returns \[\]validation\.Rule, so Laravel would ignore it: declare it as func \(\*own\.Client\) Rules\(\) validation\.Rules`
}

// Tags has such a method in this package.
type Tags []string

// Rules gives another type than validation.Rules.
func (Tags) Rules() []validation.Rule { return nil } // want `the Rules method of own\.Article returns \[\]validation\.Rule, so Laravel would ignore it: declare it as func \(\*own\.Article\) Rules\(\) validation\.Rules`

// Article embeds it.
type Article struct {
	Tags
}

// Video does too.
type Video struct {
	Tags
}

// Report isn't a form. No call gives it to the framework.
type Report struct {
	Name string
}

// Rules is a method of that name.
func (*Report) Rules() []string { return nil }

// Rules is a function of that name.
func Rules() []validation.Rule { return nil }

var ctx = context.Background()

// Calls are the calls that give the forms.
var Calls = []func(r *web.Request){
	func(r *web.Request) { _, _ = r.Bind[Report]() },
	func(r *web.Request) { _, _ = r.Validate[Signup]() },
	func(*web.Request) { _, _ = validation.Validate(ctx, &Signup{}) },
	func(r *web.Request) { _, _ = r.Validate[Login]() },
	func(*web.Request) {
		_, _ = validation.Validate(ctx, &Login{}) // want `the Rules method of own\.Device has signature func\(\*own\.Device, \*web\.Request\) \(validation\.Rules, error\), which cannot be called here: declare it as func \(\*own\.Device\) Rules\(\) validation\.Rules or validate through web\.Request when using Rules\(\*web\.Request\) \(validation\.Rules, error\)`
	},
	func(*web.Request) { _, _ = validation.Validate(ctx, &Login{}) },
	func(r *web.Request) { _, _ = r.Validate[List[int]]() },
	func(r *web.Request) { _, _ = r.Validate[List[string]]() },
	func(r *web.Request) { _, _ = r.Query[Post]() },
	func(r *web.Request) { _, _ = r.Query[Page]() },
	func(r *web.Request) { _, _ = r.Validate[Shipment]() },
	func(r *web.Request) { _, _ = r.Validate[Token]() },
	func(*web.Request) { _, _ = validation.Validate(ctx, &Client{}) },
	func(r *web.Request) { _, _ = r.Validate[Article]() },
	func(r *web.Request) { _, _ = r.Validate[Video]() },
	func(r *web.Request) {
		_, _ = r.Validate[shared.Listed]() // want `the Rules method of shared\.Listed returns \[\]validation\.Rule, so Laravel would ignore it: declare it as func \(\*shared\.Listed\) Rules\(\) validation\.Rules`
	},
	func(r *web.Request) { _, _ = r.Validate[shared.Listed]() },
}
