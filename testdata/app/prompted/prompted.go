// Package prompted holds the cases of the prompts of a console command, whose
// options the consoleprompt analyzer checks. The oracle runs each on a console
// that nobody answers.
package prompted

import (
	"context"
	"strconv"
	"time"

	"go.laravel.com/console"
)

// Env is a type of a menu's answers.
type Env string

const staging Env = "staging"

var envs = []console.Item[Env]{{Value: "production"}, {Value: staging}}

var ports = []console.Item[int]{{Value: 80}, {Value: 8080}}

func short(answer string) error { return nil }

func positive(answer int) error { return nil }

func anything(answer any) error { return nil }

func known(answer Env) error { return nil }

func find(context.Context, string) ([]console.Item[int], error) { return ports, nil }

// Command embeds a console.
type Command struct{ *console.Console }

const question = "Which port?"

// Prompts are the cases, each of which asks one question.
var Prompts = []func(ctx context.Context, c *console.Console) error{
	func(ctx context.Context, c *console.Console) error {
		_, err := c.Ask(ctx, "Which port?", console.Default(8080)) // want `the default 8080 of the prompt "Which port\?" is a int, but its answers are string$`

		return err
	},
	func(ctx context.Context, c *console.Console) error {
		_, err := c.Secret(ctx, question, console.Required(), console.Default(true)) // want `the default true of the prompt "Which port\?" is a bool, but its answers are string$`

		return err
	},
	// A type defined as a string is another type.
	func(ctx context.Context, c *console.Console) error {
		_, err := c.Ask(ctx, "Where?", console.Default(staging)) // want `the default staging of the prompt "Where\?" is a prompted\.Env, but its answers are string$`

		return err
	},
	func(ctx context.Context, c *console.Console) error {
		_, err := c.Choice(ctx, "Which?", []string{"1", "2"}, console.Default(1)) // want `the default 1 of the prompt "Which\?" is a int, but its answers are string$`

		return err
	},
	func(ctx context.Context, c *console.Console) error {
		_, err := c.Select(ctx, "Where?", envs, console.Default("staging")) // want `the default staging of the prompt "Where\?" is a string, but its answers are prompted\.Env$`

		return err
	},
	func(ctx context.Context, c *console.Console) error {
		_, err := c.Select(ctx, "Which port?", ports, console.Default(int64(80))) // want `the default 80 of the prompt "Which port\?" is a int64, but its answers are int$`

		return err
	},
	func(ctx context.Context, c *console.Console) error {
		_, err := c.Ask(ctx, "Name?", console.Default(nil)) // want `the default <nil> of the prompt "Name\?" is a <nil>, but its answers are string$`

		return err
	},
	func(ctx context.Context, c *console.Console) error {
		_, err := c.Ask(ctx, "Letter?", console.Default('a')) // want `the default 97 of the prompt "Letter\?" is a int32, but its answers are string$`

		return err
	},
	// A menu that picks several reads both options.
	func(ctx context.Context, c *console.Console) error {
		_, err := c.MultiChoice(ctx, "Which?", []string{"1", "2"}, console.Defaults("1", 2)) // want `the default 2 of the prompt "Which\?" is a int, but its answers are string$`

		return err
	},
	func(ctx context.Context, c *console.Console) error {
		_, err := c.MultiSelect(ctx, "Where?", envs, console.Default("staging")) // want `the default staging of the prompt "Where\?" is a string, but its answers are prompted\.Env$`

		return err
	},
	func(ctx context.Context, c *console.Console) error {
		_, err := c.MultiSelect(ctx, "Which port?", ports, console.Defaults("80")) // want `the default 80 of the prompt "Which port\?" is a string, but its answers are int$`

		return err
	},
	// A check takes the answer's own type.
	func(ctx context.Context, c *console.Console) error {
		_, err := c.Ask(ctx, "Which port?", console.Validate(positive)) // want `the prompt "Which port\?" validates its answers as int, but they're string(?<hint> \(give Validate a func\(string\) error, and parse the number in it\))$`

		return err
	},
	func(ctx context.Context, c *console.Console) error {
		_, err := c.Secret(ctx, "Key?", (console.Validate(anything))) // want `the prompt "Key\?" validates its answers as interface \{\}, but they're string(?<hint> \(give Validate a func\(string\) error\))$`

		return err
	},
	func(ctx context.Context, c *console.Console) error {
		_, err := c.Ask(ctx, "Sure?", console.Validate[bool](nil)) // want `the prompt "Sure\?" validates its answers as bool, but they're string(?<hint> \(give Validate a func\(string\) error\))$`

		return err
	},
	func(ctx context.Context, c *console.Console) error {
		_, err := c.Ask(ctx, "How long?", console.Validate[time.Duration](nil)) // want `the prompt "How long\?" validates its answers as time\.Duration, but they're string(?<hint> \(give Validate a func\(string\) error\))$`

		return err
	},
	func(ctx context.Context, c *console.Console) error {
		_, err := c.Ask(ctx, "Key?", console.Validate[int](nil)) // want `the prompt "Key\?" validates its answers as int, but they're string(?<hint> \(give Validate a func\(string\) error, and parse the number in it\))$`

		return err
	},
	func(ctx context.Context, c *console.Console) error {
		_, err := c.Select(ctx, "Where?", envs, console.Validate(short)) // want `the prompt "Where\?" validates its answers as string, but they're prompted\.Env(?<hint> \(give Validate a func\(prompted\.Env\) error\))$`

		return err
	},
	func(ctx context.Context, c *console.Console) error {
		_, err := c.MultiSelect(ctx, "Where?", envs, console.Validate(short)) // want `the prompt "Where\?" validates its answers as string, but they're prompted\.Env(?<hint> \(give Validate a func\(prompted\.Env\) error\))$`

		return err
	},
	func(ctx context.Context, c *console.Console) error {
		_, err := c.Select(ctx, "Where?", envs, console.Validate(positive)) // want `the prompt "Where\?" validates its answers as int, but they're prompted\.Env(?<hint> \(give Validate a func\(prompted\.Env\) error\))$`

		return err
	},
	func(ctx context.Context, c *console.Console) error {
		_, err := c.Search(ctx, "Which port?", find, console.Validate(short)) // want `the prompt "Which port\?" validates its answers as string, but they're int(?<hint> \(give Validate a func\(int\) error\))$`

		return err
	},
	// A search has no default, of any type.
	func(ctx context.Context, c *console.Console) error {
		_, err := c.Search(ctx, "Which port?", find, console.Default(80)) // want `the search prompt "Which port\?" doesn't accept a default`

		return err
	},
	func(ctx context.Context, c *console.Console) error {
		_, err := c.Search(ctx, "Which one?", find, console.Defaults(), console.Default(80)) // want `the search prompt "Which one\?" doesn't accept a default`

		return err
	},
	// Each of two mistakes fails the prompt without the other.
	func(ctx context.Context, c *console.Console) error {
		_, err := c.Ask(ctx, "Which port?", console.Default(8080), console.Validate(positive)) // want `the default 8080 of the prompt "Which port\?" is a int, but its answers are string$` `the prompt "Which port\?" validates its answers as int, but they're string(?<hint> \(give Validate a func\(string\) error, and parse the number in it\))$`

		return err
	},
	func(ctx context.Context, c *console.Console) error {
		_, err := (*console.Console).Ask(c, ctx, "Which port?", console.Default(8080)) // want `the default 8080 of the prompt "Which port\?" is a int, but its answers are string$`

		return err
	},
	func(ctx context.Context, c *console.Console) error {
		_, err := Command{c}.Ask(ctx, "Which port?", console.Default(8080)) // want `the default 8080 of the prompt "Which port\?" is a int, but its answers are string$`

		return err
	},
	// The last of several defaults counts.
	func(ctx context.Context, c *console.Console) error {
		_, err := c.Ask(ctx, "Which port?", console.Default(80), console.Default("8080"))

		return err
	},
	func(ctx context.Context, c *console.Console) error {
		_, err := c.Ask(ctx, "Which port?", console.Default("80"), console.Hint("above 1024"), console.Default(8080), console.Required()) // want `the default 8080 of the prompt "Which port\?" is a int, but its answers are string$`

		return err
	},
	// Only a menu that picks several reads Defaults.
	func(ctx context.Context, c *console.Console) error {
		_, err := c.Select(ctx, "Which port?", ports, console.Defaults("80"), console.Default(80))

		return err
	},
	// These are right.
	func(ctx context.Context, c *console.Console) error {
		_, err := c.Ask(ctx, "Which port?", console.Default("8080"), console.Validate(short))

		return err
	},
	func(ctx context.Context, c *console.Console) error {
		_, err := c.Ask(ctx, "Which port?", console.Default("8080"), console.Validate(func(port string) error {
			_, err := strconv.Atoi(port)

			return err
		}))

		return err
	},
	func(ctx context.Context, c *console.Console) error {
		_, err := c.Select(ctx, "Where?", envs, console.Default(staging), console.Validate(known))

		return err
	},
	func(ctx context.Context, c *console.Console) error {
		_, err := c.Select(ctx, "Where?", envs, console.Default(Env("production")))

		return err
	},
	func(ctx context.Context, c *console.Console) error {
		_, err := c.MultiSelect(ctx, "Which ports?", ports, console.Defaults(80, 8080), console.Validate(positive))

		return err
	},
	func(ctx context.Context, c *console.Console) error {
		_, err := c.Search(ctx, "Which port?", find, console.Validate(positive))

		return err
	},
	// An answer of an interface type may be of any type that is one.
	func(ctx context.Context, c *console.Console) error {
		_, err := c.Select(ctx, "Which?", []console.Item[any]{{Value: 1}, {Value: "a"}}, console.Default("a"))

		return err
	},
}
