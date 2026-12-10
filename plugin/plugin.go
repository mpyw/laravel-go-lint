// Package plugin registers laravel-go-lint's analyzers as a golangci-lint
// module plugin.
//
// Import it from .custom-gcl.yml to build a golangci-lint binary that holds
// them, and enable the laravelgolint linter in .golangci.yml. It takes no
// settings.
package plugin

import (
	"slices"

	"github.com/golangci/plugin-module-register/register"
	"golang.org/x/tools/go/analysis"

	"github.com/mpyw/laravel-go-lint/analyzers"
)

func init() {
	register.Plugin("laravelgolint", newPlugin)
}

type plugin struct{}

func newPlugin(any) (register.LinterPlugin, error) {
	return plugin{}, nil
}

// BuildAnalyzers gives every analyzer, as analyzers.All lists them.
func (plugin) BuildAnalyzers() ([]*analysis.Analyzer, error) {
	return slices.Clone(analyzers.All), nil
}

// GetLoadMode asks for type information, which the analyzers read models
// from.
func (plugin) GetLoadMode() string {
	return register.LoadModeTypesInfo
}
