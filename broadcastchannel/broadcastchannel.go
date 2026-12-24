// Package broadcastchannel defines an analyzer that reports the patterns of broadcast
// channels, such as "orders.{order}", that go.laravel.com/routing can't read, which
// stop the boot.
package broadcastchannel

import (
	"golang.org/x/tools/go/analysis"
	"golang.org/x/tools/go/analysis/passes/inspect"

	"github.com/mpyw/laravel-go-lint/internal/event/pattern"
)

// Analyzer reports the patterns given to routing.Channels that it panics on.
var Analyzer = &analysis.Analyzer{
	Name:     "broadcastchannel",
	Doc:      "report patterns of broadcast channels that routing.Channels panics on when the application boots, such as orders/{order}",
	URL:      "https://mpyw.github.io/laravel-go-lint/events/#broadcastchannel",
	Requires: []*analysis.Analyzer{inspect.Analyzer},
	Run: func(pass *analysis.Pass) (any, error) {
		pattern.Run(pass)

		return nil, nil
	},
}
