// Package mailbody defines an analyzer that reports a body of an email that is never
// sent: an HTML beside a View, and a TextView beside a Text.
package mailbody

import (
	"golang.org/x/tools/go/analysis"

	"github.com/mpyw/laravel-go-lint/internal/event/body"
)

// Analyzer reports the bodies of an email that another field replaces.
var Analyzer = &analysis.Analyzer{
	Name:     "mailbody",
	Doc:      "report a mail.Message with an HTML beside a View, or a TextView beside a Text: the framework sends the other one, and says nothing",
	URL:      "https://mpyw.github.io/laravel-go-lint/latest/mail/#mailbody",
	Requires: []*analysis.Analyzer{body.Analyzer},
	Run: func(pass *analysis.Pass) (any, error) {
		body.Run(pass)

		return nil, nil
	},
}
