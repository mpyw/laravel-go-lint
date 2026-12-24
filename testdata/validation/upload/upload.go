// Package upload holds the cases of the rules that check an upload, such as
// rule.Image, on a field that holds a list, which they fail for every value. The
// framework says that the field must be an image, not that the rule is on the
// wrong value, so the wants are in our words. The oracle gives each case a
// request with images: a rule with a want must fail all the same, and one
// without must pass, but fail when the uploads are no images.
package upload

import (
	"errors"

	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	. "go.laravel.com/validation/rule"
	"go.laravel.com/web"
)

// A Case validates a form with a rule on one field.
type Case = func(r *web.Request) (validation.Errors, error)

// yes is a condition that the analyzer can't read.
var yes = true

// album is a list of uploads that isn't []*web.Upload itself. A request can't
// give it a list, only an upload at an index that isn't the first.
type album []*web.Upload

// photo is another name of *web.Upload.
type photo = *web.Upload

type set struct {
	Photos []*web.Upload `json:"photos"`
}

type post struct {
	Photos []*web.Upload          `json:"photos"`
	Docs   map[string]*web.Upload `json:"docs"`
	Rooms  map[string][]photo     `json:"rooms"`
	Slots  [2]*web.Upload         `json:"slots"`
	Tags   []string               `json:"tags"`
	Avatar *web.Upload            `json:"avatar"`
}

type late struct {
	Photos validation.Sometimes[[]photo] `json:"photos"`
}

type named struct {
	Slots album `json:"slots"`
}

// shelf has as many of anything as it has slots.
type shelf[T any] struct {
	Slots [2]T `json:"slots"`
}

type loose struct {
	Photos any `json:"photos"`
	Avatar any `json:"avatar"`
}

type wrapped struct {
	List    *[]*web.Upload
	Scores  map[int]*web.Upload
	Raw     []byte
	Numbers []*int
	Files   []web.Upload
	Pairs   [][2]*web.Upload
	Names   [2]string
}

// sent returns the errors that a request's input has.
func sent(err error) (validation.Errors, error) {
	var input *web.InputError
	if errors.As(err, &input) {
		return input.Fields, nil
	}

	return nil, err
}

