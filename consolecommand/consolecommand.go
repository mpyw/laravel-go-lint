// Package consolecommand defines an analyzer that reports the parts of a console
// command that go.laravel.com never uses, and says nothing about: an optional method,
// such as Flags, with another signature than the framework's or with a pointer
// receiver, and the options that a Flags method binds to a copy of the command.
// It also reports arguments that the framework reads otherwise than they are
// listed: Many before the last, and a required one after an optional one.
package consolecommand

import (
	"golang.org/x/tools/go/analysis"
	"golang.org/x/tools/go/analysis/passes/inspect"

	"github.com/mpyw/laravel-go-lint/internal/app/command"
)

// Analyzer reports the methods of commands that the framework never calls, and the
// options that a command never sees.
var Analyzer = &analysis.Analyzer{
	Name:     "consolecommand",
	Doc:      "report optional methods of a console command, such as Flags or Arguments, that the framework never calls, since they have another signature or a pointer receiver, and options that are lost, since the Flags method has a value receiver and binds them to a copy of the command, a Many on an argument that isn't the last, and a required argument after an optional one",
	URL:      "https://mpyw.github.io/laravel-go-lint/app/#consolecommand",
	Requires: []*analysis.Analyzer{inspect.Analyzer},
	Run: func(pass *analysis.Pass) (any, error) {
		command.Run(pass)

		return nil, nil
	},
}
