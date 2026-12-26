// Package untext holds the cases of the rules that read text, or a list or a
// map, on a field that never holds one, which they fail for every value. The
// framework says that the field must be an email address, or that it must
// contain a value, not that the rule can't work, so the wants are in our words.
// The oracle gives each case a request with a fitting value in every field: a
// rule with a want must fail all the same, and one without must pass.
package untext

import (
	"errors"
	"math/big"
	"time"

	"go.laravel.com/date"
	"go.laravel.com/numeric"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	. "go.laravel.com/validation/rule"
	"go.laravel.com/web"
)

// A Case validates a form with a rule on one field.
type Case = func(r *web.Request) (validation.Errors, error)

type secret string

type password = string

type hidden = secret

// guarded keeps itself out of the logs, which a string doesn't.
type guarded string

func (guarded) String() string { return "***" }

// wiped has a method of its pointer.
type wiped string

func (w *wiped) wipe() { *w = "" }

type email string

type slug struct{ Text string }

// UnmarshalText reads a slug.
func (s *slug) UnmarshalText(text []byte) error {
	s.Text = string(text)

	return nil
}

type address struct {
	City string `json:"city"`
}

type post struct {
	Title   string                       `json:"title"`
	Mail    email                        `json:"mail"`
	Secret  secret                       `json:"secret"`
	Plain   password                     `json:"plain"`
	Opt     *secret                      `json:"opt"`
	Maybe   validation.Sometimes[string] `json:"maybe"`
	Age     int                          `json:"age"`
	Pin     uint                         `json:"pin"`
	Big     big.Int                      `json:"big"`
	Amount  numeric.Decimal              `json:"amount"`
	Active  bool                         `json:"active"`
	At      time.Time                    `json:"at"`
	Due     date.Date                    `json:"due"`
	Slug    slug                         `json:"slug"`
	Tags    []string                     `json:"tags"`
	Numbers []int                        `json:"numbers"`
	Meta    map[string]string            `json:"meta"`
	Address address                      `json:"address"`
	Extra   any                          `json:"extra"`
	Photo   *web.Upload                  `json:"photo"`
	Words   []secret                     `json:"words"`
	Late    validation.Sometimes[*int]   `json:"late"`
	Hidden  hidden                       `json:"hidden"`
	Guarded guarded                      `json:"guarded"`
	Wiped   wiped                        `json:"wiped"`
	Some    validation.Sometimes[secret] `json:"some"`
}

// made returns a form with a value in every field that fits its type.
func made() post {
	word, one := secret("abcdefgh"), 1

	return post{
		Title: "abc", Mail: "a@b.com", Secret: word, Plain: "abcdefgh", Opt: &word,
		Maybe: validation.Sometimes[string]{Value: "abc", Present: true}, Age: 42, Pin: 123, Big: *big.NewInt(5),
		Amount: numeric.MustParse("1.5"), Active: true, At: time.Now(), Due: date.Date{Year: 2026, Month: 1, Day: 2},
		Slug: slug{"a"}, Tags: []string{"a@b.com"}, Numbers: []int{1}, Meta: map[string]string{"a": "x"},
		Address: address{City: "x"}, Extra: "x@y.co", Late: validation.Sometimes[*int]{Value: &one, Present: true},
		Hidden: word, Guarded: "abcdefgh", Wiped: "abcdefgh", Some: validation.Sometimes[secret]{Value: word, Present: true},
	}
}

