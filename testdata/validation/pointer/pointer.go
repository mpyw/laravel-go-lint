// Package pointer holds the cases of field pointers that validation.For
// refuses, which the validationrule analyzer reports. The oracle runs each case
// of Refused, Outside, Rules, and Taken, given a request without input, and
// holds its panic to the case's want.
package pointer

import (
	"context"
	"net/url"
	"time"

	"go.laravel.com/date"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"
)

// yes is a condition that the analyzer can't read.
var yes = true

type order struct {
	Title    string `json:"title"`
	Notes    string `json:"notes"`
	Copies   int
	Tags     []string
	Extra    []any
	StartsAt time.Time
	EndsAt   time.Time
	Due      date.Date
	Discount validation.Sometimes[string]
	Shipping parcel `json:"shipping"`
	Internal string `json:"-"`
	Draft    parcel `json:"-"`
	secret   string
	Base
	Outer
}

// Base is embedded.
type Base struct {
	Slug string `json:"slug"`
}

// Outer holds a Base deeper than order does, so that order's hides it.
type Outer struct{ Base }

type parcel struct {
	Weight int   `json:"weight"`
	Fee    money `json:"fee"`
	note   string
}

// money reads text, so the framework takes it as one value.
type money struct{ Cents int }

// UnmarshalText reads an amount.
func (*money) UnmarshalText([]byte) error { return nil }

// priced embeds two structs, each of which starts with a value that reads
// text. Only one of the values is a struct.
type priced struct {
	Cost
	Label
}

// Cost is embedded.
type Cost struct{ Total money }

// Label is embedded.
type Label struct{ Code code }

type code string

// UnmarshalText reads a code.
func (*code) UnmarshalText([]byte) error { return nil }

// booking starts with a time, further in.
type booking struct {
	Period
	Slot
}

// Period is embedded.
type Period struct{ StartsAt, EndsAt time.Time }

// Slot is embedded. The field before the time takes no place.
type Slot struct {
	Open struct{}
	At   time.Time
}

type dotted struct {
	City    string  `json:"address.city"`
	Any     string  `json:"*"`
	Contact contact `json:"billing.contact"`
	Plain   contact `json:"plain"`
}

type contact struct {
	Email string `json:"email"`
	Phone string `json:"phone.home"`
}

type checkout struct {
	Note     string  `json:"note"`
	Billing  *person `json:"billing"`
	Shipping *person `json:"shipping"`
	Place    spot    `json:"place"`
	Guests   *int
	agent    *agent
}

type person struct {
	Name string `json:"name"`
	Home *house `json:"home"`
}

type house struct{ Number int }

type spot struct {
	Map *atlas `json:"map"`
}

type atlas struct{ Scale int }

type agent struct {
	Code  string
	Level int
}

// lent has pointers to structs that take no Rules method, or whose source the user
// can't change.
type lent struct {
	Note  string
	Payer *payer
	Boxed *crated[int]
	Price *money
	Site  *url.URL
	Place *struct{ City string }
}

// payer has rules.
type payer struct {
	Name  string
	Email string
	Phone string
}

// Rules gives the rules of a payer.
func (p *payer) Rules() validation.Rules {
	return validation.For(p, rule.Field(&p.Name, rule.Required))
}

type crated[T any] struct {
	Value T
	Count int8
}

// limit is one that any function can use.
var limit = 3

