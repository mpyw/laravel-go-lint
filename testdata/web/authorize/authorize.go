// Package authorize holds the cases of the Authorize methods of forms.
package authorize

import (
	"context"

	"go.laravel.com/validation"
	"go.laravel.com/web"

	"example.com/app/web/shared"
)

// Signatures are the forms whose own Authorize method the framework ignores,
// and some that it calls.
var Signatures = []func(r *web.Request){
	func(r *web.Request) {
		_, _ = r.Validate[shared.Open]() // want `the Authorize method of shared\.Open has signature func\(\*shared\.Open\) error, so Laravel would ignore it: declare it as func \(\*shared\.Open\) Authorize\(\*web\.Request\) error`
	},
	func(r *web.Request) {
		var form shared.Judged
		_ = r.ValidateInto(&form) // want `the Authorize method of shared\.Judged has signature func\(\*shared\.Judged, \*web\.Request\) bool, so Laravel would ignore it: declare it as func \(\*shared\.Judged\) Authorize\(\*web\.Request\) error`
	},
	func(r *web.Request) {
		_, _ = r.ValidateIn[shared.Waved]("wave") // want `the Authorize method of shared\.Waved has signature func\(\*shared\.Waved, \*web\.Request\) \(error, bool\), so Laravel would ignore it: declare it as func \(\*shared\.Waved\) Authorize\(\*web\.Request\) error`
	},
	func(r *web.Request) {
		_ = r.ValidateIntoBag("name", new(shared.Named)) // want `the Authorize method of shared\.Named has signature func\(\*shared\.Named, context\.Context\) error, so Laravel would ignore it: declare it as func \(\*shared\.Named\) Authorize\(\*web\.Request\) error`
	},
	func(r *web.Request) {
		_, _ = r.Query[shared.Many]() // want `the Authorize method of shared\.Many has signature func\(\*shared\.Many, \.\.\.\*web\.Request\) error, so Laravel would ignore it: declare it as func \(\*shared\.Many\) Authorize\(\*web\.Request\) error`
	},
	func(r *web.Request) {
		_ = (*web.Request).QueryInto(r, &shared.Typed{}) // want `the Authorize method of shared\.Typed has signature func\(\*shared\.Typed, \*web\.Request\) \*web\.Error, so Laravel would ignore it: declare it as func \(\*shared\.Typed\) Authorize\(\*web\.Request\) error`
	},
	func(r *web.Request) {
		_, _ = r.Validate[shared.Paired]() // want `the Authorize method of shared\.Paired has signature func\(\*shared\.Paired, \*web\.Request, string\) error, so Laravel would ignore it: declare it as func \(\*shared\.Paired\) Authorize\(\*web\.Request\) error`
	},

	// The method comes before a Rules method, and before all that the form holds.
	func(r *web.Request) {
		_, _ = r.Validate[shared.Ruled]() // want `the Authorize method of shared\.Ruled has signature func\(\*shared\.Ruled\) error, so Laravel would ignore it: declare it as func \(\*shared\.Ruled\) Authorize\(\*web\.Request\) error`
	},
	func(r *web.Request) {
		_, _ = r.Validate[shared.Doubling]() // want `the Authorize method of shared\.Doubling has signature func\(\*shared\.Doubling\) error, so Laravel would ignore it: declare it as func \(\*shared\.Doubling\) Authorize\(\*web\.Request\) error`
	},

	// A generic form's method is its instance's.
	func(r *web.Request) {
		_, _ = r.Validate[shared.List[int]]() // want `the Authorize method of shared\.List\[int\] has signature func\(\*shared\.List\[int\]\) error, so Laravel would ignore it: declare it as func \(\*shared\.List\[int\]\) Authorize\(\*web\.Request\) error`
	},
	func(r *web.Request) {
		_, _ = r.Validate[shared.Sealed[int]]() // want `the Authorize method of shared\.Sealed\[int\] has signature func\(\*shared\.Sealed\[int\]\) error, so Laravel would ignore it: declare it as func \(\*shared\.Sealed\[int\]\) Authorize\(\*web\.Request\) error`
	},
	func(r *web.Request) {
		_, _ = r.Validate[shared.Opaque[string]]() // want `the Authorize method of shared\.Opaque\[string\] has signature func\(\*shared\.Opaque\[string\], string\) error, so Laravel would ignore it: declare it as func \(\*shared\.Opaque\[string\]\) Authorize\(\*web\.Request\) error`
	},
	func(r *web.Request) { _, _ = r.Validate[shared.Opaque[*web.Request]]() },

	// The framework calls these.
	func(r *web.Request) { _, _ = r.Validate[shared.Guard]() },
	func(r *web.Request) { _ = r.QueryInto(&shared.Desk{}) },
	func(r *web.Request) { _, _ = r.Validate[shared.Permitted]() },

	// Binding a form, and validating it without a request, reads no Authorize
	// method.
	func(r *web.Request) { _, _ = r.Bind[shared.Open]() },
	func(r *web.Request) { _ = r.BindInto(&shared.Open{}) },
	func(*web.Request) { _, _ = validation.Validate(context.Background(), &shared.Open{}) },

	// Another problem comes first.
	func(r *web.Request) {
		_, _ = r.Validate[shared.Calling]() // want `field Hook on shared\.Calling has unbindable type func\(\); tag it json:"-", unexport it, or use a supported type`
	},
	func(r *web.Request) {
		_, _ = r.Validate[shared.Cased]() // want `field Name on shared\.Cased has unknown transform "title"; use "lowercase" or "uppercase"`
	},
	func(r *web.Request) { _, _ = r.Validate[shared.Placed]() },
	func(r *web.Request) { _, _ = r.Validate[shared.Doubled]() },
}

