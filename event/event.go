// Package event defines an analyzer that reports the parts of an event that
// go.laravel.com refuses or never uses: an optional method of the event, such as
// BroadcastWith or AtDispatch, with another signature than the framework's or with a
// pointer receiver, and a listener for an event of a model or of a user that never runs.
package event

import (
	"golang.org/x/tools/go/analysis"
	"golang.org/x/tools/go/analysis/passes/inspect"

	"github.com/mpyw/laravel-go-lint/internal/event/given"
	"github.com/mpyw/laravel-go-lint/internal/event/listener"
	"github.com/mpyw/laravel-go-lint/internal/event/optional"
)

// Analyzer reports the methods of events that the framework refuses or never calls, and the
// listeners for the events of a model or of a user that never run.
var Analyzer = &analysis.Analyzer{
	Name:     "event",
	Doc:      "report optional methods of an event, such as BroadcastWith or AtDispatch, and the ShouldQueue method of a queued listener's job, that have another signature than the framework's or a pointer receiver, so that the broadcast fails or the framework ignores them, and listeners for an event of the model or the auth package that it never dispatches, such as model.Created[*models.User]",
	URL:      "https://mpyw.github.io/laravel-go-lint/latest/events/#event",
	Requires: []*analysis.Analyzer{inspect.Analyzer, listener.Analyzer},
	Run: func(pass *analysis.Pass) (any, error) {
		events, listeners := given.Events(pass), given.Listeners(pass)
		optional.Run(pass, events, listeners)
		listener.Run(pass, listeners, events)

		return nil, nil
	},
}