// Text are the rules that read text, on a field that never holds it.
var Text = []Case{
	// Each rule that reads a string only.
	func(r *web.Request) (validation.Errors, error) {
		f := made()
		return validation.Validate(r.Context(), &f,
			rule.Field(&f.Age, rule.Email)) // want `^rule\.Email on untext\.post\.age fails for every value, since it checks text, not int$`
	},
	func(r *web.Request) (validation.Errors, error) {
		f := made()
		return validation.Validate(r.Context(), &f,
			rule.Field(&f.Active, rule.String)) // want `^rule\.String on untext\.post\.active fails for every value, since it checks text, not bool$`
	},
	func(r *web.Request) (validation.Errors, error) {
		f := made()
		return validation.Validate(r.Context(), &f,
			rule.Field(&f.Pin, ASCII)) // want `^rule\.ASCII on untext\.post\.pin fails for every value, since it checks text, not uint$`
	},
	func(r *web.Request) (validation.Errors, error) {
		f := made()
		return validation.Validate(r.Context(), &f,
			rule.Field(&f.Age, rule.Lowercase)) // want `^rule\.Lowercase on untext\.post\.age fails for every value, since it checks text, not int$`
	},
	func(r *web.Request) (validation.Errors, error) {
		f := made()
		return validation.Validate(r.Context(), &f,
			rule.Field(&f.Amount, rule.Uppercase)) // want `^rule\.Uppercase on untext\.post\.amount fails for every value, since it checks text, not numeric\.Decimal$`
	},
	func(r *web.Request) (validation.Errors, error) {
		f := made()
		return validation.Validate(r.Context(), &f,
			rule.Field(&f.Slug, rule.URL)) // want `^rule\.URL on untext\.post\.slug fails for every value, since it checks text, not untext\.slug$`
	},
	func(r *web.Request) (validation.Errors, error) {
		f := made()
		return validation.Validate(r.Context(), &f,
			rule.Field(&f.At, rule.URLSchemes("https"))) // want `^rule\.URLSchemes on untext\.post\.at fails for every value, since it checks text, not time\.Time$`
	},
	func(r *web.Request) (validation.Errors, error) {
		f := made()
		return validation.Validate(r.Context(), &f,
			rule.Field(&f.Tags, rule.Base64)) // want `^rule\.Base64 on untext\.post\.tags fails for every value, since it checks text, not \[\]string: put it in rule\.Each$`
	},
	func(r *web.Request) (validation.Errors, error) {
		f := made()
		return validation.Validate(r.Context(), &f,
			rule.Field(&f.Age, rule.Timezone)) // want `^rule\.Timezone on untext\.post\.age fails for every value, since it checks text, not int$`
	},
	// Each rule that reads a number too.
	func(r *web.Request) (validation.Errors, error) {
		f := made()
		return validation.Validate(r.Context(), &f,
			rule.Field(&f.Active, rule.Alpha)) // want `^rule\.Alpha on untext\.post\.active fails for every value, since it checks text or a number, not bool$`
	},
	func(r *web.Request) (validation.Errors, error) {
		f := made()
		return validation.Validate(r.Context(), &f,
			rule.Field(&f.Due, rule.AlphaNum)) // want `^rule\.AlphaNum on untext\.post\.due fails for every value, since it checks text or a number, not date\.Date$`
	},
	func(r *web.Request) (validation.Errors, error) {
		f := made()
		return validation.Validate(r.Context(), &f,
			rule.Field(&f.Meta, rule.AlphaDash)) // want `^rule\.AlphaDash on untext\.post\.meta fails for every value, since it checks text or a number, not map\[string\]string: put it in rule\.Each$`
	},
	func(r *web.Request) (validation.Errors, error) {
		f := made()
		return validation.Validate(r.Context(), &f,
			rule.Field(&f.Active, rule.ULID)) // want `^rule\.ULID on untext\.post\.active fails for every value`
	},
	func(r *web.Request) (validation.Errors, error) {
		f := made()
		return validation.Validate(r.Context(), &f,
			rule.Field(&f.Active, rule.HexColor)) // want `^rule\.HexColor on untext\.post\.active fails for every value`
	},
	func(r *web.Request) (validation.Errors, error) {
		f := made()
		return validation.Validate(r.Context(), &f,
			rule.Field(&f.Numbers, rule.StartsWith("1"))) // want `^rule\.StartsWith on untext\.post\.numbers fails for every value, since it checks text or a number, not \[\]int: put it in rule\.Each$`
	},
	func(r *web.Request) (validation.Errors, error) {
		f := made()
		return validation.Validate(r.Context(), &f,
			rule.Field(&f.Active, rule.EndsWith("e"))) // want `^rule\.EndsWith on untext\.post\.active fails for every value`
	},
	func(r *web.Request) (validation.Errors, error) {
		f := made()
		return validation.Validate(r.Context(), &f,
			rule.Field(&f.Active, rule.DoesntStartWith("a"))) // want `^rule\.DoesntStartWith on untext\.post\.active fails for every value`
	},
	func(r *web.Request) (validation.Errors, error) {
		f := made()
		return validation.Validate(r.Context(), &f,
			rule.Field(&f.Active, rule.DoesntEndWith("a"))) // want `^rule\.DoesntEndWith on untext\.post\.active fails for every value`
	},
	func(r *web.Request) (validation.Errors, error) {
		f := made()
		return validation.Validate(r.Context(), &f,
			rule.Field(&f.Active, rule.Digits(1))) // want `^rule\.Digits on untext\.post\.active fails for every value`
	},
	func(r *web.Request) (validation.Errors, error) {
		f := made()
		return validation.Validate(r.Context(), &f,
			rule.Field(&f.Active, rule.DigitsBetween(1, 2))) // want `^rule\.DigitsBetween on untext\.post\.active fails for every value`
	},
	func(r *web.Request) (validation.Errors, error) {
		f := made()
		return validation.Validate(r.Context(), &f,
			rule.Field(&f.Active, rule.MinDigits(1))) // want `^rule\.MinDigits on untext\.post\.active fails for every value`
	},
	func(r *web.Request) (validation.Errors, error) {
		f := made()
		return validation.Validate(r.Context(), &f,
			rule.Field(&f.Active, rule.MaxDigits(1))) // want `^rule\.MaxDigits on untext\.post\.active fails for every value`
	},
	func(r *web.Request) (validation.Errors, error) {
		f := made()
		return validation.Validate(r.Context(), &f,
			rule.Field(&f.Address, rule.Regex("."))) // want `^rule\.Regex on untext\.post\.address fails for every value, since it checks text or a number, not untext\.address$`
	},
	func(r *web.Request) (validation.Errors, error) {
		f := made()
		return validation.Validate(r.Context(), &f,
			rule.Field(&f.Active, rule.NotRegex("z"))) // want `^rule\.NotRegex on untext\.post\.active fails for every value`
	},
	func(r *web.Request) (validation.Errors, error) {
		f := made()
		return validation.Validate(r.Context(), &f,
			rule.Field(&f.Late, rule.Message(rule.Email, "No."))) // want `^rule\.Email on untext\.post\.late fails for every value, since it checks text, not int$`
	},
	func(r *web.Request) (validation.Errors, error) {
		f := made()
		f.Photo = &web.Upload{}
		return validation.Validate(r.Context(), &f,
			rule.Field(&f.Photo, rule.Email)) // want `^rule\.Email on untext\.post\.photo fails for every value, since it checks text, not \*web\.Upload$`
	},
	// An item that isn't text.
	func(r *web.Request) (validation.Errors, error) {
		f := made()
		return validation.Validate(r.Context(), &f,
			rule.Field(&f.Numbers, rule.Each(rule.Email))) // want `^rule\.Email on untext\.post\.numbers\.\* fails for every value, since it checks text, not int$`
	},
}

