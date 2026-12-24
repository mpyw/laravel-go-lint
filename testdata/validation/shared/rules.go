package shared

import (
	"context"

	"go.laravel.com/validation"
	"go.laravel.com/web"
)

// The types below have a Rules method, most with a signature that the
// framework can't call.

// Listed gives a list of rules.
type Listed struct {
	Count int
}

// Rules gives another type than validation.Rules.
func (*Listed) Rules() []validation.Rule { return nil }

// Requested has the method that web.Request calls.
type Requested struct {
	Count int
}

// Rules is refused by validation.Validate.
func (*Requested) Rules(*web.Request) (validation.Rules, error) { return validation.Rules{}, nil }

// Counted takes a number.
type Counted struct {
	Count int
}

// Rules has a parameter.
func (*Counted) Rules(int) validation.Rules { return validation.Rules{} }

// Counting gives an error too.
type Counting struct {
	Count int
}

// Rules has two results.
func (*Counting) Rules() (validation.Rules, error) { return validation.Rules{}, nil }

// Valued has a value receiver.
type Valued struct {
	Count int
}

// Rules gives another type than validation.Rules.
func (Valued) Rules() []validation.Rule { return nil }

// Pointed gives a pointer.
type Pointed struct {
	Count int
}

// Rules gives another type than validation.Rules.
func (*Pointed) Rules() *validation.Rules { return nil }

// Failing gives an error alone.
type Failing struct {
	Count int
}

// Rules gives another type than validation.Rules.
func (*Failing) Rules() error { return nil }

// Silent gives nothing.
type Silent struct {
	Count int
}

// Rules has no result.
func (Silent) Rules() {}

// Listing takes any number of names.
type Listing struct {
	Count int
}

// Rules has a variadic parameter.
func (*Listing) Rules(...string) validation.Rules { return validation.Rules{} }

// Asking takes the request, and gives no error.
type Asking struct {
	Count int
}

// Rules has one result.
func (*Asking) Rules(*web.Request) validation.Rules { return validation.Rules{} }

// Telling takes the request, and gives an error of the wrong type.
type Telling struct {
	Count int
}

// Rules has a second result that isn't an error.
func (*Telling) Rules(*web.Request) (validation.Rules, *web.Error) { return validation.Rules{}, nil }

// Waiting takes a context.
type Waiting struct {
	Count int
}

// Rules has a parameter that isn't the request.
func (*Waiting) Rules(context.Context) (validation.Rules, error) { return validation.Rules{}, nil }

// Paired takes the request and a name.
type Paired struct {
	Count int
}

// Rules has two parameters.
func (*Paired) Rules(*web.Request, string) (validation.Rules, error) { return validation.Rules{}, nil }

// Filter is generic.
type Filter[T any] struct {
	Value T
}

// Rules gives another type than validation.Rules.
func (*Filter[T]) Rules() []T { return nil }

// Chosen has a generic method, which reflection doesn't find.
type Chosen struct {
	Count int
}

// Rules is generic.
func (*Chosen) Rules[T any]() []validation.Rule { return nil }

// Written has a field in place of the method.
type Written struct {
	Rules []string
}

// Noted reads text.
type Noted struct {
	Count int
}

// UnmarshalText reads a note.
func (*Noted) UnmarshalText([]byte) error { return nil }

// Rules gives another type than validation.Rules.
func (*Noted) Rules() []validation.Rule { return nil }

// Address is a part of a form.
type Address struct {
	City string `json:"city"`
}

// Rules gives another type than validation.Rules.
func (*Address) Rules() []validation.Rule { return nil }

// Order holds a venue.
type Order struct {
	Venue Venue
}

// Venue is a part of an order.
type Venue struct {
	City string
}

// Rules gives another type than validation.Rules.
func (*Venue) Rules() []validation.Rule { return nil }

// Base is embedded in a form.
type Base struct {
	Name string
}

// Rules gives another type than validation.Rules.
func (*Base) Rules() []validation.Rule { return nil }

// Root is another.
type Root struct {
	Name string
}

// Rules gives another type than validation.Rules.
func (*Root) Rules() []validation.Rule { return nil }

// Trunk is another.
type Trunk struct {
	Name string
}

// Rules gives another type than validation.Rules.
func (*Trunk) Rules() []validation.Rule { return nil }

// Stem is another.
type Stem struct {
	Name string
}

// Rules gives another type than validation.Rules.
func (*Stem) Rules() []validation.Rule { return nil }

// Leaf is another.
type Leaf struct {
	Name string
}

// Rules gives another type than validation.Rules.
func (*Leaf) Rules() []validation.Rule { return nil }

// Knot is another.
type Knot struct {
	Name string
}

// Rules gives another type than validation.Rules.
func (*Knot) Rules() []validation.Rule { return nil }

