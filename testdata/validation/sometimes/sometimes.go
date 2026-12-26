// Package sometimes holds the cases of forms with a validation.Sometimes
// that isn't the type of a struct's named field, which the validation
// analyzer reports. A case gives one form's type to the framework, given a
// request without input. The oracle runs each and holds its panic to the
// case's want. So most forms are declared inside their case, where the want
// is.
package sometimes

import (
	"context"
	"fmt"

	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"example.com/app/validation/shared"
)

var ctx = context.Background()

// Calls are the calls that walk a form's type, each with a mistake and,
// where it takes any type, without.
var Calls = []func(r *web.Request){
	func(r *web.Request) {
		type form struct {
			Tags []validation.Sometimes[string] `json:"tags"` // want `validation\.Sometimes\[string\] can only be used as a direct struct field(?<hint> \(declare Tags as validation\.Sometimes\[\[\]string\]\))$`
		}
		_, _ = r.Bind[form]()
	},
	func(r *web.Request) {
		var form struct {
			Tags []validation.Sometimes[string] // want `validation\.Sometimes\[string\] can only be used as a direct struct field(?<hint> \(declare Tags as validation\.Sometimes\[\[\]string\]\))$`
		}
		_ = r.BindInto(&form)
	},
	func(r *web.Request) {
		type form struct {
			Tags []validation.Sometimes[string] // want `validation\.Sometimes\[string\] can only be used as a direct struct field(?<hint> \(declare Tags as validation\.Sometimes\[\[\]string\]\))$`
		}
		_, _ = r.Validate[form]()
	},
	func(r *web.Request) {
		var form struct {
			Name string
			Tags []validation.Sometimes[string] // want `validation\.Sometimes\[string\] can only be used as a direct struct field(?<hint> \(declare Tags as validation\.Sometimes\[\[\]string\]\))$`
		}
		_ = r.ValidateInto(&form, rule.Field(&form.Name, rule.Required))
	},
	func(r *web.Request) {
		type form struct {
			Tags []validation.Sometimes[string] // want `validation\.Sometimes\[string\] can only be used as a direct struct field(?<hint> \(declare Tags as validation\.Sometimes\[\[\]string\]\))$`
		}
		_, _ = r.ValidateIn[form]("profile")
	},
	func(r *web.Request) {
		var form struct {
			Tags []validation.Sometimes[string] // want `validation\.Sometimes\[string\] can only be used as a direct struct field(?<hint> \(declare Tags as validation\.Sometimes\[\[\]string\]\))$`
		}
		_ = r.ValidateIntoBag("profile", &form)
	},
	func(r *web.Request) {
		type form struct {
			Tags []validation.Sometimes[string] // want `validation\.Sometimes\[string\] can only be used as a direct struct field(?<hint> \(declare Tags as validation\.Sometimes\[\[\]string\]\))$`
		}
		_, _ = r.Query[form]()
	},
	func(r *web.Request) {
		var form struct {
			Tags []validation.Sometimes[string] // want `validation\.Sometimes\[string\] can only be used as a direct struct field(?<hint> \(declare Tags as validation\.Sometimes\[\[\]string\]\))$`
		}
		_ = r.QueryInto(&form)
	},
	func(*web.Request) {
		var form struct {
			Name string
			Tags []validation.Sometimes[string] // want `validation\.Sometimes\[string\] can only be used as a direct struct field(?<hint> \(declare Tags as validation\.Sometimes\[\[\]string\]\))$`
		}
		_, _ = validation.Validate(ctx, &form, rule.Field(&form.Name, rule.Required))
	},

	// Other ways to write a call.
	func(r *web.Request) {
		type form struct {
			Tags []validation.Sometimes[string] // want `validation\.Sometimes\[string\] can only be used as a direct struct field(?<hint> \(declare Tags as validation\.Sometimes\[\[\]string\]\))$`
		}
		_, _ = (*web.Request).Bind[form](r)
	},
	func(r *web.Request) {
		var form struct {
			Tags []validation.Sometimes[string] // want `validation\.Sometimes\[string\] can only be used as a direct struct field(?<hint> \(declare Tags as validation\.Sometimes\[\[\]string\]\))$`
		}
		_ = (*web.Request).BindInto(r, &form)
	},
	func(r *web.Request) {
		type form struct {
			Tags []validation.Sometimes[string] // want `validation\.Sometimes\[string\] can only be used as a direct struct field(?<hint> \(declare Tags as validation\.Sometimes\[\[\]string\]\))$`
		}
		request := struct{ *web.Request }{r}
		_, _ = (request.Bind[form])()
	},
	func(r *web.Request) {
		type form struct {
			Tags []validation.Sometimes[string] // want `validation\.Sometimes\[string\] can only be used as a direct struct field(?<hint> \(declare Tags as validation\.Sometimes\[\[\]string\]\))$`
		}
		type pointer *form
		dst := pointer(new(form))
		_ = r.BindInto(dst)
	},

	// Bind and BindInto take any type. The others refuse one that isn't a
	// struct, in other words.
	func(r *web.Request) {
		_, _ = r.Bind[[]validation.Sometimes[string]]() // want `validation\.Sometimes\[string\] can only be used as a direct struct field$`
	},
	func(r *web.Request) {
		var codes []validation.Sometimes[int]
		_ = r.BindInto(&codes) // want `validation\.Sometimes\[int\] can only be used as a direct struct field$`
	},
	func(r *web.Request) { _, _ = r.Validate[[]validation.Sometimes[bool]]() },
	func(r *web.Request) {
		var tags []validation.Sometimes[bool]
		_ = r.QueryInto(&tags)
	},
	func(*web.Request) {
		var tags []validation.Sometimes[bool]
		_, _ = validation.Validate(ctx, &tags)
	},
	// Sometimes is a struct itself.
	func(r *web.Request) {
		_, _ = r.Validate[validation.Sometimes[string]]() // want `validation\.Sometimes\[string\] can only be used as a direct struct field$`
	},
	func(*web.Request) {
		var age validation.Sometimes[int]
		_, _ = validation.Validate(ctx, &age) // want `validation\.Sometimes\[int\] can only be used as a direct struct field$`
	},

	// The field is in another package.
	func(r *web.Request) {
		_, _ = r.Validate[shared.Profile]() // want `validation\.Sometimes\[string\] can only be used as a direct struct field(?<hint> \(declare Bio as validation\.Sometimes\[\*string\]\))$`
	},
	func(r *web.Request) {
		_, _ = r.Bind[shared.Tags]() // want `validation\.Sometimes\[string\] can only be used as a direct struct field$`
	},
}