// Passwords are rule.Password, which takes a string and no type made from one.
var Passwords = []Case{
	func(r *web.Request) (validation.Errors, error) {
		f := made()
		return validation.Validate(r.Context(), &f,
			rule.Field(&f.Secret, rule.Password)) // want `^rule\.Password on untext\.post\.secret fails for every value, since it checks only a string, not an untext\.secret: declare Secret as string$`
	},
	func(r *web.Request) (validation.Errors, error) {
		f := made()
		return validation.Validate(r.Context(), &f,
			rule.Field(&f.Opt, rule.Password.Min(3).Letters().Message("No."))) // want `^rule\.Password on untext\.post\.opt fails for every value, since it checks only a string, not an untext\.secret$`
	},
	func(r *web.Request) (validation.Errors, error) {
		f := made()
		return validation.Validate(r.Context(), &f,
			rule.Field(&f.Age, rule.Password)) // want `^rule\.Password on untext\.post\.age fails for every value, since it checks only a string, not an int$`
	},
	func(r *web.Request) (validation.Errors, error) {
		f := made()
		return validation.Validate(r.Context(), &f,
			rule.Field(&f.Hidden, rule.Password)) // want `rule\.Password on untext\.post\.hidden fails for every value, since it checks only a string, not an untext\.secret: declare Hidden as string$`
	},
	func(r *web.Request) (validation.Errors, error) {
		f := made()
		return validation.Validate(r.Context(), &f,
			rule.Field(&f.Guarded, rule.Password)) // want `^rule\.Password on untext\.post\.guarded fails for every value, since it checks only a string, not an untext\.guarded$`
	},
	func(r *web.Request) (validation.Errors, error) {
		f := made()
		return validation.Validate(r.Context(), &f,
			rule.Field(&f.Wiped, rule.Password)) // want `rule\.Password on untext\.post\.wiped fails for every value, since it checks only a string, not an untext\.wiped$`
	},
	func(r *web.Request) (validation.Errors, error) {
		f := made()
		return validation.Validate(r.Context(), &f,
			rule.Field(&f.Some, rule.Password)) // want `rule\.Password on untext\.post\.some fails for every value, since it checks only a string, not an untext\.secret$`
	},
}