// Rules are the rules, and the ways to write one.
var Rules = []Case{
	func(r *web.Request) (validation.Errors, error) {
		var f post
		return sent(r.ValidateInto(&f, rule.Field(&f.Photos, rule.File))) // want `rule\.File on upload\.post\.photos fails for every value: it checks one upload, not \[\]\*web\.Upload; use rule\.Each to check each element$`
	},
	func(r *web.Request) (validation.Errors, error) {
		var f post
		return sent(r.ValidateInto(&f, rule.Field(&f.Photos, rule.Image))) // want `rule\.Image on upload\.post\.photos fails for every value: it checks one upload, not \[\]\*web\.Upload; use rule\.Each to check each element$`
	},
	func(r *web.Request) (validation.Errors, error) {
		var f post
		return sent(r.ValidateInto(&f, rule.Field(&f.Photos, rule.Mimes("png")))) // want `rule\.Mimes on upload\.post\.photos fails for every value: it checks one upload, not \[\]\*web\.Upload; use rule\.Each to check each element$`
	},
	func(r *web.Request) (validation.Errors, error) {
		var f post
		return sent(r.ValidateInto(&f, rule.Field(&f.Photos, rule.Extensions("png")))) // want `rule\.Extensions on upload\.post\.photos fails for every value: it checks one upload, not \[\]\*web\.Upload; use rule\.Each to check each element$`
	},
	func(r *web.Request) (validation.Errors, error) {
		var f post
		return sent(r.ValidateInto(&f, rule.Field(&f.Photos, Image))) // want `rule\.Image on upload\.post\.photos fails for every value: it checks one upload, not \[\]\*web\.Upload; use rule\.Each to check each element$`
	},
	func(r *web.Request) (validation.Errors, error) {
		var f post
		return sent(r.ValidateInto(&f, rule.Field(&f.Photos, rule.Image.Message("Wrong.")))) // want `rule\.Image on upload\.post\.photos fails for every value: it checks one upload, not \[\]\*web\.Upload; use rule\.Each to check each element$`
	},
	func(r *web.Request) (validation.Errors, error) {
		var f post
		return sent(r.ValidateInto(&f, rule.Field(&f.Photos, rule.Mimes("png").Message("Wrong.")))) // want `rule\.Mimes on upload\.post\.photos fails for every value: it checks one upload, not \[\]\*web\.Upload; use rule\.Each to check each element$`
	},
	func(r *web.Request) (validation.Errors, error) {
		var f post
		return sent(r.ValidateInto(&f, rule.Field(&f.Photos, rule.Message(rule.Image, "Wrong.")))) // want `rule\.Image on upload\.post\.photos fails for every value: it checks one upload, not \[\]\*web\.Upload; use rule\.Each to check each element$`
	},
	func(r *web.Request) (validation.Errors, error) {
		var f post
		return sent(r.ValidateInto(&f, rule.Field(&f.Photos, rule.When(yes, rule.Image)))) // want `rule\.Image on upload\.post\.photos fails for every value: it checks one upload, not \[\]\*web\.Upload; use rule\.Each to check each element$`
	},
	func(r *web.Request) (validation.Errors, error) {
		var f post
		return sent(r.ValidateInto(&f, rule.Field(&f.Photos, rule.Required, rule.Max(2), rule.Image))) // want `rule\.Image on upload\.post\.photos fails for every value: it checks one upload, not \[\]\*web\.Upload; use rule\.Each to check each element$`
	},
	func(r *web.Request) (validation.Errors, error) {
		var f post
		return sent(r.ValidateInto(&f, rule.Field(&f.Avatar, rule.Image)))
	},
	func(r *web.Request) (validation.Errors, error) {
		var f post
		return sent(r.ValidateInto(&f, rule.Field(&f.Avatar, rule.Mimes("png"))))
	},
	func(r *web.Request) (validation.Errors, error) {
		var f post
		return sent(r.ValidateInto(&f, rule.Field(&f.Avatar, rule.Extensions("png"))))
	},
	// rule.Max counts the uploads of a list, and measures one of them.
	func(r *web.Request) (validation.Errors, error) {
		var f post
		return sent(r.ValidateInto(&f, rule.Field(&f.Photos, rule.Max(2), rule.Each(rule.Image, rule.Max(1)))))
	},
}

