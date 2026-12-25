package arguments

import "go.laravel.com"

var (
	many   = true
	shared = laravel.Argument{Name: "SHARED"}
)

// Variable has a Many that may be false, and a Required that may be either.
type Variable struct{ command }

// Name is the command's name.
func (Variable) Name() string { return "variable" }

// Arguments lists them.
func (Variable) Arguments() []laravel.Argument {
	return []laravel.Argument{
		{Name: "A", Many: many},
		{Name: "B", Required: many},
		shared,
		{Name: "C", Required: true},
	}
}

// Appended builds its list.
type Appended struct{ command }

// Name is the command's name.
func (Appended) Name() string { return "appended" }

// Arguments lists them.
func (Appended) Arguments() []laravel.Argument {
	list := []laravel.Argument{{Name: "A", Many: true}, {Name: "B"}}

	return list[1:]
}

// Named returns a variable.
type Named struct{ command }

// Name is the command's name.
func (Named) Name() string { return "named" }

var named = []laravel.Argument{{Name: "A"}}

// Arguments lists them.
func (Named) Arguments() []laravel.Argument { return named }

// Indexed orders its list by index.
type Indexed struct{ command }

// Name is the command's name.
func (Indexed) Name() string { return "indexed" }

// Arguments lists them.
func (Indexed) Arguments() []laravel.Argument {
	return []laravel.Argument{1: {Name: "B"}, {Name: "C", Many: true}, 0: {Name: "A"}}
}

// Titled takes an argument whose name isn't a constant.
type Titled struct {
	command
	title string
}

// Name is the command's name.
func (Titled) Name() string { return "titled" }

// Arguments lists it.
func (t Titled) Arguments() []laravel.Argument {
	return []laravel.Argument{{Name: t.title}}
}