// Items are rule.Password on the items of a list, where no fix is certain.
var Items = []Case{
	func(r *web.Request) (validation.Errors, error) {
		f := made()
		f.Words = []secret{"abcdefgh"}
		return validation.Validate(r.Context(), &f,
			rule.Field(&f.Words, rule.Each(rule.Password))) // want `^rule\.Password on untext\.post\.words\.\* fails for every value, since it checks only a string, not an untext\.secret$`
	},
}

// Collections are the rules that read a list or a map, on a field that never
// holds one.
var Collections = []Case{
	func(r *web.Request) (validation.Errors, error) {
		f := made()
		return validation.Validate(r.Context(), &f,
			rule.Field(&f.Title, rule.Contains("abc"))) // want `^rule\.Contains on untext\.post\.title fails for every value, since it checks a list or a map, not string$`
	},
	func(r *web.Request) (validation.Errors, error) {
		f := made()
		return validation.Validate(r.Context(), &f,
			rule.Field(&f.Age, rule.DoesntContain(5))) // want `^rule\.DoesntContain on untext\.post\.age fails for every value, since it checks a list or a map, not int$`
	},
	func(r *web.Request) (validation.Errors, error) {
		f := made()
		return validation.Validate(r.Context(), &f,
			rule.Field(&f.At, rule.AllowedKeys("a"))) // want `^rule\.AllowedKeys on untext\.post\.at fails for every value, since it checks a list or a map, not time\.Time$`
	},
	func(r *web.Request) (validation.Errors, error) {
		f := made()
		return validation.Validate(r.Context(), &f,
			rule.Field(&f.Due, rule.RequiredKeys("a"))) // want `^rule\.RequiredKeys on untext\.post\.due fails for every value, since it checks a list or a map, not date\.Date$`
	},
	func(r *web.Request) (validation.Errors, error) {
		f := made()
		return validation.Validate(r.Context(), &f,
			rule.Field(&f.Title, rule.List)) // want `^rule\.List on untext\.post\.title fails for every value, since it checks a list or a map, not string$`
	},
	func(r *web.Request) (validation.Errors, error) {
		f := made()
		return validation.Validate(r.Context(), &f,
			rule.Field(&f.Tags, rule.Each(rule.Contains("a")))) // want `^rule\.Contains on untext\.post\.tags\.\* fails for every value, since it checks a list or a map, not string$`
	},
}

// Passing are the same rules on fields that hold what they read.
var Passing = []Case{
	func(r *web.Request) (validation.Errors, error) {
		f := made()
		return validation.Validate(r.Context(), &f, rule.Field(&f.Mail, rule.Email, rule.String, rule.ASCII, rule.Lowercase))
	},
	func(r *web.Request) (validation.Errors, error) {
		f := made()
		return validation.Validate(r.Context(), &f, rule.Field(&f.Maybe, rule.Alpha, rule.Regex("^a")))
	},
	func(r *web.Request) (validation.Errors, error) {
		f := made()
		return validation.Validate(r.Context(), &f, rule.Field(&f.Plain, rule.Password), rule.Field(&f.Title, rule.StartsWith("a")))
	},
	func(r *web.Request) (validation.Errors, error) {
		f := made()
		return validation.Validate(r.Context(), &f,
			rule.Field(&f.Age, rule.Digits(2), rule.MaxDigits(3), rule.StartsWith("4")),
			rule.Field(&f.Pin, rule.DigitsBetween(1, 4), rule.Regex(`^\d+$`)),
			rule.Field(&f.Big, rule.MinDigits(1)),
			rule.Field(&f.Amount, rule.EndsWith("5")))
	},
	func(r *web.Request) (validation.Errors, error) {
		f := made()
		return validation.Validate(r.Context(), &f, rule.Field(&f.Tags, rule.Each(rule.Email)))
	},
	func(r *web.Request) (validation.Errors, error) {
		f := made()
		return validation.Validate(r.Context(), &f,
			rule.Field(&f.Tags, rule.Contains("a@b.com"), rule.DoesntContain("z"), rule.List),
			rule.Field(&f.Meta, rule.AllowedKeys("a"), rule.RequiredKeys("a")),
			rule.Field(&f.Numbers, rule.Contains(1)))
	},
	func(r *web.Request) (validation.Errors, error) {
		f := made()
		return validation.Validate(r.Context(), &f, rule.Field(&f.Extra, rule.Email, rule.Password.Min(2)))
	},
}