// Fields are the fields that a rule is given to.
var Fields = []Case{
	func(r *web.Request) (validation.Errors, error) {
		var f set
		return sent(r.ValidateInto(&f, rule.Field(&f.Photos, rule.Image))) // want `rule\.Image on upload\.set\.photos fails for every value: it checks one upload, not \[\]\*web\.Upload; use rule\.Each to check each element$`
	},
	func(r *web.Request) (validation.Errors, error) {
		var f late
		return sent(r.ValidateInto(&f, rule.Field(&f.Photos, rule.Image))) // want `rule\.Image on upload\.late\.photos fails for every value: it checks one upload, not validation\.Sometimes\[\[\]\*go\.laravel\.com/web\.Upload\]; use rule\.Each to check each element$`
	},
	func(r *web.Request) (validation.Errors, error) {
		var f post
		return sent(r.ValidateInto(&f, rule.Field(&f.Docs, rule.Image))) // want `rule\.Image on upload\.post\.docs fails for every value: it checks one upload, not map\[string\]\*web\.Upload; use rule\.Each to check each element$`
	},
	// The fix isn't named: a request gives an array or a named list no list of
	// uploads, and the elements of rooms are lists.
	func(r *web.Request) (validation.Errors, error) {
		var f post
		return sent(r.ValidateInto(&f, rule.Field(&f.Slots, rule.Image))) // want `rule\.Image on upload\.post\.slots fails for every value, since it checks one upload, not \[2\]\*web\.Upload: declare the field as \[\]\*web\.Upload, and put the rule in a rule\.Each, beside a rule\.Max\(2\)$`
	},
	func(r *web.Request) (validation.Errors, error) {
		var f named
		return sent(r.ValidateInto(&f, rule.Field(&f.Slots, rule.Image))) // want `rule\.Image on upload\.named\.slots fails for every value, since it checks one upload, not upload\.album: declare the field as \[\]\*web\.Upload, and put the rule in a rule\.Each$`
	},
	func(r *web.Request) (validation.Errors, error) {
		var f shelf[*web.Upload]
		return sent(r.ValidateInto(&f, rule.Field(&f.Slots, rule.Image))) // want `rule\.Image on upload\.shelf\[\*go\.laravel\.com/web\.Upload\]\.slots fails for every value: it checks one upload, not \[2\]\*web\.Upload$`
	},
	func(r *web.Request) (validation.Errors, error) {
		var f post
		return sent(r.ValidateInto(&f, rule.Field(&f.Rooms, rule.Image))) // want `rule\.Image on upload\.post\.rooms fails for every value: it checks one upload, not map\[string\]\[\]\*web\.Upload$`
	},
	func(r *web.Request) (validation.Errors, error) {
		var f post
		return sent(r.ValidateInto(&f, rule.Field(&f.Rooms, rule.Each(rule.Image)))) // want `rule\.Image on upload\.post\.rooms\.\* fails for every value: it checks one upload, not \[\]\*web\.Upload$`
	},
	func(r *web.Request) (validation.Errors, error) {
		var f post
		return sent(r.ValidateInto(&f, rule.Field(&f.Tags, rule.Image))) // want `rule\.Image on upload\.post\.tags fails for every value: it checks one upload, not \[\]string$`
	},
	// A field of an interface has one upload, or a list.
	func(r *web.Request) (validation.Errors, error) {
		var f loose
		return sent(r.ValidateInto(&f, rule.Field(&f.Avatar, rule.Image)))
	},
}

// Elements are fields whose uploads the rule checks.
var Elements = []Case{
	func(r *web.Request) (validation.Errors, error) {
		var f post
		return sent(r.ValidateInto(&f, rule.Field(&f.Photos, rule.Each(rule.Image))))
	},
	func(r *web.Request) (validation.Errors, error) {
		var f post
		return sent(r.ValidateInto(&f, rule.Field(&f.Photos, rule.Each(rule.Mimes("png")))))
	},
	func(r *web.Request) (validation.Errors, error) {
		var f post
		return sent(r.ValidateInto(&f, rule.Field(&f.Photos, rule.Each(rule.Extensions("png")))))
	},
	func(r *web.Request) (validation.Errors, error) {
		var f late
		return sent(r.ValidateInto(&f, rule.Field(&f.Photos, rule.Each(rule.Image))))
	},
	func(r *web.Request) (validation.Errors, error) {
		var f post
		return sent(r.ValidateInto(&f, rule.Field(&f.Docs, rule.Each(rule.Image))))
	},
	func(r *web.Request) (validation.Errors, error) {
		var f post
		return sent(r.ValidateInto(&f, rule.Field(&f.Slots, rule.Each(rule.Image))))
	},
	func(r *web.Request) (validation.Errors, error) {
		var f named
		return sent(r.ValidateInto(&f, rule.Field(&f.Slots, rule.Each(rule.Image))))
	},
	func(r *web.Request) (validation.Errors, error) {
		var f post
		return sent(r.ValidateInto(&f, rule.Field(&f.Rooms, rule.Each(rule.Each(rule.Image)))))
	},
	func(r *web.Request) (validation.Errors, error) {
		var f loose
		return sent(r.ValidateInto(&f, rule.Field(&f.Photos, rule.Each(rule.Image))))
	},
}

