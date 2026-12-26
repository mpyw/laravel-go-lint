// Package embed holds the cases of the embedded types whose Rules method the
// framework can't call or reach, and of the structs that read text and have
// one. A case gives one form's type to the framework, given a request without
// input. The oracle runs each and holds its panic to the case's want.
package embed

import (
	"context"

	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"
)

var ctx = context.Background()

// Stamps has a method that the framework can call.
type Stamps struct{ Created string }

// Rules has the right signature.
func (*Stamps) Rules() validation.Rules { return validation.Rules{} }

type stamps struct{ Updated string }

func (*stamps) Rules() validation.Rules { return validation.Rules{} }

type wrapped struct{ *stamps }

type labels []string

func (labels) Rules() validation.Rules { return validation.Rules{} }

// Tags isn't a struct.
type Tags []string

// Rules has the right signature.
func (Tags) Rules() validation.Rules { return validation.Rules{} }

type ruled interface{ Rules() validation.Rules }

// The interfaces that forms embed.
type (
	Ruled interface{ Rules() validation.Rules }
	Lists interface{ Rules() []validation.Rule }
	Takes interface{ Rules(int) validation.Rules }
	Asks  interface {
		Rules(*web.Request) (validation.Rules, error)
	}
)

// Code reads text, and has a method.
type Code struct{ Value string }

// UnmarshalText reads a code.
func (*Code) UnmarshalText([]byte) error { return nil }

// Rules has the right signature.
func (*Code) Rules() validation.Rules { return validation.Rules{} }

// Zip reads text, and embeds a type that has a method.
type Zip struct{ Stamps }

// UnmarshalText reads a zip.
func (*Zip) UnmarshalText([]byte) error { return nil }

// Page is a form whose field has the type that it is given.
type Page[T any] struct{ Item T }

// Plain reads text, and has no method.
type Plain struct{ Value string }

// UnmarshalText reads it.
func (*Plain) UnmarshalText([]byte) error { return nil }

// Looped reads text, and embeds itself.
type Looped struct{ *Looped }

// UnmarshalText reads it.
func (*Looped) UnmarshalText([]byte) error { return nil }

// Held reads text, and embeds two types with a method, so that it has none itself.
type Held struct {
	Ruled
	Stamps
}

// UnmarshalText reads it.
func (*Held) UnmarshalText([]byte) error { return nil }

// A type with a field of the method's name has no method.
type named struct{ Rules int }

// Named is what the hints ask for: each type is in a field with a name, and the form has
// rules of its own.
type Named struct {
	labels labels
	ruled  ruled
	Stamps Stamps `json:"-"`
	Tags   Tags
	Listed *Tags
	Code   Plain
}

// Rules has rules for all fields.
func (n *Named) Rules() validation.Rules { return validation.For(n, rule.Field(&n.Tags, rule.Max(3))) }

type guarded struct{ Name string }

func (*guarded) Rules() validation.Rules { return validation.Rules{} }

func (*guarded) Authorize(*web.Request) error { return nil }

type zip struct{ Value string }

func (*zip) UnmarshalText([]byte) error { return nil }

func (*zip) Rules() validation.Rules { return validation.Rules{} }

type renamed = Stamps

type labeled = Tags

type scopes []string

func (scopes) Rules() validation.Rules { return validation.Rules{} }

func (scopes) Authorize(*web.Request) error { return nil }

