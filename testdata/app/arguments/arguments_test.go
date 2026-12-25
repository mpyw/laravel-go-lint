package arguments

import "go.laravel.com"

// fixed is a command of a test.
type fixed struct{ command }

func (fixed) Name() string { return "fixed" }

func (fixed) Arguments() []laravel.Argument {
	return []laravel.Argument{{Name: "A"}, {Name: "B", Required: true}}
}
