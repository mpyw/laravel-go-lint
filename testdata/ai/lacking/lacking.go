// Package lacking holds the providers that can't do what they are asked for, for the
// analyzer aiagent.
package lacking

import (
	"context"

	"go.laravel.com/ai"
)

type (
	reply = func(ctx context.Context) error
	spam  struct {
		Spam bool `json:"spam" ask:"Is it spam?"`
	}
)

func none[T any](_ T, err error) error { return err }

func name(s string) string { return s }

var audio = ai.FromBytes([]byte("x"), "audio/mpeg")

// Lacking each ask a provider for what it can't do.
var Lacking = []reply{
	func(ctx context.Context) error {
		return none(ai.Embed("x").Provider(ai.Anthropic("key")).Run(ctx)) // want `provider "anthropic" does not support embeddings$`
	},
	func(ctx context.Context) error {
		return none(ai.Embeddings("x").Provider(ai.XAI("key")).Dimensions(3).Run(ctx)) // want `provider "xai" does not support embeddings$`
	},
	func(ctx context.Context) error {
		for _, err := range ai.Embeddings("x").Provider(ai.TypeSafe("key").BaseURL("http://localhost")).Stream(ctx) { // want `provider "typesafe" does not support embeddings$`
			return err
		}

		return nil
	},
	func(ctx context.Context) error {
		return none(ai.Image("x").Provider((ai.Anthropic("key").WithModel(ai.Smartest))).Square().Run(ctx)) // want `provider "anthropic" does not support image generation$`
	},
	func(ctx context.Context) error {
		return none(ai.Image("x").Provider(ai.OpenAI("key")).Provider(ai.LaravelCloud("key")).Run(ctx)) // want `provider "laravel-cloud" does not support image generation$`
	},
	func(ctx context.Context) error {
		return none(ai.Audio("x").Provider(ai.XAI("key")).Run(ctx)) // want `provider "xai" does not support audio generation$`
	},
	func(ctx context.Context) error {
		return none(ai.Transcribe(audio).Provider(ai.LaravelCloud("key")).Run(ctx)) // want `provider "laravel-cloud" does not support transcription$`
	},
	func(ctx context.Context) error {
		return none(ai.Classify("x").Boolean("spam", "Is it spam?").Provider(ai.OpenAI("key")).Run(ctx)) // want `provider "openai" does not support classification$`
	},
	func(ctx context.Context) error {
		return none(ai.Classify("x").Provider(ai.Ollama("")).Decide("Is it spam?").Bool(ctx)) // want `provider "ollama" does not support classification$`
	},
	func(ctx context.Context) error {
		return none(ai.Classify("x").Choose("Which?", "a", "b").Provider(ai.ElevenLabs("key")).Run(ctx)) // want `provider "eleven" does not support classification$`
	},
	func(ctx context.Context) error {
		return none(ai.Classify("x").RateScale("How good?", 5).Provider(ai.Anthropic("key")).Run(ctx)) // want `provider "anthropic" does not support classification$`
	},
	func(ctx context.Context) error {
		return none(ai.ClassifyAs[spam]("x").Provider(ai.OpenAI("key")).Run(ctx)) // want `provider "openai" does not support classification$`
	},
	func(ctx context.Context) error {
		_, _, err := ai.ChooseFrom([]string{"a"}, "Which?", "x", name).Provider(ai.OpenAI("key")).Run(ctx) // want `provider "openai" does not support classification$`

		return err
	},
	func(ctx context.Context) error {
		return none((*ai.PendingImage).Run(ai.Image("x").Provider(ai.TypeSafe("key")), ctx)) // want `provider "typesafe" does not support image generation$`
	},
}

