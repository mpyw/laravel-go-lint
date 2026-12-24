// Package shared holds forms that the fixtures of web give to a request. They
// are in a package of their own, so that a report on one is at the call.
package shared

import (
	"context"
	"errors"

	"go.laravel.com/validation"
	"go.laravel.com/web"
)

// Guard has an Authorize method that the framework calls.
type Guard struct {
	Token string
}

// Authorize lets everyone in.
func (Guard) Authorize(*web.Request) error { return nil }

// Desk has one with a pointer receiver.
type Desk struct {
	Clerk string
}

// Authorize lets everyone in.
func (*Desk) Authorize(*web.Request) error { return nil }

// Open has one that takes nothing.
type Open struct {
	Name string
}

// Authorize lets everyone in.
func (Open) Authorize() error { return nil }

// Shut has one that takes nothing.
type Shut struct {
	Name string
}

// Authorize lets everyone in.
func (Shut) Authorize() error { return nil }

// Ajar has one that takes nothing.
type Ajar struct {
	Name string
}

// Authorize lets everyone in.
func (Ajar) Authorize() error { return nil }

// Judged has one that gives no error.
type Judged struct {
	Name string
}

// Authorize lets everyone in.
func (*Judged) Authorize(*web.Request) bool { return true }

// Waved has one with two results.
type Waved struct {
	Name string
}

// Authorize lets everyone in.
func (*Waved) Authorize(*web.Request) (error, bool) { return nil, true }

// Named has one that takes a context.
type Named struct {
	Name string
}

// Authorize lets everyone in.
func (*Named) Authorize(context.Context) error { return nil }

// Many has one that takes any number of requests.
type Many struct {
	Name string
}

// Authorize lets everyone in.
func (*Many) Authorize(...*web.Request) error { return nil }

// Typed has one that gives an error type of its own.
type Typed struct {
	Name string
}

// Authorize lets everyone in.
func (*Typed) Authorize(*web.Request) *web.Error { return nil }

// Paired has one that takes more than the request.
type Paired struct {
	Name string
}

// Authorize lets everyone in.
func (*Paired) Authorize(*web.Request, string) error { return nil }

// Ruled has a Rules method that the framework can't call too.
type Ruled struct {
	Name string
}

// Authorize lets everyone in.
func (*Ruled) Authorize() error { return nil }

// Rules gives another type than validation.Rules.
func (*Ruled) Rules() []validation.Rule { return nil }

// Address embeds a struct with an Authorize method.
type Address struct {
	Guard
	City string
}

// Permitted has a field in place of the method.
type Permitted struct {
	Authorize bool
}

// Stamp reads text, and has an Authorize method.
type Stamp struct {
	At string
}

// UnmarshalText reads nothing.
func (*Stamp) UnmarshalText([]byte) error { return nil }

// Authorize lets everyone in.
func (Stamp) Authorize(*web.Request) error { return nil }

type guard struct {
	Key string
}

func (guard) Authorize(*web.Request) error { return nil }

type opening struct {
	Key string
}

func (opening) Authorize() error { return nil }

// Hiding embeds a struct that isn't exported.
type Hiding struct {
	guard
	Title string
}

// Pointing embeds a pointer to one.
type Pointing struct {
	*guard
	Title string
}

// Covering has a method of its own too.
type Covering struct {
	guard
	Title string
}

// Authorize lets everyone in.
func (*Covering) Authorize(*web.Request) error { return nil }

// Opened embeds a struct that isn't exported, whose method takes nothing.
type Opened struct {
	opening
	Title string
}

// Shelf embeds a pointer to its own type, and a type that isn't a struct.
type Shelf struct {
	*Shelf
	Stubs
}

// Stubs has a method that takes nothing.
type Stubs []string

// Authorize lets everyone in.
func (Stubs) Authorize() error { return nil }

type folder struct {
	*folder
	Title string
}

// Cabinet embeds a struct that embeds a pointer to its own type.
type Cabinet struct {
	folder
	Name string
}

// Policy is an interface with an Authorize method that the framework calls.
type Policy interface {
	Authorize(*web.Request) error
}

// BadPolicy is one with a method that it doesn't.
type BadPolicy interface {
	Authorize() error
}

type policy interface {
	Authorize(*web.Request) error
}

type badPolicy interface {
	Authorize() error
}

// Pleading embeds an interface that isn't exported, whose method takes nothing.
type Pleading struct {
	badPolicy
	Title string
}

// Asking embeds an interface that isn't exported.
type Asking struct {
	policy
	Title string
}

// Policed embeds an interface.
type Policed struct {
	Policy
	Title string
}

// Tokens isn't a struct.
type Tokens []string

// Authorize lets everyone in.
func (Tokens) Authorize(*web.Request) error { return nil }

// BadTokens has a method that takes nothing.
type BadTokens []string

// Authorize lets everyone in.
func (BadTokens) Authorize() error { return nil }

// Labels has no method.
type Labels []string

// Slips has a method that takes nothing.
type Slips []string

// Authorize lets everyone in.
func (Slips) Authorize() error { return nil }

type tokens []string

func (*tokens) Authorize(*web.Request) error { return nil }

// Listing embeds a type that isn't exported, and isn't a struct.
type Listing struct {
	tokens
	Title string
}

// Asked has fields for types that aren't structs, each with an Authorize method, and
// calls both.
type Asked struct {
	tokens tokens
	Tokens Tokens
}

