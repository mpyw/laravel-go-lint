// Package each holds the cases of rule.Each on a field that is no slice,
// array, or map with string keys, which the validationrule analyzer reports. The
// oracle runs each case of Calls, Rules, and Fields, given a request without
// input, and holds its panic to the case's want.
package each

import (
	"context"
	"time"

	"go.laravel.com/date"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	own "example.com/app/validation/own/rule"
	"example.com/app/validation/shared"
)

var ctx = context.Background()

// yes is a condition that the analyzer can't read.
var yes = true

type note struct {
	Title string   `json:"title"`
	Tags  []string `json:"tags"`
}

// Calls are the calls that take a form's rules, each with a mistake and
// without.
var Calls = []func(r *web.Request){
	func(*web.Request) {
		var f note
		_ = validation.For(&f, rule.Field(&f.Title, rule.Each(rule.Max(10)))) // want `rule\.Each on each\.note\.title requires a slice, array, or map field, not string$`
	},
	func(*web.Request) {
		var f note
		_, _ = validation.Validate(ctx, &f, rule.Field(&f.Title, rule.Each(rule.Max(10)))) // want `rule\.Each on each\.note\.title requires a slice, array, or map field, not string$`
	},
	func(r *web.Request) {
		var f note
		_ = r.ValidateInto(&f, rule.Field(&f.Title, rule.Each(rule.Max(10)))) // want `rule\.Each on each\.note\.title requires a slice, array, or map field, not string$`
	},
	func(r *web.Request) {
		var f note
		_ = r.ValidateIntoBag("note", &f, rule.Field(&f.Title, rule.Each(rule.Max(10)))) // want `rule\.Each on each\.note\.title requires a slice, array, or map field, not string$`
	},
	func(r *web.Request) {
		var f note
		_ = r.QueryInto(&f, rule.Field(&f.Title, rule.Each(rule.Max(10)))) // want `rule\.Each on each\.note\.title requires a slice, array, or map field, not string$`
	},
	func(*web.Request) {
		var f note
		_ = validation.For(&f, rule.Field(&f.Tags, rule.Each(rule.Max(10))))
	},
	func(*web.Request) {
		var f note
		_, _ = validation.Validate(ctx, &f, rule.Field(&f.Tags, rule.Each(rule.Max(10))))
	},
	func(r *web.Request) {
		var f note
		_ = r.ValidateInto(&f, rule.Field(&f.Tags, rule.Each(rule.Max(10))))
	},
	func(r *web.Request) {
		var f note
		_ = r.ValidateIntoBag("note", &f, rule.Field(&f.Tags, rule.Each(rule.Max(10))))
	},
	func(r *web.Request) {
		var f note
		_ = r.QueryInto(&f, rule.Field(&f.Tags, rule.Each(rule.Max(10))))
	},

	// Other ways to write a call.
	func(*web.Request) {
		f := &note{}
		_ = validation.For(f, rule.Field(&f.Title, rule.Each(rule.Max(10)))) // want `rule\.Each on each\.note\.title requires a slice, array, or map field, not string$`
	},
	func(*web.Request) {
		f := &note{}
		_ = (validation.For[note])((f), (rule.Field[string])((&(f).Title), (rule.Each(rule.Max(10))))) // want `rule\.Each on each\.note\.title requires a slice, array, or map field, not string$`
	},
	func(r *web.Request) {
		var f note
		_ = (*web.Request).ValidateInto(r, &f, rule.Field(&f.Title, rule.Each(rule.Max(10)))) // want `rule\.Each on each\.note\.title requires a slice, array, or map field, not string$`
	},
	func(*web.Request) {
		var f struct{ Name string }
		_ = validation.For(&f, rule.Field(&f.Name, rule.Each(rule.Max(10)))) // want `rule\.Each on struct \{ Name string \}\.Name requires a slice, array, or map field, not string$`
	},

	// The framework refuses the form first, in other words.
	func(*web.Request) {
		f := &note{}
		_ = validation.For(&f, rule.Field(&f.Title, rule.Each(rule.Max(10))))
	},
	// The rules are of another form, which is what the report says.
	func(*web.Request) {
		var f, g note
		_ = validation.For(&f, rule.Field(&g.Title, rule.Each(rule.Max(10)))) // want `field pointer of type \*string does not point to a field of each\.note \(pass pointers to fields of the struct given to validation\.For\)`
	},
	func(*web.Request) {
		var f post
		_ = validation.For(&f.Author, rule.Field(&f.Title, rule.Each(rule.Max(10)))) // want `field pointer of type \*string does not point to a field of each\.author \(pass pointers to fields of the struct given to validation\.For\)`
	},
	// Rules that no form gets do nothing.
	func(*web.Request) {
		var f note
		_ = rule.Field(&f.Title, rule.Each(rule.Max(10)))
	},

	// A type declared in a function is named as any other.
	func(r *web.Request) {
		type form struct{ Title string }
		var f form
		_ = r.ValidateInto(&f, rule.Field(&f.Title, rule.Each(rule.Max(10)))) // want `rule\.Each on each\.form\.Title requires a slice, array, or map field, not string$`
	},
	func(*web.Request) {
		type title struct{ Text string }
		var f struct{ Title *title }
		_ = validation.For(&f, rule.Field(&f.Title, rule.Each(rule.Max(10)))) // want `rule\.Each on struct \{ Title \*each\.title \}\.Title requires a slice, array, or map field, not \*each\.title$`
	},
}

