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

// Push takes a remote that a user may leave out before the branch, as git push does.
type Push struct{ command }

// Name is the command's name.
func (Push) Name() string { return "push" }

// Arguments lists them.
func (Push) Arguments() []laravel.Argument {
	return []laravel.Argument{
		{Name: "REMOTE"},
		{Name: "BRANCH", Required: true},
	}
}

// Run reads the branch, which is last, with a remote and without one.
func (Push) Run(_ context.Context, c *console.Console) error {
	remote, branch := "origin", c.Args[len(c.Args)-1]
	if len(c.Args) == 2 {
		remote = c.Args[0]
	}
	Ran = []string{remote, branch}

	return nil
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

// Case is a command, and the arguments that it is given.
type Case struct {
	Command laravel.Command
	// Method is its Arguments method, which holds its want when it has one.
	Method any
	Args   []string
	// Fails is the framework's error, or "".
	Fails string
	// Reads is what Run reads, unless the framework fails.
	Reads []string
}

// Cases are the cases that the oracle runs. A reported command rejects the many
// values that its list allows.
var Cases = []Case{
	{Early{}, Early.Arguments, []string{"1", "2", "fast"}, "unexpected argument `fast`", nil},
	{&Unkeyed{}, (*Unkeyed).Arguments, []string{"1", "2", "fast"}, "unexpected argument `fast`", nil},
	{Unnamed{}, Unnamed.Arguments, []string{"1", "2", "fast"}, "unexpected argument `fast`", nil},
	{Push{}, Push.Arguments, []string{"main"}, "", []string{"origin", "main"}},
	{Push{}, Push.Arguments, []string{"fork", "main"}, "", []string{"fork", "main"}},
	{Ordered{}, Ordered.Arguments, []string{"a", "b", "c", "d"}, "", []string{"a", "b", "c", "d"}},
}