// Authorize lets everyone in.
func (f *Asked) Authorize(r *web.Request) error {
	return errors.Join(f.tokens.Authorize(r), f.Tokens.Authorize(r))
}

// Vetted holds a struct whose method has another name, and calls it.
type Vetted struct {
	Desk Vetting
}

// Authorize lets everyone in.
func (f *Vetted) Authorize(r *web.Request) error { return f.Desk.Vet(r) }

// Vetting has a method that isn't called Authorize.
type Vetting struct {
	Clerk string
}

// Vet lets everyone in.
func (Vetting) Vet(*web.Request) error { return nil }

// Menu holds items, which have no Authorize method. Its own runs.
type Menu struct {
	Children []MenuItem
}

// Authorize lets everyone in.
func (*Menu) Authorize(*web.Request) error { return nil }

// MenuItem is what a menu holds.
type MenuItem struct {
	Label    string
	Children []MenuItem
}

// Limits isn't a struct, and has a Rules method too.
type Limits []string

// Authorize lets everyone in.
func (Limits) Authorize(*web.Request) error { return nil }

// Rules gives none.
func (Limits) Rules() validation.Rules { return validation.Rules{} }

// Leaning embeds a pointer to a type that isn't exported, and isn't a struct.
type Leaning struct {
	*tokens
	Title string
}

// Tagged embeds a struct that input names.
type Tagged struct {
	Guard `json:"guard"`
}

// Page is a generic form.
type Page[T any] struct {
	Items []T
}

// List is one with a method that takes nothing.
type List[T any] struct {
	Items []T
}

// Authorize lets everyone in.
func (*List[T]) Authorize() error { return nil }

// Sealed is one that embeds a struct with a method too.
type Sealed[T any] struct {
	Guard
	Value T
}

// Authorize lets everyone in.
func (*Sealed[T]) Authorize() error { return nil }

// Opaque is one whose method takes its type argument.
type Opaque[T any] struct {
	Value string
}

// Authorize lets everyone in.
func (*Opaque[T]) Authorize(T) error { return nil }

// Thread holds more of its type.
type Thread struct {
	Replies []Thread
}

// Authorize lets everyone in.
func (*Thread) Authorize(*web.Request) error { return nil }

// Folder embeds a pointer to its own type.
type Folder struct {
	*Folder
	Title string
}

// Calling has a field that input can't bind to, and a wrong method.
type Calling struct {
	Hook func()
}

// Authorize lets everyone in.
func (*Calling) Authorize() error { return nil }

// Cased has a tag that the framework refuses, and a wrong method.
type Cased struct {
	Name string `transform:"title"`
}

// Authorize lets everyone in.
func (*Cased) Authorize() error { return nil }

// Placed has a misplaced Sometimes, and a wrong method.
type Placed struct {
	Tags []validation.Sometimes[string]
}

// Authorize lets everyone in.
func (*Placed) Authorize() error { return nil }

// Doubled has two fields of one name, and a wrong method.
type Doubled struct {
	Name  string
	Title string `json:"Name"`
}

// Authorize lets everyone in.
func (*Doubled) Authorize() error { return nil }

// Doubling holds a struct with two fields of one name, and has a wrong method.
type Doubling struct {
	Line struct {
		Name  string
		Title string `json:"Name"`
	}
}

// Authorize lets everyone in.
func (*Doubling) Authorize() error { return nil }

// Knot is a pointer to itself.
type Knot *Knot

// Tied holds one, and has a wrong method.
type Tied struct {
	Knot Knot
}

// Authorize lets everyone in.
func (*Tied) Authorize() error { return nil }

// Tree is a list of its own type.
type Tree []Tree

// Planted holds one before a struct with an Authorize method.
type Planted struct {
	Tree  Tree
	Guard struct{ Guard }
}

// Rivals embeds two structs with an Authorize method, so it has none itself.
type Rivals struct {
	Guard
	Desk
}

// Office embeds a pointer to one.
type Office struct {
	*Desk
	City string
}

// Floor embeds a struct that does.
type Floor struct {
	Office
	Level int
}

// Keyring is a generic struct with an Authorize method.
type Keyring[T any] struct {
	Keys []T
}

// Authorize lets everyone in.
func (Keyring[T]) Authorize(*web.Request) error { return nil }

// Cart is a generic form that embeds a pointer to a struct with one.
type Cart[T any] struct {
	Items []T
	*Desk
}

// Vouched has a method of its own too, which gets a copy of the form.
type Vouched struct {
	*Desk
	Title string
}

// Authorize lets everyone in.
func (Vouched) Authorize(*web.Request) error { return nil }

// Filling has one that sets the pointer.
type Filling struct {
	*Desk
	Title string
}

// Authorize lets everyone in.
func (f *Filling) Authorize(*web.Request) error {
	f.Desk = &Desk{}

	return nil
}

// Overseen has one that sets the pointer of a struct that it embeds.
type Overseen struct {
	Office
	Title string
}

// Authorize lets everyone in.
func (f *Overseen) Authorize(*web.Request) error {
	f.Desk = &Desk{}

	return nil
}

// Idle has one that doesn't set the pointer.
type Idle struct {
	*Desk
	Title string
}

// Authorize lets everyone in.
func (*Idle) Authorize(*web.Request) error { return nil }