// key is a type of map keys that the framework reads as strings.
type key string

// optional is a struct like Sometimes, which the framework takes as any
// other.
type optional validation.Sometimes[string]

// A page's Items hold what its type argument says.
type page[T any] struct {
	Meta  meta[T]                 `json:"meta"`
	One   struct{ Value T }       `json:"one"`
	Next  *page[T]                `json:"next"`
	Total validation.Sometimes[T] `json:"total"`
	Items []T                     `json:"items"`
}

type meta[T any] struct {
	First T
}

type address struct {
	City string `json:"city"`
}

// Places are the places of a Sometimes in a form.
var Places = []func(r *web.Request){
	func(r *web.Request) {
		type form struct {
			Name    validation.Sometimes[string]  `json:"name"`
			Bio     validation.Sometimes[*string] `json:"bio"`
			Address validation.Sometimes[address]
			Tags    validation.Sometimes[[]string]
		}
		_, _ = r.Bind[form]()
	},
	func(r *web.Request) {
		type form struct {
			Bio *validation.Sometimes[string] `json:"bio"` // want `validation\.Sometimes\[string\] can only be used as a direct struct field(?<hint> \(declare Bio as validation\.Sometimes\[\*string\]\))$`
		}
		_, _ = r.Bind[form]()
	},
	func(r *web.Request) {
		type form struct {
			Codes [2]validation.Sometimes[int64] `json:"codes"` // want `validation\.Sometimes\[int64\] can only be used as a direct struct field(?<hint> \(declare Codes as validation\.Sometimes\[\[2\]int64\]\))$`
		}
		_, _ = r.Bind[form]()
	},
	func(r *web.Request) {
		type form struct {
			Flags map[string]validation.Sometimes[bool] // want `validation\.Sometimes\[bool\] can only be used as a direct struct field(?<hint> \(declare Flags as validation\.Sometimes\[map\[string\]bool\]\))$`
		}
		_, _ = r.Bind[form]()
	},
	func(r *web.Request) {
		type form struct {
			Flags map[key]validation.Sometimes[bool] // want `validation\.Sometimes\[bool\] can only be used as a direct struct field(?<hint> \(declare Flags as validation\.Sometimes\[map\[sometimes\.key\]bool\]\))$`
		}
		_, _ = r.Bind[form]()
	},
	// The framework walks only a map that JSON objects bind to.
	func(r *web.Request) {
		type form struct {
			Flags map[int]validation.Sometimes[bool]
		}
		_, _ = r.Bind[form]()
	},
	// The inner one is refused.
	func(r *web.Request) {
		type form struct {
			Age validation.Sometimes[validation.Sometimes[int]] // want `validation\.Sometimes\[int\] can only be used as a direct struct field(?<hint> \(declare Age as validation\.Sometimes\[int\]\))$`
		}
		_, _ = r.Bind[form]()
	},
	func(r *web.Request) {
		type form struct {
			Tags validation.Sometimes[[]validation.Sometimes[string]] // want `validation\.Sometimes\[string\] can only be used as a direct struct field(?<hint> \(declare Tags as validation\.Sometimes\[\[\]string\]\))$`
		}
		_, _ = r.Bind[form]()
	},

	// An embedded Sometimes is a named field only with a json tag.
	func(r *web.Request) {
		type form struct {
			validation.Sometimes[string] // want `validation\.Sometimes\[string\] can only be used as a direct struct field(?<hint> \(give the field a name, as in Name validation\.Sometimes\[string\]\))$`
		}
		_, _ = r.Bind[form]()
	},
	func(r *web.Request) {
		type form struct {
			validation.Sometimes[string] `json:",omitzero"` // want `validation\.Sometimes\[string\] can only be used as a direct struct field(?<hint> \(give the field a name, as in Name validation\.Sometimes\[string\]\))$`
		}
		_, _ = r.Bind[form]()
	},
	func(r *web.Request) {
		type form struct {
			validation.Sometimes[string] `json:"name"`
		}
		_, _ = r.Bind[form]()
	},
	func(r *web.Request) {
		type form struct {
			*validation.Sometimes[string] `json:"name"` // want `validation\.Sometimes\[string\] can only be used as a direct struct field(?<hint> \(give the field a name, as in Name validation\.Sometimes\[\*string\]\))$`
		}
		_, _ = r.Bind[form]()
	},

	// Fields that input can't name aren't walked.
	func(r *web.Request) {
		type form struct {
			tags []validation.Sometimes[string]
			Tags []validation.Sometimes[string] `json:"-"`
			Any  any
			error
		}
		_, _ = r.Bind[form]()
		_ = form{}.tags
	},
	func(r *web.Request) {
		type form struct {
			Name  optional
			Tags  []optional
			Codes []shared.Sometimes[int]
		}
		_, _ = r.Bind[form]()
	},

	// Other structs in a form.
	func(r *web.Request) {
		type line struct {
			Notes []validation.Sometimes[string] // want `validation\.Sometimes\[string\] can only be used as a direct struct field(?<hint> \(declare Notes as validation\.Sometimes\[\[\]string\]\))$`
		}
		type form struct {
			Lines map[string][]*line
		}
		_, _ = r.Bind[form]()
	},
	func(r *web.Request) {
		type base struct {
			Notes []validation.Sometimes[string]
		}
		type form struct{ base }
		_, _ = r.Bind[form]()
	},
	func(r *web.Request) {
		type Base struct {
			Notes []validation.Sometimes[string] // want `validation\.Sometimes\[string\] can only be used as a direct struct field(?<hint> \(declare Notes as validation\.Sometimes\[\[\]string\]\))$`
		}
		// The framework walks an embedded struct whole, also the fields that
		// the form's own hide.
		type form struct {
			Notes string
			*Base
		}
		_, _ = r.Bind[form]()
	},
	func(r *web.Request) {
		type comment struct {
			Body    validation.Sometimes[string]
			Parent  *comment
			Replies []comment
		}
		_, _ = r.Bind[comment]()
	},
	func(r *web.Request) {
		type comment struct {
			Replies []comment
			Likes   []validation.Sometimes[int] // want `validation\.Sometimes\[int\] can only be used as a direct struct field(?<hint> \(declare Likes as validation\.Sometimes\[\[\]int\]\))$`
		}
		_, _ = r.Bind[comment]()
	},
	func(r *web.Request) {
		type tree map[string]tree
		type form struct {
			Tree tree
			Tags []validation.Sometimes[string] // want `validation\.Sometimes\[string\] can only be used as a direct struct field(?<hint> \(declare Tags as validation\.Sometimes\[\[\]string\]\))$`
		}
		_, _ = r.Bind[form]()
	},
	func(r *web.Request) {
		type Node struct {
			*Node
			Tags []validation.Sometimes[string] // want `validation\.Sometimes\[string\] can only be used as a direct struct field(?<hint> \(declare Tags as validation\.Sometimes\[\[\]string\]\))$`
		}
		_, _ = r.Bind[Node]()
	},
	// A binding call takes two fields of one name as none.
	func(r *web.Request) {
		type form struct {
			Tags  []validation.Sometimes[string]
			Label []validation.Sometimes[string] `json:"Tags"`
			Name  string                         `json:"name"`
		}
		_, _ = r.Bind[form]()
	},

	// Nor does it look for the problems that validation.Validate does.
	func(r *web.Request) {
		type form struct {
			City string                         `json:"address.city"`
			Tags []validation.Sometimes[string] // want `validation\.Sometimes\[string\] can only be used as a direct struct field(?<hint> \(declare Tags as validation\.Sometimes\[\[\]string\]\))$`
		}
		_, _ = r.Bind[form]()
	},

	func(r *web.Request) {
		type form struct {
			Numbers
			Tags []validation.Sometimes[string] // want `validation\.Sometimes\[string\] can only be used as a direct struct field(?<hint> \(declare Tags as validation\.Sometimes\[\[\]string\]\))$`
		}
		_, _ = r.Bind[form]()
	},

	// The framework panics at the first it meets: in the embedded structs,
	// then in the fields by their order, those of the embedded structs last.
	func(r *web.Request) {
		type Base struct {
			Codes []validation.Sometimes[int] // want `validation\.Sometimes\[int\] can only be used as a direct struct field(?<hint> \(declare Codes as validation\.Sometimes\[\[\]int\]\))$`
		}
		type form struct {
			Tags []validation.Sometimes[string]
			Base
		}
		_, _ = r.Bind[form]()
	},
	func(r *web.Request) {
		type form struct {
			Tags  []validation.Sometimes[string] // want `validation\.Sometimes\[string\] can only be used as a direct struct field(?<hint> \(declare Tags as validation\.Sometimes\[\[\]string\]\))$`
			Codes []validation.Sometimes[int]
		}
		_, _ = r.Bind[form]()
	},

	// The words name Sometimes as reflection prints it.
	func(r *web.Request) {
		type form struct {
			Homes []validation.Sometimes[address] // want `validation\.Sometimes\[example\.com/app/validation/sometimes\.address\] can only be used as a direct struct field(?<hint> \(declare Homes as validation\.Sometimes\[\[\]sometimes\.address\]\))$`
		}
		_, _ = r.Bind[form]()
	},
	func(r *web.Request) {
		type form struct {
			Files []validation.Sometimes[map[string][]byte] // want `validation\.Sometimes\[map\[string\]\[\]uint8\] can only be used as a direct struct field(?<hint> \(declare Files as validation\.Sometimes\[\[\]map\[string\]\[\]byte\]\))$`
		}
		_, _ = r.Bind[form]()
	},

	// A type argument puts it in a generic type. The field that gives the
	// argument has the mistake.
	func(r *web.Request) {
		type form struct {
			Page page[string]
		}
		_, _ = r.Bind[form]()
	},
	func(r *web.Request) {
		type form struct {
			Tags shared.Page[validation.Sometimes[string]] // want `validation\.Sometimes\[string\] can only be used as a direct struct field$`
		}
		_, _ = r.Bind[form]()
	},
	func(r *web.Request) {
		type form struct {
			// Meta.First and One.Value may be a Sometimes, and Total may not
			// hold one.
			Page page[validation.Sometimes[int]] // want `validation\.Sometimes\[int\] can only be used as a direct struct field$`
		}
		_, _ = r.Bind[form]()
	},
	func(r *web.Request) {
		_, _ = r.Bind[shared.Page[validation.Sometimes[string]]]() // want `validation\.Sometimes\[string\] can only be used as a direct struct field$`
	},

	// A type of its own is around the Sometimes, and may have methods, so the report
	// names no type for the field.
	func(r *web.Request) {
		type list []validation.Sometimes[string]
		type form struct {
			Tags list // want `validation\.Sometimes\[string\] can only be used as a direct struct field$`
		}
		_, _ = r.Bind[form]()
	},
	func(r *web.Request) {
		type list []validation.Sometimes[string]
		type form struct {
			Tags validation.Sometimes[list] // want `validation\.Sometimes\[string\] can only be used as a direct struct field$`
		}
		_, _ = r.Bind[form]()
	},
	func(r *web.Request) {
		type List []validation.Sometimes[string]
		type form struct {
			List // want `validation\.Sometimes\[string\] can only be used as a direct struct field$`
		}
		_, _ = r.Bind[form]()
	},
	// The types that the reports name.
	func(r *web.Request) {
		type form struct {
			Bio   validation.Sometimes[*string] `json:"bio"`
			Tags  validation.Sometimes[[]string]
			Codes validation.Sometimes[[2]int64]
			Flags validation.Sometimes[map[string]bool]
			Name  validation.Sometimes[*string]
		}
		_, _ = r.Bind[form]()
	},

	// A struct that reads text is walked too.
	func(r *web.Request) {
		type form struct{ During shared.Period }
		_, _ = r.Bind[form]() // want `validation\.Sometimes\[int\] can only be used as a direct struct field(?<hint> \(declare Ends as validation\.Sometimes\[\[\]int\]\))$`
	},
}