// Refused are pointers to a part of the form, or of what it points to, that
// isn't a field that input can name.
var Refused = []func(r *web.Request){
	// A form declared in a function is named as any other.
	func(*web.Request) {
		type form struct {
			Title  string
			secret string
		}
		var f form
		_ = validation.For(&f, rule.Field(&f.secret, rule.Required)) // want `field pointer of type \*string on pointer\.form refers to an unexported or json:"-" field`
	},
	func(*web.Request) {
		var f order
		_ = validation.For(&f, rule.Field(&f.secret, rule.Required)) // want `field pointer of type \*string on pointer\.order refers to an unexported or json:"-" field`
	},
	func(*web.Request) {
		f := &order{}
		_ = validation.For(f, rule.Field(&f.secret, rule.Required)) // want `field pointer of type \*string on pointer\.order refers to an unexported or json:"-" field`
	},
	func(*web.Request) {
		var f order
		_ = validation.For(&f, rule.Field(&f.Internal, rule.Required)) // want `field pointer of type \*string on pointer\.order refers to an unexported or json:"-" field`
	},
	func(*web.Request) {
		var f order
		_ = validation.For(&f, rule.Field(&f.Draft.Weight, rule.Required)) // want `field pointer of type \*int on pointer\.order refers to an unexported or json:"-" field`
	},
	func(*web.Request) {
		var f order
		_ = validation.For(&f, rule.Field(&f.Shipping.note, rule.Required)) // want `field pointer of type \*string on pointer\.order refers to an unexported or json:"-" field`
	},
	// An embedded struct is no field, and hides the fields of the same names
	// further in.
	func(*web.Request) {
		var f order
		_ = validation.For(&f, rule.Field(&f.Base, rule.Required)) // want `field pointer of type \*pointer\.Base on pointer\.order refers to an unexported or json:"-" field`
	},
	func(*web.Request) {
		var f order
		_ = validation.For(&f, rule.Field(&f.Outer.Slug, rule.Required)) // want `field pointer of type \*string on pointer\.order refers to an unexported or json:"-" field`
	},
	func(*web.Request) {
		var f order
		_ = validation.For(&f, rule.Field(&f.Discount.Value, rule.Required)) // want `field pointer of type \*string on pointer\.order refers to an unexported or json:"-" field`
	},
	func(*web.Request) {
		var f order
		_ = validation.For(&f, rule.Field(&f, rule.Required)) // want `field pointer of type \*pointer\.order on pointer\.order refers to an unexported or json:"-" field`
	},

	// A part of a struct that input gives as text.
	func(*web.Request) {
		var f order
		_ = validation.For(&f, rule.Field(&f.Due.Year, rule.Required)) // want `cannot reference subfield inside scalar field pointer\.order\.Due \(date\.Date\); validate pointer\.order\.Due directly`
	},
	func(*web.Request) {
		var f order
		_ = validation.For(&f, rule.Field(&f.Shipping.Fee.Cents, rule.Required)) // want `cannot reference subfield inside scalar field pointer\.order\.shipping\.fee \(pointer\.money\); validate pointer\.order\.shipping\.fee directly`
	},
	func(*web.Request) {
		var f order
		_ = validation.For(&f, rule.Field(&f.Draft.Fee.Cents, rule.Required)) // want `field pointer of type \*int on pointer\.order refers to an unexported or json:"-" field`
	},

	// The framework goes by the address, which is that of the first field too.
	func(*web.Request) {
		var f priced
		_ = validation.For(&f, rule.Field(&f.Cost, rule.Required)) // want `cannot reference subfield inside scalar field pointer\.priced\.Total \(pointer\.money\); validate pointer\.priced\.Total directly`
	},
	func(*web.Request) {
		var f booking
		_ = validation.For(&f, rule.Field(&f.Period, rule.Required)) // want `cannot reference subfield inside scalar field pointer\.booking\.StartsAt \(time\.Time\); validate pointer\.booking\.StartsAt directly`
	},
	func(*web.Request) {
		var f booking
		_ = validation.For(&f, rule.Field(&f, rule.Required)) // want `cannot reference subfield inside scalar field pointer\.booking\.StartsAt \(time\.Time\); validate pointer\.booking\.StartsAt directly`
	},
	func(*web.Request) {
		var f booking
		_ = validation.For(&f, rule.Field(&f.Slot, rule.Required)) // want `cannot reference subfield inside scalar field pointer\.booking\.At \(time\.Time\); validate pointer\.booking\.At directly`
	},
	func(*web.Request) {
		var f priced
		_ = validation.For(&f, rule.Field(&f.Label, rule.Required)) // want `field pointer of type \*pointer\.Label on pointer\.priced refers to an unexported or json:"-" field`
	},

	// A name that rules can't be found by.
	func(*web.Request) {
		var f dotted
		_ = validation.For(&f, rule.Field(&f.City, rule.Required)) // want `JSON name "address\.city" in pointer\.dotted\.address\.city contains validation path syntax; use a JSON name without dots or a literal \*`
	},
	func(*web.Request) {
		var f dotted
		_ = validation.For(&f, rule.Field(&f.Any, rule.Required)) // want `JSON name "\*" in pointer\.dotted\.\* contains validation path syntax; use a JSON name without dots or a literal \*`
	},
	func(*web.Request) {
		var f dotted
		_ = validation.For(&f, rule.Field(&f.Contact.Email, rule.Required)) // want `JSON name "billing\.contact" in pointer\.dotted\.billing\.contact\.email contains validation path syntax; use a JSON name without dots or a literal \*`
	},
	func(*web.Request) {
		var f dotted
		_ = validation.For(&f, rule.Field(&f.Contact.Phone, rule.Required)) // want `JSON name "phone\.home" in pointer\.dotted\.billing\.contact\.phone\.home contains validation path syntax; use a JSON name without dots or a literal \*`
	},

	// What an embedded pointer leads to holds no such field.
	func(*web.Request) {
		f := stamped{Stamp: &Stamp{}}
		_ = validation.For(&f, rule.Field(&f.secret, rule.Required)) // want `field pointer of type \*int on pointer\.stamped refers to an unexported or json:"-" field`
	},
	func(*web.Request) {
		f := covered{Cover: &Cover{}}
		_ = validation.For(&f, rule.Field(&f.secret, rule.Required)) // want `field pointer of type \*int on pointer\.covered refers to an unexported or json:"-" field`
	},

	// Past a field that is a pointer. When it is nil, the program panics in
	// Go's words, before the framework gets the rules.
	func(*web.Request) {
		f := checkout{Billing: &person{}}
		_ = validation.For(&f, rule.Field(&f.Billing.Name, rule.Required)) // want `cannot reference a field through pointer field pointer\.checkout\.billing; define rules on pointer\.person or guard with rule\.When(?<hint> \(give pointer\.person a Rules method with these rules\))$`
	},
	func(*web.Request) {
		f := &checkout{Place: spot{Map: &atlas{}}}
		_ = validation.For(f, rule.Field(&f.Place.Map.Scale, rule.Required)) // want `cannot reference a field through pointer field pointer\.checkout\.place\.map; define rules on pointer\.atlas or guard with rule\.When(?<hint> \(give pointer\.atlas a Rules method with these rules\))$`
	},
	// The rules can go to another function.
	func(*web.Request) {
		f := checkout{Billing: &person{}}
		_ = validation.For(&f, rule.Field(&f.Billing.Name, rule.When(true, rule.Required.Message("Who?"), rule.Max(limit)))) // want `cannot reference a field through pointer field pointer\.checkout\.billing; define rules on pointer\.person or guard with rule\.When(?<hint> \(give pointer\.person a Rules method with these rules\))$`
	},
	// They can't, or say something else there.
	func(*web.Request) {
		f, most := checkout{Billing: &person{}}, 3
		_ = validation.For(&f, rule.Field(&f.Billing.Name, rule.Required, rule.Max(most))) // want `cannot reference a field through pointer field pointer\.checkout\.billing; define rules on pointer\.person or guard with rule\.When$`
	},
	func(*web.Request) {
		f := checkout{Billing: &person{}}
		_ = validation.For(&f, rule.Field(&f.Billing.Name, rule.Same(&f.Note))) // want `cannot reference a field through pointer field pointer\.checkout\.billing; define rules on pointer\.person or guard with rule\.When$`
	},
	func(*web.Request) {
		f := checkout{Billing: &person{}}
		_ = validation.For(&f, rule.Field(&f.Note, rule.Same(&f.Billing.Name))) // want `cannot reference a field through pointer field pointer\.checkout\.billing; define rules on pointer\.person or guard with rule\.When$`
	},
	// The struct has rules, has type arguments, is one value to input, is another
	// module's, or can have no method.
	func(*web.Request) {
		f := lent{Payer: &payer{}}
		_ = validation.For(&f, rule.Field(&f.Payer.Name, rule.Required)) // want `cannot reference a field through pointer field pointer\.lent\.Payer; define rules on pointer\.payer or guard with rule\.When$`
	},
	func(*web.Request) {
		f := lent{Boxed: &crated[int]{}}
		_ = validation.For(&f, rule.Field(&f.Boxed.Count, rule.Required)) // want `cannot reference a field through pointer field pointer\.lent\.Boxed; define rules on pointer\.crated\[int\] or guard with rule\.When$`
	},
	func(*web.Request) {
		f := lent{Price: &money{}}
		_ = validation.For(&f, rule.Field(&f.Price.Cents, rule.Required)) // want `cannot reference a field through pointer field pointer\.lent\.Price; define rules on pointer\.money or guard with rule\.When$`
	},
	func(*web.Request) {
		f := lent{Site: &url.URL{}}
		_ = validation.For(&f, rule.Field(&f.Site.ForceQuery, rule.Required)) // want `cannot reference a field through pointer field pointer\.lent\.Site; define rules on url\.URL or guard with rule\.When$`
	},
	func(*web.Request) {
		type gift struct{ Wrapped bool }
		type form struct{ Gift *gift }
		f := form{Gift: &gift{}}
		_ = validation.For(&f, rule.Field(&f.Gift.Wrapped, rule.Required)) // want `cannot reference a field through pointer field pointer\.form\.Gift; define rules on pointer\.gift or guard with rule\.When$`
	},
	// A struct without a name has no methods.
	func(*web.Request) {
		f := lent{Place: &struct{ City string }{}}
		_ = validation.For(&f, rule.Field(&f.Place.City, rule.Required)) // want `cannot reference a field through pointer field pointer\.lent\.Place; define rules on struct \{ City string \} or guard with rule\.When(?<hint> \(declare that struct as a type, with a Rules method that gives these rules\))$`
	},
	// The framework knows only the pointers of the fields it reads.
	func(*web.Request) {
		f := checkout{Billing: &person{Home: &house{}}}
		_ = validation.For(&f, rule.Field(&f.Billing.Home.Number, rule.Required)) // want `field pointer of type \*int does not point to a field of pointer\.checkout \(pass pointers to fields of the struct given to validation\.For\)`
	},
	func(*web.Request) {
		f := checkout{agent: &agent{}}
		_ = validation.For(&f, rule.Field(&f.agent.Code, rule.Required)) // want `field pointer of type \*string does not point to a field of pointer\.checkout \(pass pointers to fields of the struct given to validation\.For\)`
	},
	func(*web.Request) {
		f := checkout{agent: &agent{}}
		_ = validation.For(&f, rule.Field(&f.agent.Level, rule.Required)) // want `field pointer of type \*int does not point to a field of pointer\.checkout \(pass pointers to fields of the struct given to validation\.For\)`
	},
}

