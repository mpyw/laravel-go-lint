// Package naming holds the cases of forms with a JSON name that the framework
// refuses, which validationform reports: one that two fields have, and one with
// path syntax. A case gives one form's type to the framework, given a request
// without input. The oracle runs each and holds its panic to the case's want.
package naming

import (
	"context"
	"time"

	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"example.com/app/validation/shared"
)

var ctx = context.Background()

// Twice are forms with two fields of one name.
var Twice = []func(r *web.Request){
	func(*web.Request) {
		type form struct {
			Name  string
			Title string `json:"Name"` // want `struct naming\.form has multiple fields with JSON name "Name"; rename one or tag it json:"-"`
		}
		_, _ = validation.Validate(ctx, &form{})
	},
	func(r *web.Request) {
		type form struct {
			Name  string
			Title string `json:"Name"` // want `struct naming\.form has multiple fields with JSON name "Name"; rename one or tag it json:"-"`
		}
		_, _ = r.Validate[form]()
	},
	func(r *web.Request) {
		type form struct {
			Code  string
			Name  string `json:"name"`
			Title string `json:"name,omitzero"` // want `struct naming\.form has multiple fields with JSON name "name"; rename one or tag it json:"-"`
		}
		var f form
		_ = r.QueryInto(&f, rule.Field(&f.Code, rule.Required))
	},
	// The names come before the methods that authorize the request.
	func(r *web.Request) {
		type form struct {
			*shared.Gate
			Name  string
			Title string `json:"Name"` // want `struct naming\.form has multiple fields with JSON name "Name"; rename one or tag it json:"-"`
		}
		_, _ = r.Validate[form]()
	},
	// The report is at the last field of the name, and names the first name.
	func(*web.Request) {
		type form struct {
			Name  string
			Title string `json:"Name"`
			Label string `json:"Name"` // want `struct naming\.form has multiple fields with JSON name "Name"; rename one or tag it json:"-"`
			Code  string
			SKU   string `json:"Code"`
		}
		_, _ = validation.Validate(ctx, &form{})
	},
	// It isn't the panic of a binding call, which leaves the fields out.
	func(r *web.Request) {
		type form struct {
			Name  string
			Title string `json:"Name"`
		}
		_, _ = r.Bind[form]()
		_ = r.BindInto(&form{})
	},

	// The fields of embedded structs are the form's.
	func(*web.Request) {
		type Member struct{ Role string }
		type Admin struct{ Role string }
		type form struct {
			Member
			Admin // want `struct naming\.form has multiple fields with JSON name "Role"; rename one or tag it json:"-"`
		}
		_, _ = validation.Validate(ctx, &form{})
	},
	func(r *web.Request) {
		type Member struct{ Role string }
		type Admin struct {
			Rank string `json:"Role"`
		}
		type form struct {
			*Member
			Name   string
			*Admin // want `struct naming\.form has multiple fields with JSON name "Role"; rename one or tag it json:"-"`
		}
		_, _ = r.Validate[form]()
	},
	func(*web.Request) {
		type Base struct{ ID int }
		type Left struct{ Base }
		type Right struct{ *Base }
		type form struct {
			Left
			Right // want `struct naming\.form has multiple fields with JSON name "ID"; rename one or tag it json:"-"`
		}
		_, _ = validation.Validate(ctx, &form{})
	},
	// A struct that is embedded twice embeds another.
	func(*web.Request) {
		type Root struct{ ID int }
		type Base struct{ Root }
		type Left struct{ Base }
		type Right struct{ Base }
		type form struct {
			Left
			Right // want `struct naming\.form has multiple fields with JSON name "ID"; rename one or tag it json:"-"`
		}
		_, _ = validation.Validate(ctx, &form{})
	},
	// Of three embedded structs with the name, the last has the mistake, also when
	// it embeds the same struct as another.
	func(*web.Request) {
		type Other struct{ ID int }
		type Base struct{ ID int }
		type Left struct{ Base }
		type Right struct{ Base }
		type Middle struct{ Other }
		type form struct {
			Middle
			Left
			Right // want `struct naming\.form has multiple fields with JSON name "ID"; rename one or tag it json:"-"`
		}
		_, _ = validation.Validate(ctx, &form{})
	},
	func(*web.Request) {
		type Other struct{ ID int }
		type Base struct{ ID int }
		type Left struct{ Base }
		type Right struct{ Base }
		type Middle struct{ Other }
		type form struct {
			Left
			Middle
			Right // want `struct naming\.form has multiple fields with JSON name "ID"; rename one or tag it json:"-"`
		}
		_, _ = validation.Validate(ctx, &form{})
	},
	func(*web.Request) {
		type Root struct{ ID int }
		type Base struct{ Root }
		type Other struct{ Root }
		type Left struct{ Base }
		type Right struct{ Base }
		type Middle struct{ Other }
		type form struct {
			Middle
			Left
			Right // want `struct naming\.form has multiple fields with JSON name "ID"; rename one or tag it json:"-"`
		}
		_, _ = validation.Validate(ctx, &form{})
	},
	func(*web.Request) {
		type Root struct{ ID int }
		type Base struct{ Root }
		type Other struct{ Root }
		type Left struct{ Base }
		type Right struct{ Base }
		type Middle struct{ Other }
		type form struct {
			Left
			Middle
			Right // want `struct naming\.form has multiple fields with JSON name "ID"; rename one or tag it json:"-"`
		}
		_, _ = validation.Validate(ctx, &form{})
	},
	// The names of the form come first, then those of what it embeds.
	func(*web.Request) {
		type Base struct {
			Code string
			SKU  string `json:"Code"`
		}
		type form struct {
			Base
			Name  string
			Title string `json:"Name"` // want `struct naming\.form has multiple fields with JSON name "Name"; rename one or tag it json:"-"`
		}
		_, _ = validation.Validate(ctx, &form{})
	},
	func(*web.Request) {
		type Base struct {
			Name  string
			Title string `json:"Name"` // want `struct naming\.form has multiple fields with JSON name "Name"; rename one or tag it json:"-"`
		}
		type form struct{ Base }
		_, _ = validation.Validate(ctx, &form{})
	},
	// The form's own field hides both, but the framework looks at the embedded
	// struct too.
	func(r *web.Request) {
		type Base struct {
			Name  string
			Title string `json:"Name"` // want `struct naming\.Base has multiple fields with JSON name "Name"; rename one or tag it json:"-"`
		}
		type form struct {
			Base
			Name string
		}
		_, _ = r.Validate[form]()
	},

	// Other structs in a form.
	func(*web.Request) {
		type line struct {
			Name  string
			Title string `json:"Name"` // want `struct naming\.line has multiple fields with JSON name "Name"; rename one or tag it json:"-"`
		}
		type form struct {
			Lines map[string][]*line
		}
		_, _ = validation.Validate(ctx, &form{})
	},
	func(r *web.Request) {
		type line struct {
			Name  string
			Title string `json:"Name"` // want `struct naming\.line has multiple fields with JSON name "Name"; rename one or tag it json:"-"`
		}
		type form struct {
			Line validation.Sometimes[line]
		}
		_, _ = r.Validate[form]()
	},
	func(r *web.Request) {
		type form struct {
			Page shared.Paged[int] // want `struct shared\.Paged\[int\] has multiple fields with JSON name "items"; rename one or tag it json:"-"`
		}
		_, _ = r.Validate[form]()
	},
	func(*web.Request) {
		type form struct {
			During shared.Spell
		}
		_, _ = validation.Validate(ctx, &form{})
	},
	func(r *web.Request) {
		type form struct {
			During shared.Spell // want `struct shared\.Spell has multiple fields with JSON name "starts"; rename one or tag it json:"-"`
		}
		_, _ = r.Validate[form]()
	},

	// A call of web.Request looks for a Sometimes in the whole form first, and
	// for a field that it can't bind.
	func(r *web.Request) {
		type form struct {
			Name  string
			Title string                         `json:"Name"`
			Tags  []validation.Sometimes[string] // want `validation\.Sometimes\[string\] can only be used as a direct struct field(?<hint> \(declare Tags as validation\.Sometimes\[\[\]string\]\))$`
		}
		_, _ = r.Validate[form]()
	},
	func(r *web.Request) {
		type form struct {
			Name  string
			Title string `json:"Name"`
			Then  func()
		}
		_, _ = r.Validate[form]()
	},
	// It accepts a Sometimes that input can't name.
	func(r *web.Request) {
		type line struct {
			Name  string
			Title string `json:"Name"` // want `struct naming\.line has multiple fields with JSON name "Name"; rename one or tag it json:"-"`
		}
		type form struct {
			shared.Hushed `json:"-"`
			Line          line
		}
		_, _ = r.Validate[form]()
	},

	// Each field has a name of its own, or none.
	func(r *web.Request) {
		type Root struct{ ID, Name string }
		type Base struct {
			Root
			ID string
		}
		type base struct{ Code, Title string }
		type form struct {
			Base
			base
			Name   string
			Lower  string `json:"name"`
			Title  string
			Label  string `json:"-"`
			title  string
			Code   string    `json:",omitzero"`
			Line   time.Time `json:"line"`
			Counts map[int]shared.Clashing
		}
		_ = form{}.title
		_, _ = r.Validate[form]()
		_, _ = validation.Validate(ctx, &form{})
	},
}