// Nested are the forms that hold a struct with an Authorize method.
var Nested = []func(r *web.Request){
	func(r *web.Request) {
		type form struct {
			Address shared.Guard // want `nested struct shared\.Guard defines Authorize, which only runs on the top-level form; call it from the root form's Authorize method or extract a struct without Authorize(?<hint> \(calling it isn't enough: also give the field Address a type without an Authorize method\))$`
		}
		_, _ = r.Validate[form]()
	},
	func(r *web.Request) {
		var form struct {
			Desks []*shared.Desk // want `nested struct shared\.Desk defines Authorize, which only runs on the top-level form; call it from the root form's Authorize method or extract a struct without Authorize(?<hint> \(calling it isn't enough: also give the field Desks a type without an Authorize method\))$`
		}
		_ = r.ValidateInto(&form)
	},
	func(r *web.Request) {
		type form struct {
			Desks map[string][2]shared.Guard // want `nested struct shared\.Guard defines Authorize, which only runs on the top-level form; call it from the root form's Authorize method or extract a struct without Authorize(?<hint> \(calling it isn't enough: also give the field Desks a type without an Authorize method\))$`
		}
		_, _ = r.Query[form]()
	},
	func(r *web.Request) {
		type form struct {
			Desk validation.Sometimes[*shared.Desk] // want `nested struct shared\.Desk defines Authorize, which only runs on the top-level form; call it from the root form's Authorize method or extract a struct without Authorize(?<hint> \(calling it isn't enough: also give the field Desk a type without an Authorize method\))$`
		}
		_, _ = r.Validate[form]()
	},
	func(r *web.Request) {
		type form struct {
			Stamp shared.Stamp // want `nested struct shared\.Stamp defines Authorize, which only runs on the top-level form; call it from the root form's Authorize method or extract a struct without Authorize(?<hint> \(calling it isn't enough: also give the field Stamp a type without an Authorize method\))$`
		}
		_, _ = r.Validate[form]()
	},
	func(r *web.Request) {
		type form struct {
			Shut shared.Shut // want `the Authorize method of shared\.Shut has signature func\(\*shared\.Shut\) error, so Laravel would ignore it: declare it as func \(\*shared\.Shut\) Authorize\(\*web\.Request\) error`
		}
		_, _ = r.Validate[form]()
	},
	func(r *web.Request) {
		type form struct {
			Doors []shared.Shut // want `the Authorize method of shared\.Shut has signature func\(\*shared\.Shut\) error, so Laravel would ignore it: declare it as func \(\*shared\.Shut\) Authorize\(\*web\.Request\) error`
		}
		_, _ = r.Validate[form]()
	},

	// The struct that has the method is inside the form since Address is.
	func(r *web.Request) {
		type form struct {
			Address shared.Address // want `nested struct shared\.Guard defines Authorize, which only runs on the top-level form; call it from the root form's Authorize method or extract a struct without Authorize(?<hint> \(calling it isn't enough: also give the field Address a type without an Authorize method\))$`
		}
		_, _ = r.Validate[form]()
	},
	func(r *web.Request) {
		type row struct {
			shared.Address
		}
		type form struct {
			Rows []row // want `nested struct shared\.Guard defines Authorize, which only runs on the top-level form; call it from the root form's Authorize method or extract a struct without Authorize(?<hint> \(calling it isn't enough: also give the field Rows a type without an Authorize method\))$`
		}
		_, _ = r.Validate[form]()
	},
	// The framework comes to one struct both at the top level and inside it.
	func(r *web.Request) {
		type form struct {
			shared.Address
			Billing shared.Address // want `nested struct shared\.Guard defines Authorize, which only runs on the top-level form; call it from the root form's Authorize method or extract a struct without Authorize(?<hint> \(calling it isn't enough: also give the field Billing a type without an Authorize method\))$`
		}
		_, _ = r.Validate[form]()
	},
	func(r *web.Request) {
		_, _ = r.Validate[shared.Thread]() // want `nested struct shared\.Thread defines Authorize, which only runs on the top-level form; call it from the root form's Authorize method or extract a struct without Authorize(?<hint> \(calling it isn't enough: also give the field Replies a type without an Authorize method\))$`
	},
	func(r *web.Request) {
		type form struct {
			shared.Guard `json:"guard"` // want `nested struct shared\.Guard defines Authorize, which only runs on the top-level form; call it from the root form's Authorize method or extract a struct without Authorize(?<hint> \(calling it isn't enough: also give the field Guard a type without an Authorize method\))$`
		}
		_, _ = r.Validate[form]()
	},
	func(r *web.Request) {
		type form struct {
			Tagged shared.Tagged // want `nested struct shared\.Tagged defines Authorize, which only runs on the top-level form; call it from the root form's Authorize method or extract a struct without Authorize(?<hint> \(calling it isn't enough: also give the field Tagged a type without an Authorize method\))$`
		}
		_, _ = r.Validate[form]()
	},
	func(r *web.Request) {
		_, _ = r.Validate[shared.Page[shared.Guard]]() // want `nested struct shared\.Guard defines Authorize, which only runs on the top-level form; call it from the root form's Authorize method or extract a struct without Authorize`
	},
	func(r *web.Request) {
		type form struct {
			shared.Page[shared.Guard] // want `nested struct shared\.Guard defines Authorize, which only runs on the top-level form; call it from the root form's Authorize method or extract a struct without Authorize(?<hint> \(calling it isn't enough: also give the field Page a type without an Authorize method\))$`
		}
		_, _ = r.Validate[form]()
	},
	func(r *web.Request) {
		type form struct {
			Policed shared.Policed // want `nested struct shared\.Policed embeds shared\.Policy which defines Authorize, and Authorize only runs on the top-level form; call it from the root form's Authorize method or extract a struct without Authorize(?<hint> \(calling it isn't enough: also give the field Policed a type without an Authorize method\))$`
		}
		_, _ = r.Validate[form]()
	},

	// A list is inside the form also where no field names it.
	func(r *web.Request) {
		type form struct {
			validation.Sometimes[[]shared.Guard] `json:"-"` // want `nested struct shared\.Guard defines Authorize, which only runs on the top-level form; call it from the root form's Authorize method or extract a struct without Authorize(?<hint> \(calling it isn't enough: also give the field Sometimes a type without an Authorize method\))$`
		}
		_, _ = r.Validate[form]()
	},

	// The framework doesn't come to these.
	func(r *web.Request) {
		type form struct {
			Desks map[int]shared.Guard
			Extra any
			Guard shared.Guard `json:"-"`
			desk  shared.Desk
		}
		_, _ = r.Validate[form]()
	},
	// Nor to a method that the struct doesn't have.
	func(r *web.Request) {
		type form struct {
			Permitted shared.Permitted
			Plain     struct{ Name string }
			Folder    shared.Folder
		}
		_, _ = r.Validate[form]()
	},
}

