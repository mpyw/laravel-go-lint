// Package shared declares forms that another package binds, as an
// application's request types do. No call here binds them, so the analyzer
// reports nothing here.
package shared

import "go.laravel.com/validation"

// Profile has a mistake in a field.
type Profile struct {
	Bio *validation.Sometimes[string] `json:"bio"`
}

// Settings has a mistake in a field.
type Settings struct {
	Flags map[string]validation.Sometimes[bool] `json:"flags"`
}

// Tags is a mistake outside any field.
type Tags []validation.Sometimes[string]

// Codes is one too.
type Codes []validation.Sometimes[int]

// Period reads text, so validation.Validate takes a field of it as a
// scalar, and never walks to Ends. A binding call does.
type Period struct {
	Ends []validation.Sometimes[int] `json:"ends"`
}

// UnmarshalText reads a period.
func (*Period) UnmarshalText([]byte) error { return nil }

// Span reads text too, but is a form itself, which validation.Validate walks.
type Span struct {
	Ends []validation.Sometimes[int] `json:"ends"`
}

// UnmarshalText reads a span.
func (*Span) UnmarshalText([]byte) error { return nil }

// Stay reads text, and forms embed it.
type Stay struct {
	Ends []validation.Sometimes[int] `json:"ends"`
}

// UnmarshalText reads a stay.
func (*Stay) UnmarshalText([]byte) error { return nil }

// Sometimes isn't the framework's.
type Sometimes[T any] struct {
	Value T `json:"value"`
}

// Pair has no mistake of its own.
type Pair[A, B any] struct {
	First  []A `json:"first"`
	Second []B `json:"second"`
}

// Page has no mistake of its own.
type Page[T any] struct {
	Items []T `json:"items"`
}
