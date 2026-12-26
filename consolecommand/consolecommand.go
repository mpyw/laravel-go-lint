// Package consolecommand defines an analyzer that reports the optional methods of a
// console command that go.laravel.com refuses when the application starts, such as a
// Flags with another signature than the framework's or with a pointer receiver.
// It also reports what the framework says nothing about: the options that a Flags
// method binds to a copy of the command, and a Many on an argument that isn't the last.
package consolecommand

import (
	"golang.org/x/tools/go/analysis"
	"golang.org/x/tools/go/analysis/passes/inspect"

	"github.com/mpyw/laravel-go-lint/internal/app/command"
)

// Analyzer reports the methods of commands that stop the boot, and the
// options that a command never sees.
var Analyzer = &analysis.Analyzer{
	Name:     "consolecommand",
	Doc:      "report optional methods of a console command, such as Flags or Arguments, that stop the boot, since they have another signature or a pointer receiver, and options that are lost, since the Flags method has a value receiver and binds them to a copy of the command, and a Many on an argument that isn't the last",
	URL:      "https://mpyw.github.io/laravel-go-lint/latest/console/#consolecommand",
	Requires: []*analysis.Analyzer{inspect.Analyzer},
	Run: func(pass *analysis.Pass) (any, error) {
		command.Run(pass)

		return nil, nil
	},
}