// Rows has a Rules method that Validate can call.
type Rows struct {
	Count int
}

// Rules gives the rules of a row.
func (*Rows) Rules() validation.Rules { return validation.Rules{} }

// Numbers has one, and isn't a struct.
type Numbers []int

// Rules is a method that Validate can't call on an embedded slice.
func (Numbers) Rules() validation.Rules { return validation.Rules{} }

// Moment reads text, and has a Rules method.
type Moment struct {
	Hour int
}

// UnmarshalText reads a moment.
func (*Moment) UnmarshalText([]byte) error { return nil }

// Rules is a method that Validate doesn't call on a scalar.
func (*Moment) Rules() validation.Rules { return validation.Rules{} }

// both embeds two Rules methods, and so has none.
type both struct {
	Rows
	*shared.Listed
}

// Validates are the forms that validation.Validate walks another way. It
// looks for other problems in the same walk, and panics on the first of
// all.
var Validates = []func(r *web.Request){
	func(*web.Request) {
		var form struct {
			Name validation.Sometimes[string] `json:"name"`
			Rows
			Lines []Rows
			More  *Rows
		}
		_, _ = validation.Validate(ctx, &form)
	},
	func(*web.Request) {
		var form struct {
			Rows
			Lines []Rows
			Lists map[string][]validation.Sometimes[string] // want `validation\.Sometimes\[string\] can only be used as a direct struct field(?<hint> \(declare Lists as validation\.Sometimes\[map\[string\]\[\]string\]\))$`
		}
		_, _ = validation.Validate(ctx, &form)
	},

	func(*web.Request) {
		type Node struct {
			*Node
			Tags []validation.Sometimes[string] // want `validation\.Sometimes\[string\] can only be used as a direct struct field(?<hint> \(declare Tags as validation\.Sometimes\[\[\]string\]\))$`
		}
		_, _ = validation.Validate(ctx, &Node{})
	},

	// A field that reads text is a scalar, but the form itself isn't.
	func(*web.Request) {
		var form struct{ During shared.Period }
		_, _ = validation.Validate(ctx, &form)
	},
	func(*web.Request) {
		var form struct {
			During shared.Period
			Tags   []validation.Sometimes[string] // want `validation\.Sometimes\[string\] can only be used as a direct struct field(?<hint> \(declare Tags as validation\.Sometimes\[\[\]string\]\))$`
		}
		_, _ = validation.Validate(ctx, &form)
	},
	func(*web.Request) {
		var span shared.Span
		_, _ = validation.Validate(ctx, &span) // want `validation\.Sometimes\[int\] can only be used as a direct struct field(?<hint> \(declare Ends as validation\.Sometimes\[\[\]int\]\))$`
	},

	// The fields of an embedded struct that reads text are the form's.
	func(*web.Request) {
		var form struct {
			shared.Stay
			Ends string `json:"ends"`
		}
		_, _ = validation.Validate(ctx, &form)
	},
	func(*web.Request) {
		var form struct{ shared.Stay }
		_, _ = validation.Validate(ctx, &form) // want `validation\.Sometimes\[int\] can only be used as a direct struct field(?<hint> \(declare Ends as validation\.Sometimes\[\[\]int\]\))$`
	},
	// Input can't name an embedded interface, so two fields don't have its
	// name.
	func(*web.Request) {
		var form struct {
			fmt.Stringer
			Name string                         `json:"Stringer"`
			Tags []validation.Sometimes[string] // want `validation\.Sometimes\[string\] can only be used as a direct struct field(?<hint> \(declare Tags as validation\.Sometimes\[\[\]string\]\))$`
		}
		_, _ = validation.Validate(ctx, &form)
	},

	// Another problem comes first.
	func(*web.Request) {
		type form struct {
			Name  string
			Title string `json:"Name"` // want `struct sometimes\.form has multiple fields with JSON name "Name"; rename one or tag it json:"-"`
			Tags  []validation.Sometimes[string]
		}
		_, _ = validation.Validate(ctx, &form{})
	},
	func(*web.Request) {
		type Base struct{ Name string }
		type Left struct{ Base }
		type Right struct{ Base }
		type form struct {
			Left
			Right // want `struct sometimes\.form has multiple fields with JSON name "Name"; rename one or tag it json:"-"`
			Tags  []validation.Sometimes[string]
		}
		_, _ = validation.Validate(ctx, &form{})
	},
	func(*web.Request) {
		type form struct {
			City string `json:"address.city"` // want `JSON name "address\.city" in sometimes\.form\.address\.city contains validation path syntax; use a JSON name without dots or a literal \*`
			Tags []validation.Sometimes[string]
		}
		_, _ = validation.Validate(ctx, &form{})
	},
	func(*web.Request) {
		type form struct {
			All  string `json:"*"` // want `JSON name "\*" in sometimes\.form\.\* contains validation path syntax; use a JSON name without dots or a literal \*`
			Tags []validation.Sometimes[string]
		}
		_, _ = validation.Validate(ctx, &form{})
	},
	func(*web.Request) {
		var form struct {
			Listed shared.Listed // want `the Rules method of shared\.Listed returns \[\]validation\.Rule, so Laravel would ignore it: declare it as func \(\*shared\.Listed\) Rules\(\) validation\.Rules`
			Tags   []validation.Sometimes[string]
		}
		_, _ = validation.Validate(ctx, &form)
	},
	func(*web.Request) {
		var form struct {
			Rows shared.Requested
			Tags []validation.Sometimes[string]
		}
		_, _ = validation.Validate(ctx, &form) // want `the Rules method of shared\.Requested has signature func\(\*shared\.Requested, \*web\.Request\) \(validation\.Rules, error\), which cannot be called here: declare it as func \(\*shared\.Requested\) Rules\(\) validation\.Rules or validate through web\.Request when using Rules\(\*web\.Request\) \(validation\.Rules, error\)`
	},
	func(*web.Request) {
		var form struct {
			Rows shared.Counted // want `the Rules method of shared\.Counted has signature func\(\*shared\.Counted, int\) validation\.Rules, which cannot be called here: declare it as func \(\*shared\.Counted\) Rules\(\) validation\.Rules or validate through web\.Request when using Rules\(\*web\.Request\) \(validation\.Rules, error\)`
			Tags []validation.Sometimes[string]
		}
		_, _ = validation.Validate(ctx, &form)
	},
	func(*web.Request) {
		var form struct {
			Rows shared.Counting // want `the Rules method of shared\.Counting has signature func\(\*shared\.Counting\) \(validation\.Rules, error\), which cannot be called here: declare it as func \(\*shared\.Counting\) Rules\(\) validation\.Rules or validate through web\.Request when using Rules\(\*web\.Request\) \(validation\.Rules, error\)`
			Tags []validation.Sometimes[string]
		}
		_, _ = validation.Validate(ctx, &form)
	},
	func(*web.Request) {
		var form struct {
			Moment Moment // want `nested struct sometimes\.Moment implements encoding\.TextUnmarshaler and defines Rules; TextUnmarshaler types bind as scalar text, so validate the enclosing field instead(?<hint> \(also give the field Moment a type without a Rules method\))$`
			Tags   []validation.Sometimes[string]
		}
		_, _ = validation.Validate(ctx, &form)
	},
	func(*web.Request) {
		var form struct {
			Numbers // want `embedded non-struct type sometimes\.Numbers on struct \{ sometimes\.Numbers; Tags \[\]validation\.Sometimes\[string\] \} defines Rules, which Laravel cannot invoke; embed a struct or define Rules on struct \{ sometimes\.Numbers; Tags \[\]validation\.Sometimes\[string\] \}(?<hint> \(defining it isn't enough: also write the field as Numbers Numbers\))$`
			Tags    []validation.Sometimes[string]
		}
		_, _ = validation.Validate(ctx, &form)
	},
	func(*web.Request) {
		var form struct {
			Rows `json:"-"` // want `embedded struct sometimes\.Rows on struct \{ sometimes\.Rows "json:\\"-\\""; Tags \[\]validation\.Sometimes\[string\] \} is tagged json:"-" and defines Rules, so Laravel would ignore its rules; remove the json:"-" tag or define Rules on struct \{ sometimes\.Rows "json:\\"-\\""; Tags \[\]validation\.Sometimes\[string\] \}(?<hint> \(defining it isn't enough: also write the field as Rows Rows, with its tag\))$`
			Tags []validation.Sometimes[string]
		}
		_, _ = validation.Validate(ctx, &form)
	},
	func(*web.Request) {
		var form struct {
			both // want `unexported embedded struct sometimes\.both on struct \{ sometimes\.both; Tags \[\]validation\.Sometimes\[string\] \} defines Rules, which Laravel cannot invoke; export sometimes\.both or call it from struct \{ sometimes\.both; Tags \[\]validation\.Sometimes\[string\] \}'s own Rules method(?<hint> \(calling it isn't enough: Laravel refuses the unexported embed\))$`
			Tags []validation.Sometimes[string]
		}
		_, _ = validation.Validate(ctx, &form)
	},
	// And here a Sometimes does.
	func(*web.Request) {
		type form struct {
			Tags []validation.Sometimes[string] // want `validation\.Sometimes\[string\] can only be used as a direct struct field(?<hint> \(declare Tags as validation\.Sometimes\[\[\]string\]\))$`
			City string                         `json:"address.city"`
		}
		_, _ = validation.Validate(ctx, &form{})
	},
	func(*web.Request) {
		var form struct {
			Tags   []validation.Sometimes[string] // want `validation\.Sometimes\[string\] can only be used as a direct struct field(?<hint> \(declare Tags as validation\.Sometimes\[\[\]string\]\))$`
			Listed shared.Listed
		}
		_, _ = validation.Validate(ctx, &form)
	},
}
