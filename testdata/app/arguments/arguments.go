// Package arguments lists the arguments of commands. The oracle runs each command
// of Cases with its arguments.
package arguments

import (
	"context"

	"go.laravel.com"
	"go.laravel.com/console"
)

// Ran holds the arguments that the last Run read.
var Ran []string

type command struct{}

func (command) Description() string { return "Lists arguments." }

func (command) Run(_ context.Context, c *console.Console) error {
	Ran = c.Args

	return nil
}

const yes = true

// Early takes many values before another argument.
type Early struct{ command }

// Name is the command's name.
func (Early) Name() string { return "early" }

// Arguments lists them.
func (Early) Arguments() []laravel.Argument {
	return []laravel.Argument{
		{Name: "IDS", Required: true, Many: true}, // want `IDS takes one value, not many, since the framework reads Many on the last argument alone: list it last, or remove Many`
		{Name: "MODE"},
	}
}

// Unkeyed gives the fields in order.
type Unkeyed struct{ command }

// Name is the command's name.
func (Unkeyed) Name() string { return "unkeyed" }

// Arguments lists them.
func (*Unkeyed) Arguments() []laravel.Argument {
	return []laravel.Argument{
		{"IDS", "", false, yes}, // want `IDS takes one value, not many, since the framework reads Many on the last argument alone: list it last, or remove Many`
		{Name: "MODE"},
	}
}

// Unnamed takes many values before another argument, and has no name.
type Unnamed struct{ command }

// Name is the command's name.
func (Unnamed) Name() string { return "unnamed" }

// Arguments lists them.
func (Unnamed) Arguments() []laravel.Argument {
	return []laravel.Argument{
		{Many: true}, // want `an argument takes one value, not many, since the framework reads Many on the last argument alone: list it last, or remove Many`
		{Name: "MODE"},
	}
}

// Late requires an argument after an optional one.
type Late struct{ command }

// Name is the command's name.
func (Late) Name() string { return "late" }

// Arguments lists them.
func (Late) Arguments() []laravel.Argument {
	return []laravel.Argument{
		{Name: "MODE"},
		{Name: "PATH", Required: true}, // want `a run with too few arguments passes without PATH, since the framework counts the required arguments and gives the values in order: list it before the optional ones`
	}
}

// Between has an optional argument between two required ones.
type Between struct{ command }

// Name is the command's name.
func (Between) Name() string { return "between" }

// Arguments lists them.
func (Between) Arguments() []laravel.Argument {
	return []laravel.Argument{
		{Name: "FROM", Required: true},
		{Name: "VIA"},
		{Name: "TO", Required: true}, // want `a run with too few arguments passes without TO, since the framework counts the required arguments and gives the values in order: list it before the optional ones`
	}
}

// Ordered lists them as the framework reads them.
type Ordered struct{ command }

// Name is the command's name.
func (Ordered) Name() string { return "ordered" }

// Arguments lists them.
func (Ordered) Arguments() []laravel.Argument {
	return []laravel.Argument{
		{Name: "FROM", Required: true},
		{Name: "TO", Required: false, Many: false},
		{Name: "REST", Many: true},
	}
}

// Case is a command, the arguments that it is given, and what Run reads.
type Case struct {
	Command laravel.Command
	// Method is its Arguments method, which holds its want when it has one.
	Method any
	Args   []string
	// Fails is the framework's error, or "".
	Fails string
}

// Cases are the cases that the oracle runs. A reported command takes other
// values than its list says.
var Cases = []Case{
	{Early{}, Early.Arguments, []string{"1", "2", "fast"}, "unexpected argument `fast`"},
	{&Unkeyed{}, (*Unkeyed).Arguments, []string{"1", "2", "fast"}, "unexpected argument `fast`"},
	{Unnamed{}, Unnamed.Arguments, []string{"1", "2", "fast"}, "unexpected argument `fast`"},
	{Late{}, Late.Arguments, []string{"a"}, ""},
	{Between{}, Between.Arguments, []string{"a", "b"}, ""},
	{Ordered{}, Ordered.Arguments, []string{"a", "b", "c", "d"}, ""},
}
