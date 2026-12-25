// Package queuedmessage defines an analyzer that reports an email, a text message, or a
// notification that is meant for the queue, with a delay or a queue of its own, and that
// is sent at once.
package queuedmessage

import (
	"golang.org/x/tools/go/analysis"
	"golang.org/x/tools/go/analysis/passes/inspect"

	"github.com/mpyw/laravel-go-lint/internal/event/placement"
)

// Analyzer reports the messages that never go through the queue that they are given.
var Analyzer = &analysis.Analyzer{
	Name:     "queuedmessage",
	Doc:      "report an email, a text message, or a notification that is given a delay, a queue, or a queue connection, and then sent at once with Send, which reads none of them",
	URL:      "https://mpyw.github.io/laravel-go-lint/events/#queuedmessage",
	Requires: []*analysis.Analyzer{inspect.Analyzer},
	Run: func(pass *analysis.Pass) (any, error) {
		placement.Run(pass)

		return nil, nil
	},
}
