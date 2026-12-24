package shared

import "go.laravel.com/validation"

// The types below have JSON names that the framework refuses.

// Paged has two fields of one name.
type Paged[T any] struct {
	Items []T `json:"items"`
	Rows  []T `json:"items"`
}

// Spell has two, and reads text, so validation.Validate takes a field of it
// as a scalar. A call of web.Request looks at its fields.
type Spell struct {
	Starts string `json:"starts"`
	Begins string `json:"starts"`
}

// UnmarshalText reads a spell.
func (*Spell) UnmarshalText([]byte) error { return nil }

// Zoned reads text too, and forms embed it.
type Zoned struct {
	Zone string `json:"time.zone"`
}

// UnmarshalText reads a zone.
func (*Zoned) UnmarshalText([]byte) error { return nil }

// Hushed has a misplaced Sometimes.
type Hushed struct {
	Notes []validation.Sometimes[string]
}

// Placed has a name with a dot.
type Placed struct {
	City string `json:"address.city"`
}

// Located has one too.
type Located struct {
	City string `json:"address.city"`
}
