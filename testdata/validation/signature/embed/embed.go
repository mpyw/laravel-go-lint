// Package embed holds the cases of the embedded types whose Rules method the
// framework can't call or reach, and of the structs that read text and have
// one. A case gives one form's type to the framework, given a request without
// input. The oracle runs each and holds its panic to the case's want.
package embed

import (
	"context"

	"go.laravel.com/validation"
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

// Embeds are the forms whose embedded type the framework refuses.
var Embeds = []func(r *web.Request){
	func(*web.Request) {
		type form struct {
			stamps // want `unexported embedded struct embed\.stamps on embed\.form defines Rules, which Laravel cannot invoke; export embed\.stamps or call it from embed\.form's own Rules method`
		}
		_, _ = validation.Validate(ctx, &form{})
	},
	func(r *web.Request) {
		type form struct {
			*wrapped // want `unexported embedded struct embed\.wrapped on embed\.form defines Rules, which Laravel cannot invoke; export embed\.wrapped or call it from embed\.form's own Rules method`
			Name     string
		}
		_, _ = r.Validate[form]()
	},
	func(*web.Request) {
		type form struct {
			ruled // want `unexported embedded interface embed\.ruled on embed\.form defines Rules, which Laravel cannot invoke; export embed\.ruled or define Rules on embed\.form`
		}
		_, _ = validation.Validate(ctx, &form{})
	},
	func(*web.Request) {
		type form struct {
			labels // want `unexported embedded type embed\.labels on embed\.form defines Rules, which Laravel cannot invoke; define Rules on embed\.form instead`
		}
		_, _ = validation.Validate(ctx, &form{})
	},
	func(*web.Request) {
		type form struct {
			Stamps `json:"-"` // want `embedded struct embed\.Stamps on embed\.form is tagged json:"-" and defines Rules, so Laravel would ignore its rules; remove the json:"-" tag or define Rules on embed\.form`
		}
		_, _ = validation.Validate(ctx, &form{})
	},
	func(r *web.Request) {
		type form struct {
			Tags // want `embedded non-struct type embed\.Tags on embed\.form defines Rules, which Laravel cannot invoke; embed a struct or define Rules on embed\.form`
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
			Code Code // want `nested struct embed\.Code implements encoding\.TextUnmarshaler and defines Rules; TextUnmarshaler types bind as scalar text, so validate the enclosing field instead`
		}
		_, _ = validation.Validate(ctx, &form{})
	},
	func(r *web.Request) {
		type form struct {
			Zips []*Zip // want `nested struct embed\.Zip implements encoding\.TextUnmarshaler and defines Rules; TextUnmarshaler types bind as scalar text, so validate the enclosing field instead`
		}
		_, _ = r.Validate[form]()
	},

	func(*web.Request) {
		type form struct {
			Held Held // want `nested struct embed\.Held implements encoding\.TextUnmarshaler and defines Rules; TextUnmarshaler types bind as scalar text, so validate the enclosing field instead`
		}
		_, _ = validation.Validate(ctx, &form{})
	},

	// The framework calls the method, or finds none.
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
