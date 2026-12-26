// Package broadcastchannel defines an analyzer that reports mistakes in how an application
// registers its broadcast channels: a pattern, such as "orders/{order}", that
// go.laravel.com/routing can't read, which stops the boot, one of an encrypted channel,
// which no one can subscribe to, one whose names an earlier pattern always matches first,
// so that another callback decides who may join, one that is registered twice, which stops
// the boot too, and a callback that reads a parameter that its pattern doesn't have, which
// is always empty.
package broadcastchannel

import (
	"golang.org/x/tools/go/analysis"
	"golang.org/x/tools/go/analysis/passes/inspect"

	"github.com/mpyw/laravel-go-lint/internal/event/parameter"
	"github.com/mpyw/laravel-go-lint/internal/event/pattern"
	"github.com/mpyw/laravel-go-lint/internal/event/shadow"
)

// Analyzer reports the patterns given to routing.Channels that it panics on or never
// matches, those that come after one that takes their names, and the callbacks that read a
// parameter that their pattern doesn't have.
var Analyzer = &analysis.Analyzer{
	Name:     "broadcastchannel",
	Doc:      "report patterns of broadcast channels that routing.Channels panics on when the application boots, such as orders/{order}, those of encrypted channels, which it always refuses, those that never get their turn, since an earlier one matches the same names, such as orders.latest after orders.{order}, and callbacks that read a parameter that their pattern doesn't have, which is always empty",
	URL:      "https://mpyw.github.io/laravel-go-lint/latest/events/#broadcastchannel",
	Requires: []*analysis.Analyzer{inspect.Analyzer, parameter.Analyzer, shadow.Analyzer},
	Run: func(pass *analysis.Pass) (any, error) {
		pattern.Run(pass)
		parameter.Run(pass)
		shadow.Run(pass)

		return nil, nil
	},
}
