// Package aiagent defines an analyzer of the agents, prompts, and classifications of
// go.laravel.com/ai. It reports a setting that a later call of the same chain undoes, one
// that counts only for a stored conversation on a prompt that stores none, a StepCountIs
// above the limit of steps, and a threshold above 1. The framework says nothing of them, or
// fails a run late.
package aiagent

import (
	"golang.org/x/tools/go/analysis"
	"golang.org/x/tools/go/analysis/passes/inspect"

	"github.com/mpyw/laravel-go-lint/internal/ai/chain"
	"github.com/mpyw/laravel-go-lint/internal/ai/threshold"
)

// Analyzer reports the settings of an agent that have no effect.
var Analyzer = &analysis.Analyzer{
	Name:     "aiagent",
	Doc:      "report a Provider and a Failover in one chain, of which only the later counts, a Meta or a ConversationTitle of a prompt that stores no conversation, a StepCountIs above the limit of steps, which the run never reaches, and a threshold above 1, which no probability passes",
	URL:      "https://mpyw.github.io/laravel-go-lint/latest/ai/#aiagent",
	Requires: []*analysis.Analyzer{inspect.Analyzer},
	Run: func(pass *analysis.Pass) (any, error) {
		chain.Run(pass)
		threshold.Run(pass)

		return nil, nil
	},
}