// Embeds are the forms whose embedded type the framework refuses.
var Embeds = []func(r *web.Request){
	func(*web.Request) {
		type form struct {
			stamps // want `unexported embedded struct embed\.stamps on embed\.form defines Rules, which Laravel cannot invoke; export embed\.stamps or call it from embed\.form's own Rules method(?<hint> \(calling it isn't enough: Laravel refuses the unexported embed\))$`
		}
		_, _ = validation.Validate(ctx, &form{})
	},
	func(r *web.Request) {
		type form struct {
			*wrapped // want `unexported embedded struct embed\.wrapped on embed\.form defines Rules, which Laravel cannot invoke; export embed\.wrapped or call it from embed\.form's own Rules method(?<hint> \(calling it isn't enough: Laravel refuses the unexported embed\))$`
			Name     string
		}
		_, _ = r.Validate[form]()
	},
	func(*web.Request) {
		type form struct {
			ruled // want `unexported embedded interface embed\.ruled on embed\.form defines Rules, which Laravel cannot invoke; export embed\.ruled or define Rules on embed\.form(?<hint> \(defining it isn't enough: also write the field as ruled ruled\))$`
		}
		_, _ = validation.Validate(ctx, &form{})
	},
	func(*web.Request) {
		type form struct {
			labels // want `unexported embedded type embed\.labels on embed\.form defines Rules, which Laravel cannot invoke; define Rules on embed\.form instead(?<hint> \(defining it isn't enough: also write the field as labels labels\))$`
		}
		_, _ = validation.Validate(ctx, &form{})
	},
	func(*web.Request) {
		type form struct {
			Stamps `json:"-"` // want `embedded struct embed\.Stamps on embed\.form is tagged json:"-" and defines Rules, so Laravel would ignore its rules; remove the json:"-" tag or define Rules on embed\.form(?<hint> \(defining it isn't enough: also write the field as Stamps Stamps, with its tag\))$`
		}
		_, _ = validation.Validate(ctx, &form{})
	},
	func(r *web.Request) {
		type form struct {
			Tags // want `embedded non-struct type embed\.Tags on embed\.form defines Rules, which Laravel cannot invoke; embed a struct or define Rules on embed\.form(?<hint> \(defining it isn't enough: also write the field as Tags Tags\))$`
		}
		_, _ = r.Validate[form]()
	},
	func(*web.Request) {
		type form struct {
			Lists // want `the Rules method of embed\.Lists returns \[\]validation\.Rule, so Laravel would ignore it: declare it as Rules\(\) validation\.Rules`
		}
		_, _ = validation.Validate(ctx, &form{})
	},
	func(*web.Request) {
		type form struct {
			Takes // want `the Rules method of embed\.Takes has signature func\(int\) validation\.Rules, which cannot be called here: declare it as Rules\(\) validation\.Rules or validate through web\.Request when using Rules\(\*web\.Request\) \(validation\.Rules, error\)`
		}
		_, _ = validation.Validate(ctx, &form{})
	},
	func(*web.Request) {
		type form struct {
			Asks // want `the Rules method of embed\.Asks has signature func\(\*web\.Request\) \(validation\.Rules, error\), which cannot be called here: declare it as Rules\(\) validation\.Rules or validate through web\.Request when using Rules\(\*web\.Request\) \(validation\.Rules, error\)`
		}
		_, _ = validation.Validate(ctx, &form{})
	},
	func(*web.Request) {
		type form struct {
			Code Code // want `nested struct embed\.Code implements encoding\.TextUnmarshaler and defines Rules; TextUnmarshaler types bind as scalar text, so validate the enclosing field instead(?<hint> \(also give the field Code a type without a Rules method\))$`
		}
		_, _ = validation.Validate(ctx, &form{})
	},
	func(r *web.Request) {
		type form struct {
			Zips []*Zip // want `nested struct embed\.Zip implements encoding\.TextUnmarshaler and defines Rules; TextUnmarshaler types bind as scalar text, so validate the enclosing field instead$`
		}
		_, _ = r.Validate[form]()
	},

	func(*web.Request) {
		type form struct {
			Held Held // want `nested struct embed\.Held implements encoding\.TextUnmarshaler and defines Rules; TextUnmarshaler types bind as scalar text, so validate the enclosing field instead(?<hint> \(also give the field Held a type without a Rules method\))$`
		}
		_, _ = validation.Validate(ctx, &form{})
	},

	// Another type is around the struct in the field, or the call gives the struct, so there
	// is no field whose type the hint could name.
	func(r *web.Request) {
		_, _ = r.Validate[Page[Code]]() // want `nested struct embed\.Code implements encoding\.TextUnmarshaler and defines Rules; TextUnmarshaler types bind as scalar text, so validate the enclosing field instead$`
	},
	func(*web.Request) {
		type form struct {
			List Page[Code] // want `nested struct embed\.Code implements encoding\.TextUnmarshaler and defines Rules; TextUnmarshaler types bind as scalar text, so validate the enclosing field instead$`
		}
		_, _ = validation.Validate(ctx, &form{})
	},
	func(*web.Request) {
		type form struct {
			Ref *Code // want `nested struct embed\.Code implements encoding\.TextUnmarshaler and defines Rules; TextUnmarshaler types bind as scalar text, so validate the enclosing field instead(?<hint> \(also give the field Ref a type without a Rules method\))$`
		}
		_, _ = validation.Validate(ctx, &form{})
	},

	// The exported type would be refused too, or is exported already. The type of the last
	// but one would lose its Authorize method in a field with a name, so it has no hint.
	func(*web.Request) {
		type form struct {
			stamps `json:"-"` // want `unexported embedded struct embed\.stamps on embed\.form defines Rules, which Laravel cannot invoke; export embed\.stamps or call it from embed\.form's own Rules method(?<hint> \(calling it isn't enough: Laravel refuses the unexported embed\))$`
		}
		_, _ = validation.Validate(ctx, &form{})
	},
	func(*web.Request) {
		type form struct {
			guarded // want `unexported embedded struct embed\.guarded on embed\.form defines Rules, which Laravel cannot invoke; export embed\.guarded or call it from embed\.form's own Rules method(?<hint> \(calling it isn't enough: Laravel refuses the unexported embed\))$`
		}
		_, _ = validation.Validate(ctx, &form{})
	},
	func(*web.Request) {
		type form struct {
			zip // want `unexported embedded struct embed\.zip on embed\.form defines Rules, which Laravel cannot invoke; export embed\.zip or call it from embed\.form's own Rules method(?<hint> \(calling it isn't enough: Laravel refuses the unexported embed\))$`
		}
		_, _ = validation.Validate(ctx, &form{})
	},
	func(*web.Request) {
		type form struct {
			renamed // want `unexported embedded struct embed\.Stamps on embed\.form defines Rules, which Laravel cannot invoke; export embed\.Stamps or call it from embed\.form's own Rules method(?<hint> \(calling it isn't enough: Laravel refuses the unexported embed\))$`
		}
		_, _ = validation.Validate(ctx, &form{})
	},
	func(*web.Request) {
		type form struct {
			scopes // want `unexported embedded type embed\.scopes on embed\.form defines Rules, which Laravel cannot invoke; define Rules on embed\.form instead$`
		}
		_, _ = validation.Validate(ctx, &form{})
	},
	func(*web.Request) {
		type form struct {
			labeled `db:"tags"` // want `unexported embedded type embed\.Tags on embed\.form defines Rules, which Laravel cannot invoke; define Rules on embed\.form instead(?<hint> \(defining it isn't enough: also write the field as labeled labeled, with its tag\))$`
		}
		_, _ = validation.Validate(ctx, &form{})
	},

	// The framework calls the method, or finds none.
	func(r *web.Request) { _, _ = r.Validate[Named]() },
	func(*web.Request) { _, _ = validation.Validate(ctx, &Named{}) },
	func(r *web.Request) {
		type form struct {
			*Stamps
			Name string
		}
		_, _ = r.Validate[form]()
	},
	func(r *web.Request) {
		type form struct{ Asks }
		_, _ = r.Bind[form]()
	},
	func(*web.Request) {
		type form struct {
			Stamps
			Plain Plain
			named
		}
		_, _ = validation.Validate(ctx, &form{})
	},
	func(*web.Request) {
		type form struct{ Looped Looped }
		_, _ = validation.Validate(ctx, &form{})
	},
	// The form itself reads text, and is walked as a struct.
	func(*web.Request) { _, _ = validation.Validate(ctx, &Code{}) },
}

// Unsure are forms that the analyzer leaves alone, as it does every embedded
// interface whose method the framework can call. The framework panics on a nil
// one in other words, later.
var Unsure = []func(r *web.Request){
	func(*web.Request) {
		type form struct{ Ruled }
		_, _ = validation.Validate(ctx, &form{})
	},
}
