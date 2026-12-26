// Package forms has the forms of the cases of raw text.
package forms

import (
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"
)

// Search has no rules.
type Search struct {
	Name string `json:"name"`
	Sort string `json:"sort"`
	Page int    `json:"page"`
	SQL  string `json:"sql"`
	HTML string `json:"html"`
}

// Lookup has rules that leave any character in Name, and only some names in Sort.
type Lookup struct {
	Name string `json:"name"`
	Sort string `json:"sort"`
}

func (f *Lookup) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Name, rule.Required, rule.Max(100)),
		rule.Field(&f.Sort, rule.In("id", "name")),
	)
}

// Authorize runs before the form has its input.
func (*Lookup) Authorize(*web.Request) error { return nil }

// Computed has rules that no analyzer reads.
type Computed struct {
	Name string `json:"name"`
}

func (f *Computed) Rules(*web.Request) (validation.Rules, error) {
	return validation.For(f, rule.Field(&f.Name, rule.In("id", "name"))), nil
}

// Cleaned has a method that may clean its fields.
type Cleaned struct {
	Name string `json:"name"`
}

func (f Cleaned) Column() string {
	if f.Name == "name" {
		return f.Name
	}

	return "id"
}

// Decoded has a method that reads it, and may clean its fields.
type Decoded struct {
	Name string `json:"name"`
}

func (f *Decoded) UnmarshalJSON(data []byte) error {
	f.Name = "id"

	return nil
}

// A Column is a text that reads itself, so it may refuse some.
type Column string

// Typed has such a text.
type Typed struct {
	Name Column `json:"name"`
}
