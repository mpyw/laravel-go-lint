// Package slackmarkup defines an analyzer of the Slack markup that is made of other people's
// text, as in slack.Markdown("New order from " + order.CustomerName), so that whoever typed
// the name can notify a channel, or add a link in the name of the application's bot.
package slackmarkup

import (
	"golang.org/x/tools/go/analysis"
	"golang.org/x/tools/go/analysis/passes/inspect"

	"github.com/mpyw/laravel-go-lint/internal/auth/credential"
	"github.com/mpyw/laravel-go-lint/internal/event/markup"
)

// Analyzer reports the texts of others that slack.Markdown sends as markup.
var Analyzer = &analysis.Analyzer{
	Name:     "slackmarkup",
	Doc:      "report a text of a request, or a name or the like of a model, that is joined into slack.Markdown(...), which Slack reads as markup, so that it can hold <!channel> or a link: build the text with slack.Markdownf",
	URL:      "https://mpyw.github.io/laravel-go-lint/events/#slackmarkup",
	Requires: []*analysis.Analyzer{inspect.Analyzer, credential.Analyzer},
	Run: func(pass *analysis.Pass) (any, error) {
		markup.Run(pass, pass.ResultOf[credential.Analyzer].(*credential.Facts))

		return nil, nil
	},
}
