// Package fixed has the forms of package untagged as the reports say to write them.
package fixed

import (
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"
)

// SignUp has the rules of its tags.
type SignUp struct {
	Email string `json:"email"`
}

// Rules asks for an email.
func (f *SignUp) Rules() validation.Rules {
	return validation.For(f, rule.Field(&f.Email, rule.Required, rule.Email))
}

// Renamed names its input in json tags.
type Renamed struct {
	Role  string `json:"user_role"`
	Email string `json:"email"`
}

// Cases follow the first two reports of untagged.Cases.
var Cases = []func(r *web.Request) (string, error){
	func(r *web.Request) (string, error) {
		form, err := r.Validate[SignUp]()
		return form.Email, err
	},
	func(r *web.Request) (string, error) {
		var form Renamed
		err := r.BindInto(&form)
		return form.Role + form.Email, err
	},
	func(r *web.Request) (string, error) {
		var form struct {
			Email string `json:"email"`
		}
		err := r.ValidateInto(&form, rule.Field(&form.Email, rule.Required, rule.Email))
		return form.Email, err
	},
	// The type was declared in the function.
	func(r *web.Request) (string, error) {
		type signUp struct {
			Email string `json:"email"`
		}
		var form signUp
		err := r.ValidateIntoBag("bag", &form, rule.Field(&form.Email, rule.Required, rule.Email))
		return form.Email, err
	},
}