// Rules are the ways to give a field its rules.
var Rules = []func(r *web.Request){
	func(*web.Request) {
		var f note
		_ = validation.For(&f,
			rule.Field(&f.Tags, rule.Required, rule.Each(rule.Max(10))),
			rule.Field(&f.Title,
				rule.Required,
				nil,
				rule.Each(rule.Max(10)), // want `rule\.Each on each\.note\.title requires a slice, array, or map field, not string$`
			),
		)
	},
	func(*web.Request) {
		var f note
		_ = validation.For(&f, rule.Field(&f.Title, rule.Each(rule.Max(10))).Label("title").Invalid("Wrong.")) // want `rule\.Each on each\.note\.title requires a slice, array, or map field, not string$`
	},
	func(*web.Request) {
		var f note
		_ = validation.For(&f, rule.Field(&f.Title, rule.Each(rule.Max(10)).Label("tag").Invalid("Wrong."))) // want `rule\.Each on each\.note\.title requires a slice, array, or map field, not string$`
	},
	func(*web.Request) {
		var f note
		_ = validation.For(&f, rule.Field(&f.Title, rule.Message(rule.Each(rule.Max(10)), "Wrong."))) // want `rule\.Each on each\.note\.title requires a slice, array, or map field, not string$`
	},

	// The framework gets the rules of a When whose condition is true.
	func(*web.Request) {
		var f note
		_ = validation.For(&f, rule.Field(&f.Title, rule.When(yes, rule.Required, rule.Each(rule.Max(10))))) // want `rule\.Each on each\.note\.title requires a slice, array, or map field, not string$`
	},
	func(*web.Request) {
		var f note
		_ = validation.For(&f, rule.Field(&f.Title, rule.When(true, rule.Each(rule.Max(10))))) // want `rule\.Each on each\.note\.title requires a slice, array, or map field, not string$`
	},
	func(*web.Request) {
		var f note
		_ = validation.For(&f, rule.Field(&f.Title, rule.When(false, rule.Each(rule.Max(10)))))
	},
	func(*web.Request) {
		var f note
		_ = validation.For(&f, rule.Field(&f.Title, rule.Message(rule.When(yes, rule.When(yes, rule.Each(rule.Max(10)))), "Wrong."))) // want `rule\.Each on each\.note\.title requires a slice, array, or map field, not string$`
	},

	// An Each inside an Each is of the items.
	func(*web.Request) {
		var f note
		_ = validation.For(&f, rule.Field(&f.Tags, rule.Each(rule.Each(rule.Max(10))))) // want `rule\.Each on each\.note\.tags\.\* requires a slice, array, or map field, not string$`
	},
	func(*web.Request) {
		var f note
		_ = validation.For(&f, rule.Field(&f.Tags, rule.Message(rule.Each(rule.When(yes, rule.Each(rule.Max(10)))), "Wrong."))) // want `rule\.Each on each\.note\.tags\.\* requires a slice, array, or map field, not string$`
	},
	func(*web.Request) {
		var f post
		_ = validation.For(&f, rule.Field(&f.Lines, rule.Each(rule.Each(rule.Max(10)))))
	},
	func(*web.Request) {
		var f post
		_ = validation.For(&f, rule.Field(&f.Lines, rule.Each(rule.Each(rule.Each(rule.Max(10)))))) // want `rule\.Each on each\.post\.Lines\.\*\.\* requires a slice, array, or map field, not string$`
	},
	// Only the outer one panics. The inner one has no items to be of.
	func(*web.Request) {
		var f note
		_ = validation.For(&f, rule.Field(&f.Title, rule.Each(rule.Each(rule.Max(10))))) // want `rule\.Each on each\.note\.title requires a slice, array, or map field, not string$`
	},

	// The framework panics at the first. The next is reported too, since it
	// panics once the first is fixed.
	func(*web.Request) {
		var f post
		_ = validation.For(&f,
			rule.Field(&f.Title, rule.Each(rule.Max(10))), // want `rule\.Each on each\.post\.title requires a slice, array, or map field, not string$`
			rule.Field(&f.Views, rule.Each(rule.Max(10))), // want `rule\.Each on each\.post\.Views requires a slice, array, or map field, not \*int$`
		)
	},

	// The Each isn't the framework's.
	func(*web.Request) {
		var f note
		_ = validation.For(&f, rule.Field(&f.Title, own.Each(rule.Max(10))))
	},
}