// sent returns the errors that a request's input has.
func sent(err error) (validation.Errors, error) {
	var input *web.InputError
	if errors.As(err, &input) {
		return input.Fields, nil
	}

	return nil, err
}

// Inputs are the rules on values that a request binds.
var Inputs = []Case{
	func(r *web.Request) (validation.Errors, error) {
		var f post
		return sent(r.ValidateInto(&f,
			rule.Field(&f.Age, rule.Email))) // want `^rule\.Email on untext\.post\.age fails for every value`
	},
	func(r *web.Request) (validation.Errors, error) {
		var f post
		return sent(r.ValidateInto(&f,
			rule.Field(&f.Active, rule.String))) // want `^rule\.String on untext\.post\.active fails for every value`
	},
	func(r *web.Request) (validation.Errors, error) {
		var f post
		return sent(r.ValidateInto(&f,
			rule.Field(&f.Slug, rule.URL))) // want `^rule\.URL on untext\.post\.slug fails for every value`
	},
	func(r *web.Request) (validation.Errors, error) {
		var f post
		return sent(r.ValidateInto(&f,
			rule.Field(&f.At, rule.URLSchemes("https")))) // want `^rule\.URLSchemes on untext\.post\.at fails for every value`
	},
	func(r *web.Request) (validation.Errors, error) {
		var f post
		return sent(r.ValidateInto(&f,
			rule.Field(&f.Tags, rule.Base64))) // want `^rule\.Base64 on untext\.post\.tags fails for every value`
	},
	func(r *web.Request) (validation.Errors, error) {
		var f post
		return sent(r.ValidateInto(&f,
			rule.Field(&f.Amount, rule.Uppercase))) // want `^rule\.Uppercase on untext\.post\.amount fails for every value`
	},
	func(r *web.Request) (validation.Errors, error) {
		var f post
		return sent(r.ValidateInto(&f,
			rule.Field(&f.Due, rule.AlphaNum))) // want `^rule\.AlphaNum on untext\.post\.due fails for every value`
	},
	func(r *web.Request) (validation.Errors, error) {
		var f post
		return sent(r.ValidateInto(&f,
			rule.Field(&f.Address, rule.Regex(".")))) // want `^rule\.Regex on untext\.post\.address fails for every value`
	},
	func(r *web.Request) (validation.Errors, error) {
		var f post
		return sent(r.ValidateInto(&f,
			rule.Field(&f.Secret, rule.Password))) // want `^rule\.Password on untext\.post\.secret fails for every value`
	},
	func(r *web.Request) (validation.Errors, error) {
		var f post
		return sent(r.ValidateInto(&f,
			rule.Field(&f.Title, rule.Contains("abc")))) // want `^rule\.Contains on untext\.post\.title fails for every value`
	},
	func(r *web.Request) (validation.Errors, error) {
		var f post
		return sent(r.ValidateInto(&f,
			rule.Field(&f.At, rule.AllowedKeys("a")))) // want `^rule\.AllowedKeys on untext\.post\.at fails for every value`
	},
	func(r *web.Request) (validation.Errors, error) {
		var f post
		return sent(r.ValidateInto(&f,
			rule.Field(&f.Due, rule.RequiredKeys("a")))) // want `^rule\.RequiredKeys on untext\.post\.due fails for every value`
	},
	func(r *web.Request) (validation.Errors, error) {
		var f post
		return sent(r.ValidateInto(&f,
			rule.Field(&f.Mail, rule.Email)))
	},
	func(r *web.Request) (validation.Errors, error) {
		var f post
		return sent(r.ValidateInto(&f,
			rule.Field(&f.Plain, rule.Password)))
	},
	func(r *web.Request) (validation.Errors, error) {
		var f post
		return sent(r.ValidateInto(&f,
			rule.Field(&f.Address, rule.RequiredKeys("city"))))
	},
	func(r *web.Request) (validation.Errors, error) {
		var f post
		return sent(r.ValidateInto(&f,
			rule.Field(&f.Tags, rule.Contains("a@b.com"))))
	},
	func(r *web.Request) (validation.Errors, error) {
		var f post
		return sent(r.ValidateInto(&f,
			rule.Field(&f.Age, rule.Digits(2))))
	},
	func(r *web.Request) (validation.Errors, error) {
		var f post
		return sent(r.ValidateInto(&f,
			rule.Field(&f.Amount, rule.EndsWith("5"))))
	},
}
