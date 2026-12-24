package shared

// Hook is a function type of its own.
type Hook func()

// Hooked has a field that input can't bind to.
type Hooked struct {
	Then Hook
}

// Wired holds one.
type Wired struct {
	Hooked *Hooked
}

// Renamed has a transform tag that isn't known.
type Renamed struct {
	Name string `json:"name" transform:"trim"`
}

// Parser is a function type that reads text.
type Parser func(string)

// UnmarshalText reads what to parse.
func (*Parser) UnmarshalText([]byte) error { return nil }

// Stamped reads text, so that input binds to none of its fields.
type Stamped struct {
	Then Hook
	Name string `transform:"trim"`
}

// UnmarshalText reads a stamp.
func (*Stamped) UnmarshalText([]byte) error { return nil }

// Code is text that reads itself.
type Code string

// UnmarshalText reads a code.
func (*Code) UnmarshalText([]byte) error { return nil }

// Mixed has a field that input can't bind to after one of its type argument.
type Mixed[T any] struct {
	Value T
	Then  Hook
}

// Shouted has a tag on a field of its type argument.
type Shouted[T any] struct {
	Value T `transform:"uppercase"`
}