type key string

// both is a struct like Sometimes, which the framework takes as any other.
type both validation.Sometimes[[]string]

// title is a string of its own type.
type title string

type author struct {
	Name  string   `json:"name"`
	Notes []string `json:"notes"`
}

// Base is embedded.
type Base struct {
	Slug  string `json:"slug"`
	Title []string
}

// Left holds a Base deeper than post does.
type Left struct{ Base }

// Stamp is embedded by a pointer.
type Stamp struct {
	Mark
	Owner string
}

// Mark is embedded in it.
type Mark struct{ Color string }

type post struct {
	Title    string `json:"title"`
	Views    *int
	Codes    [2]int
	Raw      []byte
	Lists    *[]string
	Meta     map[string]string
	Flags    map[key]bool
	Scores   map[int]int
	Sums     validation.Sometimes[*map[int]author]
	Lines    [][]string
	Extra    any
	Heading  title
	Name     validation.Sometimes[string]
	Labels   validation.Sometimes[*[]string]
	Both     both
	Author   author `json:"author"`
	Editor   *author
	PostedAt time.Time
	Due      date.Date
	Secret   string `json:"-"`
	City     string `json:"address.city"`
	Address  author `json:"home.address"`
	Pages    shared.Page[int]
	Base
	Left
}

type stamped struct {
	*Stamp
	Title string
}

// Ring is a form whose Inner may point to it.
type Ring struct {
	Title string
	Inner Hub
}

// Hub hides the Inner of the Ring that it embeds.
type Hub struct {
	*Ring
	Label string `json:"Inner"`
}

type page[T any] struct {
	Total int
	Items []T
}