// Embedded are the forms that embed a type with an Authorize method.
var Embedded = []func(r *web.Request){
	func(r *web.Request) {
		_, _ = r.Validate[shared.Hiding]() // want `unexported embedded struct shared\.guard on shared\.Hiding defines Authorize, which Laravel cannot invoke; export shared\.guard or call it from shared\.Hiding's own Authorize method`
	},
	func(r *web.Request) {
		_, _ = r.Validate[shared.Pointing]() // want `unexported embedded struct shared\.guard on shared\.Pointing defines Authorize, which Laravel cannot invoke; export shared\.guard or call it from shared\.Pointing's own Authorize method$`
	},
	func(r *web.Request) {
		_, _ = r.Validate[shared.Covering]() // want `unexported embedded struct shared\.guard on shared\.Covering defines Authorize, which Laravel cannot invoke; export shared\.guard or call it from shared\.Covering's own Authorize method`
	},
	// The form has the method too, so the framework reads its signature first.
	func(r *web.Request) {
		_, _ = r.Validate[shared.Opened]() // want `the Authorize method of shared\.Opened has signature func\(\*shared\.Opened\) error, so Laravel would ignore it: declare it as func \(\*shared\.Opened\) Authorize\(\*web\.Request\) error`
	},
	func(r *web.Request) {
		_, _ = r.Validate[shared.Pleading]() // want `the Authorize method of shared\.Pleading has signature func\(\*shared\.Pleading\) error, so Laravel would ignore it: declare it as func \(\*shared\.Pleading\) Authorize\(\*web\.Request\) error`
	},
	func(r *web.Request) {
		_, _ = r.Validate[shared.Shelf]() // want `the Authorize method of shared\.Shelf has signature func\(\*shared\.Shelf\) error, so Laravel would ignore it: declare it as func \(\*shared\.Shelf\) Authorize\(\*web\.Request\) error`
	},
	func(r *web.Request) {
		type inner struct {
			shared.Guard
		}
		type form struct {
			inner // want `unexported embedded struct authorize\.inner on authorize\.form defines Authorize, which Laravel cannot invoke; export authorize\.inner or call it from authorize\.form's own Authorize method$`
		}
		_, _ = r.Validate[form]()
	},
	// The struct has no such method itself, since it embeds two, or since a
	// field hides it.
	func(r *web.Request) {
		type inner struct {
			shared.Guard
			shared.Desk
		}
		type form struct {
			*inner // want `unexported embedded struct authorize\.inner on authorize\.form defines Authorize, which Laravel cannot invoke; export authorize\.inner or call it from authorize\.form's own Authorize method$`
		}
		_, _ = r.Validate[form]()
	},
	func(r *web.Request) {
		type inner struct {
			Authorize bool
			shared.Policy
		}
		type form struct {
			inner // want `unexported embedded struct authorize\.inner on authorize\.form defines Authorize, which Laravel cannot invoke; export authorize\.inner or call it from authorize\.form's own Authorize method$`
		}
		_, _ = r.Validate[form]()
	},
	func(r *web.Request) {
		_, _ = r.Validate[shared.Asking]() // want `unexported embedded interface shared\.policy on shared\.Asking defines Authorize, which Laravel cannot invoke; export shared\.policy or call it from shared\.Asking's own Authorize method$`
	},
	func(r *web.Request) {
		_, _ = r.Validate[shared.Listing]() // want `unexported embedded type shared\.tokens on shared\.Listing defines Authorize, which Laravel cannot invoke; call it from shared\.Listing's own Authorize method(?<hint> \(make that call, since nothing else runs it, and write the field as tokens tokens\))$`
	},
	func(r *web.Request) {
		type form struct {
			shared.BadPolicy // want `the Authorize method of shared\.BadPolicy has signature func\(\) error, so Laravel would ignore it: declare it as Authorize\(\*web\.Request\) error`
		}
		_ = r.ValidateInto(&form{})
	},
	func(r *web.Request) {
		type form struct {
			shared.Tokens // want `embedded non-struct type shared\.Tokens on authorize\.form defines Authorize, which Laravel cannot invoke; embed a struct or call it from authorize\.form's own Authorize method(?<hint> \(make that call, since nothing else runs it, and write the field as Tokens shared\.Tokens\))$`
		}
		_, _ = r.Validate[form]()
	},
	func(r *web.Request) {
		type form struct {
			shared.BadTokens               // want `the Authorize method of authorize\.form has signature func\(\*authorize\.form\) error, so Laravel would ignore it: declare it as func \(\*authorize\.form\) Authorize\(\*web\.Request\) error`
			Policy           shared.Policy `json:"-"`
		}
		_, _ = r.Validate[form]()
	},
	// Another form with the same mistake panics too, and names itself.
	func(r *web.Request) {
		type form struct {
			shared.BadTokens // want `the Authorize method of authorize\.form has signature func\(\*authorize\.form\) error, so Laravel would ignore it: declare it as func \(\*authorize\.form\) Authorize\(\*web\.Request\) error`
			Title            string
		}
		_, _ = r.Validate[form]()
	},
	func(r *web.Request) {
		type form struct {
			shared.Slips // want `the Authorize method of authorize\.form has signature func\(\*authorize\.form\) error, so Laravel would ignore it: declare it as func \(\*authorize\.form\) Authorize\(\*web\.Request\) error`
			Guard        shared.Guard
		}
		_, _ = r.Validate[form]()
	},
	func(r *web.Request) {
		type form struct {
			shared.Ajar // want `the Authorize method of shared\.Ajar has signature func\(\*shared\.Ajar\) error, so Laravel would ignore it: declare it as func \(\*shared\.Ajar\) Authorize\(\*web\.Request\) error`
		}
		_, _ = r.Validate[form]()
	},

	func(r *web.Request) {
		_, _ = r.Validate[shared.Leaning]() // want `unexported embedded type shared\.tokens on shared\.Leaning defines Authorize, which Laravel cannot invoke; call it from shared\.Leaning's own Authorize method$`
	},
	// The method of a struct inside the form can't call it either. This one has none, since it
	// embeds two types that do.
	func(r *web.Request) {
		type keys = shared.Tokens
		type row struct {
			keys // want `unexported embedded type shared\.Tokens on authorize\.row defines Authorize, which Laravel cannot invoke; call it from authorize\.row's own Authorize method$`
			shared.Guard
		}
		type form struct {
			Rows []row
		}
		_, _ = r.Validate[form]()
	},
	func(r *web.Request) {
		type keys = shared.Tokens
		type form struct {
			keys // want `unexported embedded type shared\.Tokens on authorize\.form defines Authorize, which Laravel cannot invoke; call it from authorize\.form's own Authorize method(?<hint> \(make that call, since nothing else runs it, and write the field as keys keys\))$`
		}
		_, _ = r.Validate[form]()
	},

	// Nothing would run the Rules method in a field with a name.
	func(r *web.Request) {
		type form struct {
			shared.Limits // want `embedded non-struct type shared\.Limits on authorize\.form defines Authorize, which Laravel cannot invoke; embed a struct or call it from authorize\.form's own Authorize method$`
		}
		_, _ = r.Validate[form]()
	},

	// The form calls the methods of these itself.
	func(r *web.Request) { _, _ = r.Validate[shared.Menu]() },
	func(r *web.Request) { _, _ = r.Validate[shared.Asked]() },
	func(r *web.Request) { _, _ = r.Validate[shared.Vetted]() },

	// The framework runs these methods.
	func(r *web.Request) {
		type form struct {
			shared.Guard
			shared.Desk
		}
		_, _ = r.Validate[form]()
	},
	func(r *web.Request) {
		type form struct {
			shared.Guard `json:"-"`
			shared.Address
		}
		_, _ = r.Validate[form]()
	},
	func(r *web.Request) {
		type form struct {
			*shared.Desk
			shared.Policy
		}
		_ = r.ValidateInto(&form{&shared.Desk{}, shared.Guard{}})
	},
	func(r *web.Request) {
		type form struct {
			validation.Sometimes[shared.Guard] `json:"-"`
		}
		_, _ = r.Validate[form]()
	},

	// These have no such method.
	func(r *web.Request) {
		type inner struct {
			Name string
			desk shared.Desk
		}
		type form struct{ inner }
		_, _ = r.Validate[form]()
	},
	func(r *web.Request) { _, _ = r.Validate[shared.Cabinet]() },
	func(r *web.Request) {
		type labels []string
		type inner struct{ shared.Labels }
		type form struct {
			shared.Labels
			labels
			inner
		}
		_, _ = r.Validate[form]()
	},
}