type user struct {
	Name  string
	Email string
}

// request holds a form.
type request struct {
	Form  order
	Trace string
}

// Outside are pointers to another variable, or to a part of one.
var Outside = []func(r *web.Request){
	// Two variables of one type.
	func(*web.Request) {
		var f, other order
		_ = validation.For(&f, rule.Field(&other.Title, rule.Required)) // want `field pointer of type \*string does not point to a field of pointer\.order \(pass pointers to fields of the struct given to validation\.For\)`
	},
	func(*web.Request) {
		var f order
		title := "hello"
		_ = validation.For(&f, rule.Field(&title, rule.Required)) // want `field pointer of type \*string does not point to a field of pointer\.order \(pass pointers to fields of the struct given to validation\.For\)`
	},
	// The types show that the form is no part of the variable, and the other
	// way around.
	func(*web.Request) {
		f := &order{}
		var u user
		_ = validation.For(f, rule.Field(&u.Email, rule.Required)) // want `field pointer of type \*string does not point to a field of pointer\.order \(pass pointers to fields of the struct given to validation\.For\)`
	},
	func(*web.Request) {
		f, u := &order{}, &user{}
		_ = validation.For(f, rule.Field(&u.Email, rule.Required)) // want `field pointer of type \*string does not point to a field of pointer\.order \(pass pointers to fields of the struct given to validation\.For\)`
	},
	func(*web.Request) {
		var f order
		u := &user{}
		_ = validation.For(&f, rule.Field(&u.Email, rule.Required)) // want `field pointer of type \*string does not point to a field of pointer\.order \(pass pointers to fields of the struct given to validation\.For\)`
	},
	func(*web.Request) {
		f := &order{}
		title := "hello"
		_ = validation.For(f, rule.Field(&title, rule.Required)) // want `field pointer of type \*string does not point to a field of pointer\.order \(pass pointers to fields of the struct given to validation\.For\)`
	},
	// The variable that points to the form is no part of it.
	func(*web.Request) {
		f := &order{}
		_ = validation.For(f, rule.Field(&f, rule.Required)) // want `field pointer of type \*\*pointer\.order does not point to a field of pointer\.order \(pass pointers to fields of the struct given to validation\.For\)`
	},
	// The form is a part of r, but not of r.Trace.
	func(*web.Request) {
		r := &request{}
		f := &r.Form
		_ = validation.For(f, rule.Field(&r.Trace, rule.Required)) // want `field pointer of type \*string does not point to a field of pointer\.order \(pass pointers to fields of the struct given to validation\.For\)`
	},
	func(*web.Request) {
		var r request
		_ = validation.For(&r.Form, rule.Field(&r.Trace, rule.Required)) // want `field pointer of type \*string does not point to a field of pointer\.order \(pass pointers to fields of the struct given to validation\.For\)`
	},
	func(r *web.Request) {
		var f, other user
		_ = r.ValidateInto(&f, rule.Field(&other.Name, rule.Required)) // want `field pointer of type \*string does not point to a field of pointer\.user \(pass pointers to fields of the struct given to validation\.For\)`
	},
}

