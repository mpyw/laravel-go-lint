package untext

import (
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"example.com/app/validation/shared"
)

type form[T any] struct {
	Value T `json:"value"`
}

type imaginary struct {
	Value complex128 `json:"value"`
}

type called struct {
	Value func() `json:"value"`
}

type open struct {
	Value any `json:"value"`
}

type paged struct {
	Value shared.Page[struct{ ID int }] `json:"value"`
}

// Unsure are the rules that the analyzer can't decide, or won't report.
func Unsure[T any](r *web.Request, rs []validation.Rule, email validation.Rule) {
	var f form[T]
	r.ValidateInto(&f, rule.Field(&f.Value, rule.Email, rule.Contains("a"), rule.Password))
	var g post
	r.ValidateInto(&g, rule.Field(&g.Age, rs...), rule.Field(&g.Active, email))
	// A number is text to these, and some of them fail for every number.
	r.ValidateInto(&g, rule.Field(&g.Age, rule.Alpha, rule.HexColor))
	// A request binds nothing to it.
	var i imaginary
	r.ValidateInto(&i, rule.Field(&i.Value, rule.Email))
	var j called
	r.ValidateInto(&j, rule.Field(&j.Value, rule.Email))
	var h open
	r.ValidateInto(&h, rule.Field(&h.Value, rule.Email, rule.List, rule.Password))
	// The framework's text of the field's type isn't known.
	var k paged
	r.ValidateInto(&k, rule.Field(&k.Value, rule.Password))
}
