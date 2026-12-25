// Package leaving makes agents and tools whose type has an enum that no answer passes, and
// gives them to code that may replace their schema. The analyzer aischema reports those
// that stay in the package.
package leaving

import (
	"context"

	"go.laravel.com/ai"

	"example.com/app/ai/leaving/loosen"
	"example.com/app/ai/typed"
)

// Leveled is a type whose schema nothing passes.
type Leveled struct {
	Level int `json:"level" ai:"enum=1|2"`
}

type text struct {
	Text string `json:"text"`
}

func order(_ context.Context, in Leveled) (int, error) { return in.Level, nil }

// These are for package replacing, which gives each another schema.
var (
	Base             = ai.AgentOf[Leveled]("leaving").MaxSteps(2)
	Order            = ai.Function("order", "Orders.", order)
	List             = []ai.Definition[Leveled]{ai.AgentOf[Leveled]("leaving")}
	Set, other       = ai.AgentOf[Leveled]("leaving"), ai.AgentOf[text]("leaving")
	Make             = func() ai.Definition[Leveled] { return ai.AgentOf[Leveled]("leaving") }
	Ready      Maker = maker{}
)

// Made returns an agent.
func Made() ai.Definition[Leveled] { return ai.AgentOf[Leveled]("leaving") }

// Passed returns what an unexported function made.
func Passed() ai.Definition[Leveled] { return base() }

func base() ai.Definition[Leveled] { return (ai.AgentOf[Leveled]("leaving")) }

// Named returns an agent without a value after return.
func Named() (agent ai.Definition[Leveled]) {
	agent = ai.AgentOf[Leveled]("leaving")

	return
}

// Local returns an agent of a variable.
func Local() ai.Definition[Leveled] {
	agent := ai.AgentOf[Leveled]("leaving")

	return agent
}

// A Maker makes an agent.
type Maker interface{ made() ai.Definition[Leveled] }

type maker struct{}

func (maker) made() ai.Definition[Leveled] { return ai.AgentOf[Leveled]("leaving") }

// From returns the agent of a maker.
func From(m Maker) ai.Definition[Leveled] { return m.made() }

// Kept are given to code that may replace the schema, or keep it.
var Kept = []typed.Case{
	{[]string{`{"level":1}`}, func(ctx context.Context) error {
		_, err := loosen.Agent(ai.AgentOf[Leveled]("leaving")).Prompt("q").Run(ctx)

		return err
	}},
	{[]string{`{"level":1}`}, func(ctx context.Context) error {
		agent := ai.AgentOf[Leveled]("leaving").MaxSteps(3)
		_, err := loosen.Agent(agent).Prompt("q").Run(ctx)

		return err
	}},
	{[]string{`{"level":1}`}, func(ctx context.Context) error { return pass(ctx, ai.AgentOf[Leveled]("leaving")) }},
	// Each has another type in place of the first.
	{[]string{`{"text":"a"}`}, func(ctx context.Context) error {
		_, err := ai.AgentOf[Leveled]("leaving").Output[text]().Prompt("q").Run(ctx)

		return err
	}},
	{[]string{`{"text":"a"}`}, func(ctx context.Context) error {
		_, err := ai.WithOutput[text](ai.AgentOf[Leveled]("leaving")).Prompt("q").Run(ctx)

		return err
	}},
	{[]string{`{"text":"a"}`}, func(ctx context.Context) error {
		_, err := ai.Output[text](ai.Structured[Leveled]("q")).Run(ctx)

		return err
	}},
	{[]string{`{"level":1}`, `{"level":"1"}`}, func(ctx context.Context) error {
		agent := (ai.AgentOf[Leveled])("leaving") // want `every answer that sets Leveled\.Level is refused`
		_, err := agent.Prompt("q").Run(ctx)

		return err
	}},
	{[]string{`{"level":1}`, `{"level":"1"}`}, func(ctx context.Context) error {
		return ask(ctx, ai.AgentOf[Leveled]("leaving")) // want `every answer that sets Leveled\.Level is refused`
	}},
	{[]string{`{"level":1}`, `{"level":"1"}`}, func(ctx context.Context) error {
		tools := []ai.Tool{lookup, ai.Tool(ai.Function("order", "Orders.", order))}   // want `every answer that sets Leveled\.Level is refused`
		_, err := ai.AgentOf[Leveled]("leaving").Tools(tools...).Prompt("q").Run(ctx) // want `every answer that sets Leveled\.Level is refused`

		return err
	}},
}

var lookup = ai.Function("lookup", "Looks up.", func(context.Context, text) (int, error) { return 0, nil })

