// Package aiagent defines an analyzer of the agents, prompts, and classifications of
// go.laravel.com/ai. It reports a setting that a later call of the same chain undoes, one
// that counts only for a stored conversation on a prompt that stores none, a StepCountIs
// above the limit of steps, a threshold above 1, an ID that a stream never sends, and a tool
// of a sub-agent that always needs an approval. The framework says nothing of them, or fails a
// run late. It also reports a provider that can't do what it is asked for, in the framework's
// words.
package aiagent

import (
	"golang.org/x/tools/go/analysis"
	"golang.org/x/tools/go/analysis/passes/inspect"

	"github.com/mpyw/laravel-go-lint/internal/ai/approval"
	"github.com/mpyw/laravel-go-lint/internal/ai/capability"
	"github.com/mpyw/laravel-go-lint/internal/ai/chain"
	"github.com/mpyw/laravel-go-lint/internal/ai/threshold"
)

// Analyzer reports the settings of an agent that have no effect, the tools that a sub-agent
// can never run, and the providers that can't do what they are asked for.
var Analyzer = &analysis.Analyzer{
	Name:     "aiagent",
	Doc:      "report a Provider and a Failover in one chain, of which only the later counts, a Meta or a ConversationTitle of a prompt that stores no conversation, a StepCountIs above the limit of steps, which the run never reaches, a threshold above 1, which no probability passes, a ThreadID or a RunID of a stream that isn't answered with AGUI, a tool of a sub-agent that always needs an approval, for which a sub-agent can't wait, and a provider that can't do what it is asked for, such as ai.Anthropic for embeddings",
	URL:      "https://mpyw.github.io/laravel-go-lint/latest/ai/#aiagent",
	Requires: []*analysis.Analyzer{inspect.Analyzer},
	Run: func(pass *analysis.Pass) (any, error) {
		chain.Run(pass)
		threshold.Run(pass)
		capability.Run(pass)
		approval.Run(pass)

		return nil, nil
	},
}