// Fields are the fields that rule.Each is given to.
var Fields = []func(r *web.Request){
	func(*web.Request) {
		var f post
		_ = validation.For(&f,
			rule.Field(&f.Codes, rule.Each(rule.Max(10))),
			rule.Field(&f.Raw, rule.Each(rule.Max(10))),
			rule.Field(&f.Lists, rule.Each(rule.Max(10))),
			rule.Field(&f.Meta, rule.Each(rule.Max(10))),
			rule.Field(&f.Flags, rule.Each(rule.Boolean)),
			rule.Field(&f.Labels, rule.Each(rule.Max(10))),
			rule.Field(&f.Author.Notes, rule.Each(rule.Max(10))),
			rule.Field(&f.Pages.Items, rule.Each(rule.Max(10))),
		)
	},
	// An interface may hold a list, and so may each of its items.
	func(*web.Request) {
		var f post
		_ = validation.For(&f, rule.Field(&f.Extra, rule.Each(rule.Each(rule.Max(10)))))
	},
	func(*web.Request) {
		var f post
		_ = validation.For(&f, rule.Field(&f.Views, rule.Each(rule.Max(10)))) // want `rule\.Each on each\.post\.Views requires a slice, array, or map field, not \*int$`
	},
	func(*web.Request) {
		var f post
		_ = validation.For(&f, rule.Field(&f.Title, rule.Each(rule.Max(10)))) // want `rule\.Each on each\.post\.title requires a slice, array, or map field, not string$`
	},
	func(*web.Request) {
		var f post
		_ = validation.For(&f, rule.Field(&f.Scores, rule.Each(rule.Max(10)))) // want `rule\.Each on each\.post\.Scores requires a slice, array, or map field, not map\[int\]int(?<hint> \(rule\.Each takes only a map with string keys, such as map\[string\]int\))$`
	},
	func(*web.Request) {
		var f post
		_ = validation.For(&f, rule.Field(&f.Sums, rule.Each(rule.Required))) // want `rule\.Each on each\.post\.Sums requires a slice, array, or map field, not validation\.Sometimes\[\*map\[int\]example\.com/app/validation/each\.author\](?<hint> \(rule\.Each takes only a map with string keys, such as map\[string\]each\.author\))$`
	},
	func(*web.Request) {
		var f post
		_ = validation.For(&f, rule.Field(&f.Heading, rule.Each(rule.Max(10)))) // want `rule\.Each on each\.post\.Heading requires a slice, array, or map field, not each\.title$`
	},
	func(*web.Request) {
		var f post
		_ = validation.For(&f, rule.Field(&f.Name, rule.Each(rule.Max(10)))) // want `rule\.Each on each\.post\.Name requires a slice, array, or map field, not validation\.Sometimes\[string\]$`
	},
	func(*web.Request) {
		var f post
		_ = validation.For(&f, rule.Field(&f.Both, rule.Each(rule.Max(10)))) // want `rule\.Each on each\.post\.Both requires a slice, array, or map field, not each\.both$`
	},
	func(*web.Request) {
		var f post
		_ = validation.For(&f, rule.Field(&f.Editor, rule.Each(rule.Max(10)))) // want `rule\.Each on each\.post\.Editor requires a slice, array, or map field, not \*each\.author$`
	},
	func(*web.Request) {
		var f post
		_ = validation.For(&f, rule.Field(&f.PostedAt, rule.Each(rule.Max(10)))) // want `rule\.Each on each\.post\.PostedAt requires a slice, array, or map field, not time\.Time$`
	},

	// A field of a struct in the form.
	func(*web.Request) {
		var f post
		_ = validation.For(&f, rule.Field(&f.Author.Name, rule.Each(rule.Max(10)))) // want `rule\.Each on each\.post\.author\.name requires a slice, array, or map field, not string$`
	},
	// A field of an embedded struct is the form's.
	func(*web.Request) {
		var f post
		_ = validation.For(&f, rule.Field(&f.Slug, rule.Each(rule.Max(10)))) // want `rule\.Each on each\.post\.slug requires a slice, array, or map field, not string$`
	},
	func(*web.Request) {
		var f post
		_ = validation.For(&f, rule.Field(&f.Base.Slug, rule.Each(rule.Max(10)))) // want `rule\.Each on each\.post\.slug requires a slice, array, or map field, not string$`
	},
	func(*web.Request) {
		var f stamped
		_ = validation.For(&f, rule.Field(&f.Title, rule.Each(rule.Max(10)))) // want `rule\.Each on each\.stamped\.Title requires a slice, array, or map field, not string$`
	},
	// The embedded pointer leads back to the form, whose Title the framework
	// then finds twice, and refuses in other words.
	func(*web.Request) {
		var f Ring
		f.Inner.Ring = &f
		_ = validation.For(&f, rule.Field(&f.Title, rule.Each(rule.Max(10))))
	},
	func(*web.Request) {
		var f page[title]
		_ = validation.For(&f, rule.Field(&f.Total, rule.Each(rule.Max(10)))) // want `rule\.Each on each\.page\[example\.com/app/validation/each\.title\]\.Total requires a slice, array, or map field, not int$`
	},

	// The framework refuses the pointer first, so the report is of the pointer.
	func(*web.Request) {
		var f post
		_ = validation.For(&f, rule.Field(&f.Secret, rule.Each(rule.Max(10)))) // want `field pointer of type \*string on each\.post refers to an unexported or json:"-" field`
	},
	func(*web.Request) {
		var f post
		_ = validation.For(&f, rule.Field(&f.City, rule.Each(rule.Max(10)))) // want `JSON name "address\.city" in each\.post\.address\.city contains validation path syntax; use a JSON name without dots or a literal \*`
	},
	func(*web.Request) {
		var f post
		_ = validation.For(&f, rule.Field(&f.Address.Name, rule.Each(rule.Max(10)))) // want `JSON name "home\.address" in each\.post\.home\.address\.name contains validation path syntax; use a JSON name without dots or a literal \*`
	},
	func(*web.Request) {
		var f post
		_ = validation.For(&f, rule.Field(&f.Base, rule.Each(rule.Max(10)))) // want `field pointer of type \*each\.Base on each\.post refers to an unexported or json:"-" field`
	},
	func(*web.Request) {
		var f post
		_ = validation.For(&f, rule.Field(&f.Left.Base.Slug, rule.Each(rule.Max(10)))) // want `field pointer of type \*string on each\.post refers to an unexported or json:"-" field`
	},
	func(*web.Request) {
		var f post
		_ = validation.For(&f, rule.Field(&f.Name.Value, rule.Each(rule.Max(10)))) // want `field pointer of type \*string on each\.post refers to an unexported or json:"-" field`
	},
	func(*web.Request) {
		var f post
		_ = validation.For(&f, rule.Field(&f.Due.Year, rule.Each(rule.Max(10)))) // want `cannot reference subfield inside scalar field each\.post\.Due \(date\.Date\); validate each\.post\.Due directly`
	},
	func(*web.Request) {
		var f struct {
			First  struct{}
			Second struct{}
		}
		_ = validation.For(&f, rule.Field(&f.First, rule.Each(rule.Max(10))))
	},
}

// unmet has a condition that is false when it runs. The analyzer can't tell,
// and reports the rule, which panics when it is true. The oracle doesn't run
// this.
func unmet(f *note, long bool) validation.Rules {
	return validation.For(f, rule.Field(&f.Title, rule.When(long, rule.Each(rule.Max(10))))) // want `rule\.Each on each\.note\.title requires a slice, array, or map field, not string$`
}
