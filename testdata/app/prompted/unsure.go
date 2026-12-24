package prompted

import (
	"context"

	"go.laravel.com/console"
)

// level has a String method, whose text isn't the constant's.
type level int

func (level) String() string { return "high" }

// menu has a method like the console's.
type menu struct{}

func (menu) Ask(context.Context, string, ...console.Option) (string, error) { return "", nil }

// Default has the name of the framework's function.
func Default(any) console.Option { return console.Required() }

func asked() (context.Context, string) { return nil, "Which port?" }

// Unsure holds prompts that the analyzer is silent on. Most fail, in words that
// it can't tell.
func Unsure(ctx context.Context, c *console.Console, port int, name string, options []console.Option, last console.Option) {
	// The words hold the default and the question.
	c.Ask(ctx, "Which port?", console.Default(port))
	c.Ask(ctx, "Which level?", console.Default(level(1)))
	c.Ask(ctx, "Which rate?", console.Default(1.5))
	c.Ask(ctx, "The port of "+name+"?", console.Default(8080))

	// Another option may be a Default too, and the last one counts.
	c.Ask(ctx, "Which port?", append([]console.Option{console.Default(8080)}, options...)...)
	c.Ask(ctx, "Which port?", options...)
	c.Ask(ctx, "Which port?", console.Default(8080), last)
	c.Ask(ctx, "Which port?", console.Default(8080), Default("8080"))
	c.Ask(ctx, "Which port?", console.Default(8080), func() console.Option { return last }())

	// This is no option of console's.
	c.Ask(ctx, "Which port?", Default(8080))

	c.Ask(asked())
	ask := c.Ask
	ask(ctx, "Which port?", console.Default(8080))
	menu{}.Ask(ctx, "Which port?", console.Default(8080))
	c.Confirm(ctx, "Sure?", true)
}

// pick asks for a type that depends on its caller.
func pick[T comparable](ctx context.Context, c *console.Console, items []console.Item[T], check func(T) error, one func([]T) error) {
	c.Select(ctx, "Which?", items, console.Default(1))
	c.Select(ctx, "Which?", items, console.Validate(check))
	c.Select(ctx, "Which?", items, console.Validate(one))

	// The name of a type that a generic function declares holds what the function
	// was called with.
	type label string
	c.Ask(ctx, "Which?", console.Default(label("a")))
}

var _ = pick[int]
