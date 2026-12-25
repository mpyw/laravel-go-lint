package settings

import (
	"context"

	"go.laravel.com/ai"
)

// A Chain names the providers that its chain writes, and runs it.
type Chain struct {
	Written []string
	Run     func(ctx context.Context) error
}

// Replaced each undo a Provider or a Failover in the same chain.
var Replaced = []Chain{
	{[]string{"openai", "anthropic", "gemini"}, func(ctx context.Context) error {
		_, err := ai.Prompt("q").Provider(ai.Provider("openai")).Failover(ai.Provider("anthropic"), ai.Provider("gemini")).Run(ctx) // want `"openai" is never asked, since the Failover after this Provider takes its place: give Failover ai\.Provider\("openai"\) first`

		return err
	}},
	{[]string{"openai", "anthropic"}, func(ctx context.Context) error {
		_, err := ai.Agent("a").Provider(ai.Provider("openai").WithModel(ai.Smartest)).MaxSteps(2).Failover(ai.Provider("anthropic")).Prompt("q").Run(ctx) // want `"openai" is never asked, since the Failover after this Provider takes its place: give Failover ai\.Provider\("openai"\)\.WithModel\(ai\.Smartest\) first`

		return err
	}},
	{[]string{"anthropic", "openai"}, func(ctx context.Context) error {
		_, err := ai.Prompt("q").Failover(ai.Provider("anthropic")).Provider(ai.Provider("openai")).Run(ctx) // want `Failover's list is never used, since the Provider after it takes its place: remove Failover to ask that provider alone, or put it first in the list and remove Provider`

		return err
	}},
	// Only the provider with the user's key is asked.
	{[]string{"anthropic", "openai"}, func(ctx context.Context) error {
		_, err := ai.Prompt("q").Failover(ai.Provider("anthropic")).Provider(ai.OpenAI("key")).Run(ctx) // want `Failover's list is never used, since the Provider after it takes its place: remove Failover to ask that provider alone, or put it first in the list and remove Provider`

		return err
	}},
	{[]string{"openai", "anthropic"}, func(ctx context.Context) error {
		_, err := ai.Image("a cat").Provider(ai.Provider("openai")).Failover(ai.Provider("anthropic")).Run(ctx) // want `"openai" is never asked, since the Failover after this Provider takes its place: give Failover ai\.Provider\("openai"\) first`

		return err
	}},
	{[]string{"openai", "anthropic"}, func(ctx context.Context) error {
		_, err := ai.Classify("x").Provider(ai.Provider("openai")).Failover(ai.Provider("anthropic")).Decide("Is it spam?").Bool(ctx) // want `"openai" is never asked, since the Failover after this Provider takes its place: give Failover ai\.Provider\("openai"\) first`

		return err
	}},
}

// Kept ask each provider that they write.
var Kept = []Chain{
	{[]string{"openai", "anthropic"}, func(ctx context.Context) error {
		_, err := ai.Prompt("q").Provider(ai.Provider("openai")).Failover(ai.Provider("openai"), ai.Provider("anthropic")).Run(ctx)

		return err
	}},
	{[]string{"openai"}, func(ctx context.Context) error {
		_, err := ai.Prompt("q").Provider(ai.OpenAI("key")).Run(ctx)

		return err
	}},
	{[]string{"openai", "anthropic"}, func(ctx context.Context) error {
		_, err := ai.Prompt("q").Failover(ai.OpenAI("key"), ai.Provider("anthropic")).Run(ctx)

		return err
	}},
	{[]string{"openai", "anthropic"}, func(ctx context.Context) error {
		_, err := ai.Prompt("q").Failover(ai.Provider("openai"), ai.Provider("anthropic")).Run(ctx)

		return err
	}},
}

// Unsure lose a provider on purpose, or may lose none. The oracle doesn't run them.
func Unsure(ctx context.Context, name string, first ai.ProviderTarget, list []ai.ProviderTarget) {
	// A prompt may replace its agent's provider.
	_, _ = ai.Agent("a").Provider(ai.Provider("openai")).Prompt("q").Failover(ai.Provider("anthropic")).Run(ctx)
	agent := ai.Agent("a").Provider(ai.Provider("openai"))
	_ = agent.Failover(ai.Provider("anthropic"))
	// The providers aren't written.
	_, _ = ai.Prompt("q").Provider(first).Failover(ai.Provider("anthropic")).Run(ctx)
	_, _ = ai.Prompt("q").Provider(ai.Provider(name)).Failover(ai.Provider("anthropic")).Run(ctx)
	_, _ = ai.Prompt("q").Provider(ai.Provider("openai")).Failover(first).Run(ctx)
	_, _ = ai.Prompt("q").Provider(ai.Provider("openai")).Failover(list...).Run(ctx)
	_, _ = ai.Prompt("q").Provider(ai.Provider("openai")).Failover().Run(ctx)
	_, _ = ai.Prompt("q").Provider(ai.OpenAI(name)).Failover(ai.Provider("anthropic")).Run(ctx)
	// An empty name is that of the default provider, whatever it is.
	_, _ = ai.Prompt("q").Provider(ai.Provider("")).Failover(ai.Provider("anthropic")).Run(ctx)
	_, _ = ai.Prompt("q").Provider(ai.Provider("openai")).Failover(ai.Provider(""), ai.Provider("anthropic")).Run(ctx)
	// The same call twice, and no Failover before it.
	_, _ = ai.Prompt("q").Provider(ai.Provider("openai")).Provider(ai.Provider("anthropic")).Run(ctx)
	_, _ = override(ai.Prompt("q").Provider(ai.Provider("openai"))).Failover(ai.Provider("anthropic")).Run(ctx)
}

func override(p ai.Pending[string]) ai.Pending[string] { return p }