// Listed each have such a provider in a Failover. The oracle runs each with a fake that
// answers every provider, so that a run without a report passes.
var Listed = []reply{
	func(ctx context.Context) error {
		return none(ai.Image("x").Failover(ai.OpenAI("key"), ai.Anthropic("key")).Run(ctx)) // want `provider "anthropic" does not support image generation(?<hint> \(remove it: every provider in a Failover must support it\))$`
	},
	func(ctx context.Context) error {
		return none(ai.Image("x").Provider(ai.Failover(ai.Provider("gemini"), ai.LaravelCloud("key"), ai.Anthropic("key"))).Run(ctx)) // want `provider "laravel-cloud" does not support image generation(?<hint> \(remove it: every provider in a Failover must support it\))$`
	},
	func(ctx context.Context) error {
		return none(ai.Image("x").Failover(ai.Failover(ai.OpenAI("key")), ai.Failover(ai.Anthropic("key"))).Run(ctx)) // want `provider "anthropic" does not support image generation$`
	},
	func(ctx context.Context) error {
		return none(ai.Audio("x").Failover(ai.Anthropic("key")).Run(ctx)) // want `provider "anthropic" does not support audio generation$`
	},
	func(ctx context.Context) error {
		return none(ai.Embed("x").Provider(ai.Failover(ai.OpenAI("key"), ai.Gemini("key"))).Run(ctx)) // want `embeddings does not support failover chains; select a single provider$`
	},
	func(ctx context.Context) error {
		return none(ai.Embed("x").Provider(ai.Failover(ai.Anthropic("key"))).Run(ctx)) // want `embeddings does not support failover chains; select a single provider$`
	},

	// The same without it.
	func(ctx context.Context) error {
		return none(ai.Image("x").Failover(ai.OpenAI("key"), ai.Gemini("key"), ai.XAI("key"), ai.Ollama("")).Run(ctx))
	},
	func(ctx context.Context) error { return none(ai.Audio("x").Failover(ai.ElevenLabs("key")).Run(ctx)) },
	func(ctx context.Context) error {
		return none(ai.Image("x").Provider(ai.Anthropic("key")).Provider(ai.OpenAI("key")).Run(ctx))
	},
	func(ctx context.Context) error { return none(ai.Embed("x").Provider(ai.OpenAI("key")).Run(ctx)) },
	func(ctx context.Context) error {
		return none(ai.Classify("x").Decide("Is it spam?").Provider(ai.Gemini("key")).Run(ctx))
	},
	func(ctx context.Context) error {
		return none(ai.Classify("x").Decide("Is it spam?").Provider(ai.TypeSafe("key")).Run(ctx))
	},
	func(ctx context.Context) error {
		return none(ai.Classify("x").Decide("Is it spam?").Provider(ai.LaravelCloud("key")).Run(ctx))
	},
	func(ctx context.Context) error {
		return none(ai.Transcribe(audio).Provider(ai.ElevenLabs("key")).Run(ctx))
	},
	func(ctx context.Context) error { return none(ai.Image("x").Run(ctx)) },
	func(ctx context.Context) error {
		return none(ai.Prompt("x").Provider(ai.Anthropic("key")).Run(ctx))
	},
}

// Unsure have a provider that isn't certain, or fail in other words first. The oracle
// doesn't run them.
func Unsure(ctx context.Context, target ai.ProviderTarget, list []ai.ProviderTarget, questions []ai.Question, embedder ai.EmbeddingProvider) {
	_, _ = ai.Embed("x").Provider(target).Run(ctx)
	_, _ = ai.Embed("x").Provider(ai.Provider("anthropic")).Run(ctx)
	_, _ = ai.Embed("x").Provider(ai.Driver("anthropic", nil)).Run(ctx)
	_, _ = ai.Embed("x").Provider(ai.CustomService("anthropic", embedder)).Run(ctx)
	_, _ = ai.Classify("x").Decide("Is it spam?").Provider(ai.OpenAICompatible("http://localhost", "key")).Run(ctx)
	_, _ = ai.Image("x").Failover(list...).Run(ctx)
	_, _ = ai.Image("x").Provider(chosen()).Run(ctx)
	_, _ = (*ai.PendingImage).Provider(both()).Run(ctx)
	// Without a question, the framework asks for one.
	_, _ = ai.Classify("x").Provider(ai.OpenAI("key")).Run(ctx)
	_, _ = ai.Classify("x").Questions().Provider(ai.OpenAI("key")).Run(ctx)
	// Another provider may take its place.
	pending := ai.Image("x").Provider(ai.Anthropic("key"))
	_, _ = pending.Provider(ai.OpenAI("key")).Run(ctx)
}

func both() (*ai.PendingImage, ai.ProviderTarget) { return ai.Image("x"), ai.Anthropic("key") }

func chosen() ai.ProviderTarget { return ai.Anthropic("key") }