// Direct are forms without uploads: those that validation.Validate is given, whose
// *web.Upload is no validation.File, and those of a query string. There rule.Each
// is no fix.
var Direct = []Case{
	func(r *web.Request) (validation.Errors, error) {
		f := post{Photos: []*web.Upload{{}}}
		return validation.Validate(r.Context(), &f, rule.Field(&f.Photos, rule.Image)) // want `rule\.Image on upload\.post\.photos fails for every value: it checks one upload, not \[\]\*web\.Upload$`
	},
	func(r *web.Request) (validation.Errors, error) {
		f := post{Photos: []*web.Upload{}}
		return validation.Validate(r.Context(), &f, rule.Field(&f.Photos, rule.Image)) // want `rule\.Image on upload\.post\.photos fails for every value: it checks one upload, not \[\]\*web\.Upload$`
	},
	func(r *web.Request) (validation.Errors, error) {
		var f post
		return validation.Validate(r.Context(), &f, rule.Field(&f.Slots, rule.Image)) // want `rule\.Image on upload\.post\.slots fails for every value: it checks one upload, not \[2\]\*web\.Upload$`
	},
	func(r *web.Request) (validation.Errors, error) {
		f := wrapped{List: &[]*web.Upload{{}}}
		return validation.Validate(r.Context(), &f, rule.Field(&f.List, rule.Image)) // want `rule\.Image on upload\.wrapped\.List fails for every value: it checks one upload, not \*\[\]\*web\.Upload$`
	},
	func(r *web.Request) (validation.Errors, error) {
		f := wrapped{Scores: map[int]*web.Upload{1: {}}}
		return validation.Validate(r.Context(), &f, rule.Field(&f.Scores, rule.Image)) // want `rule\.Image on upload\.wrapped\.Scores fails for every value: it checks one upload, not map\[int\]\*web\.Upload$`
	},
	func(r *web.Request) (validation.Errors, error) {
		f := wrapped{Raw: []byte("a")}
		return validation.Validate(r.Context(), &f, rule.Field(&f.Raw, rule.File)) // want `rule\.File on upload\.wrapped\.Raw fails for every value: it checks one upload, not \[\]uint8$`
	},
}

// forms gives its fields rules that no case runs, since validation.For only
// builds them. The fix isn't named for a type that a request can't give uploads.
func forms() {
	var f wrapped
	_ = validation.For(&f,
		rule.Field(&f.List, rule.Image),             // want `rule\.Image on upload\.wrapped\.List fails for every value: it checks one upload, not \*\[\]\*web\.Upload$`
		rule.Field(&f.Scores, rule.Image),           // want `rule\.Image on upload\.wrapped\.Scores fails for every value: it checks one upload, not map\[int\]\*web\.Upload$`
		rule.Field(&f.Numbers, rule.Image),          // want `rule\.Image on upload\.wrapped\.Numbers fails for every value: it checks one upload, not \[\]\*int$`
		rule.Field(&f.Names, rule.Image),            // want `rule\.Image on upload\.wrapped\.Names fails for every value: it checks one upload, not \[2\]string$`
		rule.Field(&f.Pairs, rule.Each(rule.Image)), // want `rule\.Image on upload\.wrapped\.Pairs\.\* fails for every value: it checks one upload, not \[2\]\*web\.Upload$`
		rule.Field(&f.Files, rule.Image),            // want `rule\.Image on upload\.wrapped\.Files fails for every value: it checks one upload, not \[\]web\.Upload$`
	)
}

// queried is a form of a query string.
func queried(r *web.Request) error {
	var f post

	return r.QueryInto(&f, rule.Field(&f.Photos, rule.Image)) // want `rule\.Image on upload\.post\.photos fails for every value: it checks one upload, not \[\]\*web\.Upload$`
}