// Loop embeds itself.
type Loop struct {
	*Loop
}

// Hiding has a Rules method that hides Root's.
type Hiding struct {
	Root
}

// Rules is a method that the framework calls.
func (*Hiding) Rules() validation.Rules { return validation.Rules{} }

// Good has a Rules method that the framework calls.
type Good struct {
	Count int
}

// Rules is a method that the framework calls.
func (*Good) Rules() validation.Rules { return validation.Rules{} }

// Hidden has a method that hides Good's.
type Hidden struct {
	Good
}

// Rules gives another type than validation.Rules.
func (*Hidden) Rules() []validation.Rule { return nil }

// Twice embeds two Rules methods at one depth, and so has none.
type Twice struct {
	Good
	Listed
}

// Lister is an interface with a Rules method that the framework refuses.
type Lister interface{ Rules() []validation.Rule }

// Replies has a list of its own type.
type Replies struct {
	Replies []Replies
}

// Rules gives another type than validation.Rules.
func (*Replies) Rules() []validation.Rule { return nil }

// Parcel holds a struct with the mistake too.
type Parcel struct {
	Venue Venue
}

// Rules gives another type than validation.Rules.
func (*Parcel) Rules() []validation.Rule { return nil }

// Tagged has a misplaced Sometimes too.
type Tagged struct {
	Tags []validation.Sometimes[string]
}

// Rules gives another type than validation.Rules.
func (*Tagged) Rules() []validation.Rule { return nil }

// Doubled has two fields of one name too.
type Doubled struct {
	Name  string
	Title string `json:"Name"`
}

// Rules gives another type than validation.Rules.
func (*Doubled) Rules() []validation.Rule { return nil }

// Dotted has a name with path syntax too.
type Dotted struct {
	City string `json:"address.city"`
}

// Rules gives another type than validation.Rules.
func (*Dotted) Rules() []validation.Rule { return nil }

// Redoubled has two fields of one name too.
type Redoubled struct {
	Name  string
	Title string `json:"Name"`
}

// Rules gives another type than validation.Rules.
func (*Redoubled) Rules() []validation.Rule { return nil }

// Starred has a name with path syntax too.
type Starred struct {
	All string `json:"*"`
}

// Rules gives another type than validation.Rules.
func (*Starred) Rules() []validation.Rule { return nil }

// Allowed has an Authorize method that web.Request calls.
type Allowed struct {
	Count int
}

// Authorize lets everyone in.
func (*Allowed) Authorize(*web.Request) error { return nil }

// Rules gives another type than validation.Rules.
func (*Allowed) Rules() []validation.Rule { return nil }

// Guarded has one that it refuses.
type Guarded struct {
	Count int
}

// Authorize lets everyone in.
func (*Guarded) Authorize() error { return nil }

// Rules gives another type than validation.Rules.
func (*Guarded) Rules() []validation.Rule { return nil }

// Judged has one that gives no error.
type Judged struct {
	Count int
}

// Authorize lets everyone in.
func (*Judged) Authorize(*web.Request) bool { return true }

// Rules gives another type than validation.Rules.
func (*Judged) Rules() []validation.Rule { return nil }

// Waved has one with two results.
type Waved struct {
	Count int
}

// Authorize lets everyone in.
func (*Waved) Authorize(*web.Request) (error, bool) { return nil, true }

// Rules gives another type than validation.Rules.
func (*Waved) Rules() []validation.Rule { return nil }

// Named has one that takes a context.
type Named struct {
	Count int
}

// Authorize lets everyone in.
func (*Named) Authorize(context.Context) error { return nil }

// Rules gives another type than validation.Rules.
func (*Named) Rules() []validation.Rule { return nil }

// Thread has one, and holds more of its type, whose method web.Request refuses.
type Thread struct {
	Replies []Thread
}

// Authorize lets everyone in.
func (*Thread) Authorize(*web.Request) error { return nil }

// Rules gives another type than validation.Rules.
func (*Thread) Rules() []validation.Rule { return nil }

// Permitted has a field in place of the method.
type Permitted struct {
	Authorize bool
}

// Rules gives another type than validation.Rules.
func (*Permitted) Rules() []validation.Rule { return nil }

// Gate has an Authorize method alone.
type Gate struct {
	Count int
}

// Authorize lets everyone in.
func (*Gate) Authorize(*web.Request) error { return nil }

// Gated embeds one by a pointer that is nil.
type Gated struct {
	*Gate
}

// Rules gives another type than validation.Rules.
func (*Gated) Rules() []validation.Rule { return nil }

// Regated hides it with its own.
type Regated struct {
	*Gate
}

// Authorize lets everyone in.
func (*Regated) Authorize(*web.Request) error { return nil }