// Rules are the rules that take a pointer to another field.
var Rules = []func(r *web.Request){
	func(*web.Request) {
		var f order
		_ = validation.For(&f, rule.Field(&f.Title, rule.Required, rule.Same(&f.secret))) // want `field pointer of type \*string on pointer\.order refers to an unexported or json:"-" field`
	},
	func(*web.Request) {
		var f, other order
		_ = validation.For(&f, rule.Field(&f.StartsAt, rule.Before(&other.EndsAt))) // want `field pointer of type \*time\.Time does not point to a field of pointer\.order \(pass pointers to fields of the struct given to validation\.For\)`
	},
	func(*web.Request) {
		var f, other order
		_ = validation.For(&f, rule.Field(&f.Copies, rule.GTE(&other.Copies).Message("Too few."))) // want `field pointer of type \*int does not point to a field of pointer\.order \(pass pointers to fields of the struct given to validation\.For\)`
	},
	func(*web.Request) {
		var f, other order
		_ = validation.For(&f, rule.Field(&f.Title, rule.Message(rule.Different(&other.Title), "Wrong."))) // want `field pointer of type \*string does not point to a field of pointer\.order \(pass pointers to fields of the struct given to validation\.For\)`
	},

	// The framework gets the rules of a When whose condition is true.
	func(*web.Request) {
		var f, other order
		_ = validation.For(&f, rule.Field(&f.Title, rule.When(yes, rule.Same(&other.Title)))) // want `field pointer of type \*string does not point to a field of pointer\.order \(pass pointers to fields of the struct given to validation\.For\)`
	},
	func(*web.Request) {
		var f, other order
		_ = validation.For(&f, rule.Field(&f.Title, rule.When(false, rule.Same(&other.Title))))
	},

	// The rules of the items of a list are read too, also when the framework
	// doesn't know their type.
	func(*web.Request) {
		var f, other order
		_ = validation.For(&f, rule.Field(&f.Tags, rule.Each(rule.Different(&other.Title)))) // want `field pointer of type \*string does not point to a field of pointer\.order \(pass pointers to fields of the struct given to validation\.For\)`
	},
	func(*web.Request) {
		var f, other order
		_ = validation.For(&f, rule.Field(&f.Extra, rule.Each(rule.Each(rule.Each(rule.Different(&other.Title)))))) // want `field pointer of type \*string does not point to a field of pointer\.order \(pass pointers to fields of the struct given to validation\.For\)`
	},
	// The framework never gets to the rules in an Each that it refuses.
	func(*web.Request) {
		var f, other order
		_ = validation.For(&f, rule.Field(&f.Title, rule.Each(rule.Different(&other.Title)))) // want `rule\.Each on pointer\.order\.title requires a slice, array, or map field, not string$`
	},

	// The framework looks up the field first. The rule's pointer is reported
	// too, since the framework panics on it once the field is right.
	func(*web.Request) {
		var f, other order
		_ = validation.For(&f,
			rule.Field(&f.secret, // want `field pointer of type \*string on pointer\.order refers to an unexported or json:"-" field`
				rule.GT(&other.Copies)), // want `field pointer of type \*int does not point to a field of pointer\.order \(pass pointers to fields of the struct given to validation\.For\)`
		)
	},
	// An Each on it isn't: whether it is right depends on the field.
	func(*web.Request) {
		var f, other order
		_ = validation.For(&f, rule.Field(&f.secret, rule.Each(rule.GT(&other.Copies)))) // want `field pointer of type \*string on pointer\.order refers to an unexported or json:"-" field`
	},

	func(*web.Request) {
		var f order
		_ = validation.For(&f,
			rule.Field(&f.Title, rule.Different(&f.Notes)),
			rule.Field(&f.EndsAt, rule.After(&f.StartsAt), rule.After(time.Now())),
			rule.Field(&f.Due, rule.When(yes, rule.AfterOrEqual(&f.Notes).Message("Too early."))),
			rule.Field(&f.Shipping.Weight, rule.LTE(&f.Copies)),
		)
	},
}