// Lookup, Tools, a Toolbox, and Shelf give tools, whose schema another package can't
// replace by a call of a method.
func Lookup() ai.Tool { return ai.Function("order", "Orders.", order) } // want `every answer that sets Leveled\.Level is refused`

// Tools returns a list of tools.
func Tools() []ai.Tool {
	return []ai.Tool{ai.Function("order", "Orders.", order)} // want `every answer that sets Leveled\.Level is refused`
}

// A Toolbox gives tools.
type Toolbox struct{}

// Order returns a tool.
func (Toolbox) Order() ai.Tool { return ai.Function("order", "Orders.", order) } // want `every answer that sets Leveled\.Level is refused`

// Shelf is a tool.
var Shelf ai.Tool = ai.Function("order", "Orders.", order) // want `every answer that sets Leveled\.Level is refused`

// Typed returns a tool whose schema a method replaces.
func Typed() ai.FunctionTool[Leveled] { return ai.Function("order", "Orders.", order) }

// Asks returns a prompt whose schema a method replaces.
func Asks() ai.Pending[Leveled] { return ai.Structured[Leveled]("q") }

// Anything returns a tool as any value.
func Anything() any { return ai.Function("order", "Orders.", order) }

// Tool is a type of this package, not of ai.
type Tool interface {
	Spec() ai.ToolSpec
}

// Wrapped returns a tool as a type of this package.
func Wrapped() Tool { return ai.Function("order", "Orders.", order) }

// Checked returns a tool that the package asserts.
func Checked() ai.Tool { return ai.Function("order", "Orders.", order) }

var _, _ = Checked().(ai.FunctionTool[Leveled])

type shelves[T any] struct{}

func (shelves[T]) order() ai.Tool { return ai.Function("order", "Orders.", order) }

var _, _ = shelves[int]{}.order().(ai.FunctionTool[Leveled])

// Edited each edit the schema of a tool through its Spec. The answers are the arguments
// of the call.
var Edited = []struct {
	Answers []string
	Give    func(agent ai.Definition[string]) ai.Definition[string]
}{
	{[]string{`{"level":1}`}, func(agent ai.Definition[string]) ai.Definition[string] {
		tool := ai.Function("order", "Orders.", order)
		delete(tool.Spec().Schema.Raw, "properties")

		return agent.Tools(tool)
	}},
}

// shared is an agent that the package keeps.
var shared, titled = own(1), ai.AgentOf[text]("leaving")

func own(steps int) ai.Definition[Leveled] {
	if steps > 9 {
		return own(steps - 1)
	}

	return ai.AgentOf[Leveled]("leaving").MaxSteps(steps) // want `every answer that sets Leveled\.Level is refused`
}

// Asked runs the agents that the package keeps.
func Asked(ctx context.Context) error {
	_, _ = titled.Prompt("q").Run(ctx)
	_ = ai.AgentOf[Leveled]("leaving") // want `every answer that sets Leveled\.Level is refused`
	ai.AgentOf[Leveled]("leaving")     // want `every answer that sets Leveled\.Level is refused`

	return ask(ctx, shared)
}

type held struct{ agent ai.Definition[Leveled] }

func two() (ai.Definition[Leveled], error) { return ai.AgentOf[Leveled]("leaving"), nil }

func each(agents ...ai.Definition[Leveled]) int { return len(agents) }

// Lost go where the analyzer doesn't follow them.
func Lost(ctx context.Context, take func(ai.Definition[Leveled])) []any {
	h := held{ai.AgentOf[Leveled]("leaving")}
	k := held{agent: ai.AgentOf[Leveled]("leaving")}
	h.agent = ai.AgentOf[Leveled]("leaving")
	take(ai.AgentOf[Leveled]("leaving"))
	agent, err := two()
	first, n := ai.AgentOf[Leveled]("leaving"), each(ai.AgentOf[Leveled]("leaving"))
	pointed := &first
	run := ai.AgentOf[Leveled]("leaving").Prompt("q").Run
	made := base
	_ = ai.Definition[Leveled].MaxSteps(ai.AgentOf[Leveled]("leaving"), 2)
	var kept any = ai.AgentOf[Leveled]("leaving")
	again, _ := kept.(ai.Definition[Leveled])
	var chosen interface{ Name() string } = ai.AgentOf[Leveled]("leaving")

	return []any{h, k, agent, err, n, pointed, run, made(), again, chosen}
}

func pass(ctx context.Context, agent ai.Definition[Leveled]) error {
	_, err := loosen.Agent(agent).Prompt("q").Run(ctx)

	return err
}

func ask(ctx context.Context, agent ai.Definition[Leveled]) error {
	_, err := agent.Prompt("q").Run(ctx)

	return err
}
