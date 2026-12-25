// Package aiagent defines an analyzer of the agents, prompts, and classifications of
// go.laravel.com/ai. It reports a setting that nothing reads, a setting that a later
// call of the same chain undoes, one that counts only for a stored conversation on a
// prompt that stores none, and a sub-agent whose tool needs an approval. The framework
// says nothing of any of them.
package aiagent

import (
	"golang.org/x/tools/go/analysis"
	"golang.org/x/tools/go/analysis/passes/inspect"

	"github.com/mpyw/laravel-go-lint/internal/ai/chain"
	"github.com/mpyw/laravel-go-lint/internal/ai/subagent"
)

// Analyzer reports the settings of an agent that have no effect.
var Analyzer = &analysis.Analyzer{
	Name:     "aiagent",
	Doc:      "report a Timeout of an agent or a prompt, which ai never reads, a Provider and a Failover in one chain, of which only the later counts, a Meta or a ConversationTitle of a prompt that stores no conversation, and a sub-agent given to ai.AgentTool whose tool needs an approval, which nobody can give",
	URL:      "https://mpyw.github.io/laravel-go-lint/ai/#aiagent",
	Requires: []*analysis.Analyzer{inspect.Analyzer},
	Run: func(pass *analysis.Pass) (any, error) {
		chain.Run(pass)
		subagent.Run(pass)

		return nil, nil
	},
}