// Rules gives another type than validation.Rules.
func (*Regated) Rules() []validation.Rule { return nil }

// Barred embeds one by value, which web.Request runs.
type Barred struct {
	Gate
}

// Rules gives another type than validation.Rules.
func (*Barred) Rules() []validation.Rule { return nil }

// Bolted embeds a struct that embeds one by a pointer that is nil.
type Bolted struct {
	Gated
}

// Rules gives another type than validation.Rules.
func (*Bolted) Rules() []validation.Rule { return nil }

// Crate has no Authorize method.
type Crate struct {
	Count int
}

// Carried embeds one by a pointer that is nil.
type Carried struct {
	*Crate
}

// Rules gives another type than validation.Rules.
func (*Carried) Rules() []validation.Rule { return nil }

// Grant is an interface with an Authorize method that web.Request calls.
type Grant interface {
	Authorize(*web.Request) error
}

// Granted embeds one that is nil.
type Granted struct {
	Grant
}

// Rules gives another type than validation.Rules.
func (*Granted) Rules() []validation.Rule { return nil }

// Inner holds a Gate that isn't embedded in the form.
type Inner struct {
	Gates map[string][]*Gate
}

// Rules gives another type than validation.Rules.
func (*Inner) Rules() []validation.Rule { return nil }

// Skipping embeds a struct that input can't name, with two fields of one name.
type Skipping struct {
	Clashing `json:"-"`
}

// Rules gives another type than validation.Rules.
func (*Skipping) Rules() []validation.Rule { return nil }

// Covering hides both of them, but web.Request looks at the embedded struct too.
type Covering struct {
	Name string
	Crossing
}

// Rules gives another type than validation.Rules.
func (*Covering) Rules() []validation.Rule { return nil }

// Clashing has two fields of one name.
type Clashing struct {
	Name  string
	Title string `json:"Name"`
}

// Crossing has two fields of one name too.
type Crossing struct {
	Name  string
	Title string `json:"Name"`
}

// Calling has a field that input can't bind to.
type Calling struct {
	Then func()
}

// Rules gives another type than validation.Rules.
func (*Calling) Rules() []validation.Rule { return nil }

// Reading has an interface.
type Reading struct {
	From interface{ Read() }
}

// Rules gives another type than validation.Rules.
func (*Reading) Rules() []validation.Rule { return nil }

// Imagined has a complex number.
type Imagined struct {
	Value complex128
}

// Rules gives another type than validation.Rules.
func (*Imagined) Rules() []validation.Rule { return nil }

// Cased has the transform tags that the framework takes, and fields of any
// type that input can bind to.
type Cased struct {
	Email  string                                   `transform:"lowercase"`
	Codes  []Label                                  `transform:"uppercase"`
	Name   validation.Sometimes[map[string]*string] `transform:"lowercase"`
	Any    any
	Counts map[int]func()
	Photo  *web.Upload
	Self   *Cased
	Next   validation.Sometimes[*Cased]
	Parser Parser
	Stamps []Stamp
}

// Parser is a function type that reads text.
type Parser func()

// UnmarshalText reads what to parse.
func (*Parser) UnmarshalText([]byte) error { return nil }

// Stamp reads text, so that input binds to none of its fields.
type Stamp struct {
	Then func()
}

// UnmarshalText reads a stamp.
func (*Stamp) UnmarshalText([]byte) error { return nil }

// Label is text.
type Label string

// Rules gives another type than validation.Rules.
func (*Cased) Rules() []validation.Rule { return nil }

// Retitled has a transform tag that isn't known.
type Retitled struct {
	Name string `transform:"title"`
}

// Rules gives another type than validation.Rules.
func (*Retitled) Rules() []validation.Rule { return nil }

// Recased has one on a field that isn't text.
type Recased struct {
	Count int `transform:"lowercase"`
}

// Rules gives another type than validation.Rules.
func (*Recased) Rules() []validation.Rule { return nil }

// Moved has one on a field that reads text itself.
type Moved struct {
	Code Code `transform:"lowercase"`
}

// Rules gives another type than validation.Rules.
func (*Moved) Rules() []validation.Rule { return nil }

// Code reads text.
type Code string

// UnmarshalText reads a code.
func (*Code) UnmarshalText([]byte) error { return nil }

// Branch holds a tree, which the framework walks until its stack overflows.
type Branch struct {
	Tree Tree
}

// Rules gives another type than validation.Rules.
func (*Branch) Rules() []validation.Rule { return nil }

// Tree is a list of itself.
type Tree []Tree

// Scopes isn't a struct, so that its method is that of the form that embeds it.
type Scopes []string

// Rules gives another type than validation.Rules.
func (Scopes) Rules() []validation.Rule { return nil }
