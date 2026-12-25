// Package untagged holds forms with struct tags that the framework doesn't read.
package untagged

import (
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"example.com/app/web/untagged/other"
)

// SignUp is validated without rules.
type SignUp struct {
	Email string `json:"email" validate:"required,email"` // want `^the validate tag of Email checks nothing, since Request\.Validate reads no validate tag: give untagged\.SignUp a Rules method with a rule for Email$`
	Name  string `binding:"required"`                     // want `^the binding tag of Name checks nothing, since Request\.Validate reads no binding tag: give untagged\.SignUp a Rules method with a rule for Name$`
}

// Renamed names its input with the tags of other libraries.
type Renamed struct {
	Role  string `form:"user_role"`           // want `^input fills Role from "Role", not "user_role", since Request\.BindInto reads no form tag: tag it json:"user_role"$`
	Page  int    `query:"p,default=1"`        // want `^input fills Page from "Page", not "p", since Request\.BindInto reads no query tag: tag it json:"p"$`
	Email string `form:"email"`               // want `^input fills Email from "Email", not "email", since Request\.BindInto reads no form tag: tag it json:"email"$`
	IDs   []int  `form:"ids[]"`               // want `^input fills IDs from "IDs", not "ids\[\]", since Request\.BindInto reads no form tag$`
	Taken string `json:",omitempty" form:"a"` // want `^input fills Taken from "Taken", not "a", since Request\.BindInto reads no form tag$`
	Other string `json:"a"`
}

// Queried is read from the query.
type Queried struct {
	Page int `query:"page_number" validate:"min=1"` // want `^the validate tag of Page checks nothing, since Request\.Query reads no validate tag: give untagged\.Queried a Rules method with a rule for Page$` `^input fills Page from "Page", not "page_number", since Request\.Query reads no query tag: tag it json:"page_number"$`
}

// Cases are the calls whose forms have such tags.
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
		form, err := r.Query[Queried]()
		return "", errOr(err, form.Page)
	},
	func(r *web.Request) (string, error) {
		var form struct {
			Email string `json:"email" validate:"required,email"` // want `^the validate tag of Email checks nothing, since Request\.ValidateInto reads no validate tag: give Request\.ValidateInto a rule for Email$`
		}
		err := r.ValidateInto(&form)
		return form.Email, err
	},
	func(r *web.Request) (string, error) {
		form, err := r.ValidateIn[struct {
			Email string `json:"email" validate:"required,email"` // want `^the validate tag of Email checks nothing, since Request\.ValidateIn reads no validate tag$`
		}]("bag")
		return form.Email, err
	},
	// The type is declared elsewhere, so the report is at the call.
	func(r *web.Request) (string, error) {
		form, err := r.Validate[other.SignUp]() // want `^the validate tag of other\.SignUp\.Email checks nothing, since Request\.Validate reads no validate tag: give other\.SignUp a Rules method with a rule for Email$` `^input fills other\.SignUp\.Role from "Role", not "user_role", since Request\.Validate reads no form tag: tag it json:"user_role"$`
		return form.Email + form.Role, err
	},
	func(r *web.Request) (string, error) {
		form, err := r.Validate[other.Plain]() // want `^the validate tag of Email checks nothing, since Request\.Validate reads no validate tag$`
		return form.Email, err
	},
	// A type that is declared in a function has no methods.
	func(r *web.Request) (string, error) {
		type signUp struct {
			Email string `json:"email" validate:"required,email"` // want `^the validate tag of Email checks nothing, since Request\.Validate reads no validate tag: declare signUp outside the function, and give it a Rules method with a rule for Email$`
		}
		form, err := r.Validate[signUp]()
		return form.Email, err
	},
	func(r *web.Request) (string, error) {
		type signUp struct {
			Email string `json:"email" validate:"required,email"` // want `^the validate tag of Email checks nothing, since Request\.ValidateIntoBag reads no validate tag: give Request\.ValidateIntoBag a rule for Email$`
		}
		var form signUp
		err := r.ValidateIntoBag("bag", &form)
		return form.Email, err
	},
	// A type of the package has a method in each call.
	func(r *web.Request) (string, error) {
		var form Filled
		err := r.ValidateInto(&form)
		return form.Email, err
	},
}

// Filled is validated by ValidateInto.
type Filled struct {
	Email string `json:"email" validate:"required,email"` // want `^the validate tag of Email checks nothing, since Request\.ValidateInto reads no validate tag: give untagged\.Filled a Rules method with a rule for Email$`
}

func errOr(err error, _ int) error { return err }

// Ruled has a Rules method, so its tags may be for its documentation.
type Ruled struct {
	Email string `json:"email" validate:"required,email"`
}

// Rules asks for an email.
func (f *Ruled) Rules() validation.Rules {
	return validation.For(f, rule.Field(&f.Email, rule.Required, rule.Email))
}

// Right has tags that name the input as it is filled, and tags that say nothing of input.
type Right struct {
	Email  string `json:"email" form:"email" validate:"-"`
	Name   string `form:"Name" binding:""`
	Skip   string `json:"-" validate:"required"`
	Dash   string `form:"-"`
	Bio    string `json:"bio" validate:"omitempty"`
	Site   string `json:"site" validate:"optional" binding:"omitempty,-"`
	Tags   []Tag  `json:"tags" validate:"omitempty, dive"`
	Empty  string `query:",omitempty"`
	secret string `validate:"required"`
	Money  `validate:"required"`
}

// Tag is an item.
type Tag struct{ Name string }

// Money is embedded.
type Money struct{ Amount int }

// Given is checked by a validator of the application.
type Given struct {
	Email string `json:"email" validate:"required,email"`
}

// Untagged has no tag.
type Untagged struct{ Email string }

var saved Given

func check(*Given) error { return nil }

// Silent are the right programs.
var Silent = []func(r *web.Request) (string, error){
	func(r *web.Request) (string, error) {
		form, err := r.Validate[Ruled]()
		return form.Email, err
	},
	func(r *web.Request) (string, error) {
		form, err := r.Validate[Right]()
		return form.Email + form.secret, err
	},
	// The rules that the call is given are what it checks.
	func(r *web.Request) (string, error) {
		var form struct {
			Email string `validate:"required"`
		}
		err := r.ValidateInto(&form, rule.Field(&form.Email, rule.Required))
		return form.Email, err
	},
	// A call that reads and checks nothing leaves the rules to the program.
	func(r *web.Request) (string, error) {
		var form struct {
			Email string `validate:"required"`
		}
		err := r.BindInto(&form)
		return form.Email, err
	},
	// The form goes to a function of the application.
	func(r *web.Request) (string, error) {
		form, err := r.Validate[Given]()
		if err != nil {
			return "", err
		}
		return form.Email, check(&form)
	},
	func(r *web.Request) (string, error) {
		form, err := r.Validate[Given]()
		saved = form
		return "", err
	},
	func(r *web.Request) (string, error) {
		form, err := r.Validate[Untagged]()
		return form.Email, err
	},
	func(r *web.Request) (string, error) {
		form, err := generic[SignUp](r)
		return form.Email, err
	},
	func(r *web.Request) (string, error) {
		form, err := r.Bind[map[string]any]()
		return "", errOr(err, len(form))
	},
}

func generic[T any](r *web.Request) (T, error) { return r.Validate[T]() }