// holder points to a form.
type holder struct{ form *order }

// bare has the fields of parcel, without their tags.
type bare struct {
	Weight int
	Fee    money
	note   string
}

// stamped finds the fields of Stamp through a pointer.
type stamped struct {
	*Stamp
	Title  string
	Spare  Stamp `json:"-"`
	secret int
}

// Stamp is embedded by a pointer.
type Stamp struct {
	Owner string
	Agent *agent
}

// covered finds the field of Mark through a pointer, in a struct embedded in
// the one that it embeds.
type covered struct {
	*Cover
	Spare  Cover `json:"-"`
	secret int
}

// Cover is embedded by a pointer.
type Cover struct{ Mark }

// Mark is embedded in Cover.
type Mark struct{ Color string }

// looped holds itself, past a pointer that it embeds.
type looped struct {
	*Loop
	Name string
}

// Loop holds what embeds it.
type Loop struct{ Back looped }

// ruled is a form without a size.
type ruled struct{ Agreed struct{} }

// Taken are pointers to a field of the form that don't start from the form's
// variable, or that don't show its name. The framework takes each.
var Taken = []func(r *web.Request){
	func(*web.Request) {
		var f order
		s := &f.Shipping
		_ = validation.For(&f, rule.Field(&s.Weight, rule.Required))
	},
	func(*web.Request) {
		var f order
		b := (*bare)(&f.Shipping)
		_ = validation.For(&f, rule.Field(&b.Weight, rule.Required))
	},
	func(*web.Request) {
		var f order
		g := &f
		_ = validation.For(&f, rule.Field(&g.Title, rule.Required))
	},
	func(*web.Request) {
		var f order
		g := &f
		_ = validation.For(g, rule.Field(&f.Title, rule.Required))
	},
	func(*web.Request) {
		var r request
		f := &r.Form
		_ = validation.For(f, rule.Field(&r.Form.Title, rule.Same(&r.Form.Notes)))
	},
	func(*web.Request) {
		var r request
		_ = validation.For(&r.Form, rule.Field(&r.Form.Title, rule.Same(&r.Form.Notes)))
	},
	func(*web.Request) {
		var f order
		h := holder{&f}
		_ = validation.For(&f, rule.Field(&h.form.Title, rule.Required))
	},
	// An embedded pointer leads to the variable, and back into the form.
	func(*web.Request) {
		var s Stamp
		f := stamped{Stamp: &s}
		_ = validation.For(&f, rule.Field(&s.Owner, rule.Required))
	},
	func(*web.Request) {
		var f stamped
		f.Stamp = &f.Spare
		_ = validation.For(&f, rule.Field(&f.Spare.Owner, rule.Required))
	},
	func(*web.Request) {
		var f covered
		f.Cover = &f.Spare
		_ = validation.For(&f, rule.Field(&f.Spare.Color, rule.Required))
	},
	func(*web.Request) {
		var f looped
		_ = validation.For(&f, rule.Field(&f.Name, rule.Required))
	},
	// A field without a size.
	func(*web.Request) {
		var f ruled
		_ = validation.For(&f, rule.Field(&f.Agreed, rule.Same(&f.Agreed)))
	},
	// The struct that a field points to has the rules.
	func(*web.Request) {
		f := lent{Payer: &payer{}}
		_, _ = validation.Validate(context.Background(), &f, rule.Field(&f.Note, rule.Required))
	},
	// Rules that no form gets do nothing.
	func(*web.Request) {
		var f order
		_ = rule.Field(&f.secret, rule.Same(&f.Internal))
	},
}
