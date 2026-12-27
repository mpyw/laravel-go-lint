// Package capability reports a provider of go.laravel.com/ai that can't do what it is
// asked for, such as ai.Embed(text).Provider(ai.Anthropic(key)).Run(ctx). The framework
// refuses it before it sends a request. Line numbers are those of go.laravel.com v0.7.0.
package capability

import (
	"fmt"
	"go/ast"
	"slices"
	"strings"

	"golang.org/x/tools/go/analysis"
	"golang.org/x/tools/go/analysis/passes/inspect"
	"golang.org/x/tools/go/ast/inspector"

	"github.com/mpyw/laravel-go-lint/internal/database/call"
	"github.com/mpyw/laravel-go-lint/internal/hint"
)

const pkg = "go.laravel.com/ai"

// The capabilities, in the framework's words (ai/provider.go:754-777).
const (
	embeddings     = "embeddings"
	classification = "classification"
	images         = "image generation"
	audio          = "audio generation"
	transcription  = "transcription"
)

// The framework's words (ai/provider.go:744, :726).
const (
	lacksFormat    = "provider %q does not support %s"
	failoverFormat = "%s does not support failover chains; select a single provider"
)

// failoverHint follows the words on a provider in a Failover, which don't say that the
// others aren't tried: the framework looks at each one first (ai/provider.go:731).
const failoverHint = "remove it: every provider in a Failover must support it"

// asks has the capability that each type of ai asks its provider for.
var asks = map[string]string{
	"PendingEmbedding": embeddings, "PendingEmbeddings": embeddings,
	"PendingImage": images, "PendingAudio": audio, "PendingTranscription": transcription,
	"PendingClassification": classification, "PendingBoolean": classification, "PendingChoice": classification,
	"PendingSliceChoice": classification, "PendingScore": classification, "PendingTypedClassification": classification,
}

// runs are the methods of those types that look the provider up.
var runs = []string{"Bool", "Run", "Stream"}

// questions are the methods that give a PendingClassification a question. Without one, its
// Run fails first (ai/classification.go:1056).
var questions = []string{"Boolean", "BooleanWithCriteria", "Choice", "ChoiceKeys", "Questions", "Score", "ScoreScale"}

// A provider is what a function of ai gives.
type provider struct {
	name string
	can  []string
}

// providers has the functions of ai that give a provider whose type is certain. It lacks
// those whose provider the application chooses, and OpenAICompatible, whose name an option
// may change. TestProvidersAreTheFrameworks reads them from the framework's source.
var providers = map[string]provider{
	"Anthropic":    {"anthropic", nil},
	"OpenAI":       {"openai", []string{embeddings, images, audio, transcription}},
	"Gemini":       {"gemini", []string{embeddings, classification, images, audio, transcription}},
	"LaravelCloud": {"laravel-cloud", []string{embeddings, classification}},
	"XAI":          {"xai", []string{images}},
	"ElevenLabs":   {"eleven", []string{audio, transcription}},
	"TypeSafe":     {"typesafe", []string{classification}},
	"Ollama":       {"ollama", []string{embeddings, images, audio, transcription}},
}

// Run reports each such provider in a chain that ends in the method that runs it.
func Run(pass *analysis.Pass) {
	in := pass.ResultOf[inspect.Analyzer].(*inspector.Inspector)
	in.Preorder([]ast.Node{(*ast.CallExpr)(nil)}, func(n ast.Node) {
		c := call.Of(pass.TypesInfo, n.(*ast.CallExpr))
		if slices.Contains(runs, c.Name) {
			chain(pass, c)
		}
	})
}

// chain reports the last provider of the chain that ends in run, which takes the place of
// an earlier one.
func chain(pass *analysis.Pass, run call.Call) {
	capability := asks[owner(run)]
	if capability == "" {
		return
	}
	asked := owner(run) != "PendingClassification"
	var chosen *call.Call
	for e := run.Receiver; ; {
		expr, ok := ast.Unparen(e).(*ast.CallExpr)
		if !ok {
			break
		}
		c := call.Of(pass.TypesInfo, expr)
		if asks[owner(c)] == "" {
			break
		}
		asked = asked || slices.Contains(questions, c.Name) && len(c.Args) > 0
		if chosen == nil && (c.Name == "Provider" || c.Name == "Failover") {
			chosen = &c
		}
		e = c.Receiver
	}
	if chosen == nil || !asked {
		return
	}
	r := reader{pass, capability}
	switch {
	case chosen.Name == "Failover":
		r.list(*chosen)
	case len(chosen.Args) == 1:
		// A method expression may be given one call of several results.
		r.target(chosen.Args[0], false)
	}
}

// owner is the name of the type of ai that c is a method of, or "".
func owner(c call.Call) string {
	name, ok := strings.CutPrefix(c.Owner, "(*"+pkg+".")
	if !ok {
		return ""
	}
	name, _, _ = strings.Cut(strings.TrimSuffix(name, ")"), "[")

	return name
}

type reader struct {
	pass       *analysis.Pass
	capability string
}

// target reports the provider that e is written to give when it lacks the capability, or
// the first one of its Failover that does. It gives whether it has a report. spare is
// whether e is in a list with another provider.
func (r reader) target(e ast.Expr, spare bool) bool {
	expr, ok := ast.Unparen(e).(*ast.CallExpr)
	if !ok {
		return false
	}
	c := call.Of(r.pass.TypesInfo, expr)
	switch c.Owner {
	case "(" + pkg + ".ProviderTarget)":
		// WithModel, BaseURL, Header, and Option keep the provider.
		return r.target(c.Receiver, spare)
	case pkg:
		if c.Name == "Failover" {
			if r.capability == embeddings {
				r.pass.ReportRangef(e, failoverFormat, r.capability)

				return true
			}

			return r.list(c)
		}
		p, ok := providers[c.Name]
		if !ok || slices.Contains(p.can, r.capability) {
			return false
		}
		words := fmt.Sprintf(lacksFormat, p.name, r.capability)
		if spare {
			words = hint.Add(words, failoverHint)
		}
		r.pass.ReportRangef(e, "%s", words)

		return true
	}

	return false
}

// list reads the providers of a Failover. The framework looks at each one before it asks
// the first, so one that lacks the capability fails every run, and it stops at that one.
func (r reader) list(c call.Call) bool {
	return !c.Spread() && slices.ContainsFunc(c.Args, func(e ast.Expr) bool { return r.target(e, len(c.Args) > 1) })
}