// Syntax are forms with a name that has path syntax.
var Syntax = []func(r *web.Request){
	func(*web.Request) {
		type form struct {
			City string `json:"address.city"` // want `JSON name "address\.city" in naming\.form\.address\.city contains validation path syntax; use a JSON name without dots or a literal \*`
		}
		_, _ = validation.Validate(ctx, &form{})
	},
	func(r *web.Request) {
		type form struct {
			City string `json:"address.city,omitzero"` // want `JSON name "address\.city" in naming\.form\.address\.city contains validation path syntax; use a JSON name without dots or a literal \*`
		}
		_, _ = r.Validate[form]()
	},
	func(*web.Request) {
		var form struct {
			City string `json:"address.city"` // want `JSON name "address\.city" in struct \{ City string "json:\\"address\.city\\"" \}\.address\.city contains validation path syntax; use a JSON name without dots or a literal \*`
		}
		_, _ = validation.Validate(ctx, &form)
	},
	func(r *web.Request) {
		type form struct {
			Name string
			Rest []string `json:"*"` // want `JSON name "\*" in naming\.form\.\* contains validation path syntax; use a JSON name without dots or a literal \*`
		}
		var f form
		_ = r.ValidateInto(&f, rule.Field(&f.Name, rule.Required))
	},
	// An asterisk is a name of its own only when it is the whole name.
	func(*web.Request) {
		type form struct {
			Any  string `json:"**"`
			Star string `json:"star*"`
			Dash string `json:"address-city"`
			City string `json:"-"`
		}
		_, _ = validation.Validate(ctx, &form{})
	},
	// It isn't the panic of a binding call.
	func(r *web.Request) {
		type form struct {
			City string `json:"address.city"`
		}
		_, _ = r.Bind[form]()
	},
	func(*web.Request) {
		type address struct {
			City string `json:"address.city"` // want `JSON name "address\.city" in naming\.address\.address\.city contains validation path syntax; use a JSON name without dots or a literal \*`
		}
		type form struct {
			Homes map[string][]*address
		}
		_, _ = validation.Validate(ctx, &form{})
	},
	func(*web.Request) {
		type Address struct {
			City string `json:"address.city"` // want `JSON name "address\.city" in naming\.Address\.address\.city contains validation path syntax; use a JSON name without dots or a literal \*`
		}
		type form struct {
			Address
			City string `json:"address.city"`
		}
		_, _ = validation.Validate(ctx, &form{})
	},
	// The framework takes an embedded struct that reads text as a scalar, and
	// its field as the form's.
	func(*web.Request) {
		type form struct {
			Name         string
			shared.Zoned // want `JSON name "time\.zone" in naming\.form\.time\.zone contains validation path syntax; use a JSON name without dots or a literal \*`
		}
		_, _ = validation.Validate(ctx, &form{})
	},
	func(r *web.Request) {
		type form struct {
			Home shared.Placed // want `JSON name "address\.city" in shared\.Placed\.address\.city contains validation path syntax; use a JSON name without dots or a literal \*`
			Work shared.Placed
		}
		_, _ = r.Validate[form]()
	},
	func(*web.Request) {
		_, _ = validation.Validate(ctx, &shared.Located{}) // want `JSON name "address\.city" in shared\.Located\.address\.city contains validation path syntax; use a JSON name without dots or a literal \*`
	},

	// Two fields of the name come before the name itself, and so does what a
	// field before it holds.
	func(*web.Request) {
		type form struct {
			City string `json:"address.city"`
			Town string `json:"address.city"` // want `struct naming\.form has multiple fields with JSON name "address\.city"; rename one or tag it json:"-"`
		}
		_, _ = validation.Validate(ctx, &form{})
	},
	func(*web.Request) {
		type line struct {
			Name  string
			Title string `json:"Name"` // want `struct naming\.line has multiple fields with JSON name "Name"; rename one or tag it json:"-"`
		}
		type form struct {
			Line line
			City string `json:"address.city"`
		}
		_, _ = validation.Validate(ctx, &form{})
	},
	func(*web.Request) {
		type line struct {
			Name  string
			Title string `json:"Name"`
		}
		type form struct {
			City string `json:"address.city"` // want `JSON name "address\.city" in naming\.form\.address\.city contains validation path syntax; use a JSON name without dots or a literal \*`
			Line line
		}
		_, _ = validation.Validate(ctx, &form{})
	},
	// A call of web.Request looks for two fields of one name in the whole form
	// first.
	func(r *web.Request) {
		type line struct {
			Name  string
			Title string `json:"Name"` // want `struct naming\.line has multiple fields with JSON name "Name"; rename one or tag it json:"-"`
		}
		type form struct {
			City string `json:"address.city"`
			Line line
		}
		_, _ = r.Validate[form]()
	},

	// validation.Validate goes to no struct that input can't name.
	func(*web.Request) {
		type form struct {
			shared.Placed `json:"-"`
			Places        map[int]shared.Placed
			home          shared.Placed
		}
		_ = form{}.home
		_, _ = validation.Validate(ctx, &form{})
	},
}
