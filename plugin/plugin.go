// Package plugin registers laravel-go-lint's analyzers as a golangci-lint
// module plugin.
//
// Import it from .custom-gcl.yml to build a golangci-lint binary that holds
// them, and enable the laravelgolint linter in .golangci.yml. Its settings
// map an analyzer's name to whether it runs. One left out runs.
package plugin

import (
	"fmt"
	"maps"
	"slices"
	"strings"

	"github.com/golangci/plugin-module-register/register"
	"golang.org/x/tools/go/analysis"

	"github.com/mpyw/laravel-go-lint/analyzers"
)

func init() {
	register.Plugin("laravelgolint", newPlugin)
}

// plugin holds the analyzers that the settings leave on.
type plugin struct{ on []*analysis.Analyzer }

func newPlugin(settings any) (register.LinterPlugin, error) {
	unread, err := register.DecodeSettings[map[string]bool](settings)
	if err != nil {
		return nil, fmt.Errorf("reading settings: %w", err)
	}
	var p plugin
	var names []string
	for _, a := range analyzers.All {
		names = append(names, a.Name)
		if on, ok := unread[a.Name]; on || !ok {
			p.on = append(p.on, a)
		}
		delete(unread, a.Name)
	}
	if len(unread) > 0 {
		return nil, fmt.Errorf("settings: no analyzer is named %s: the names are %s", strings.Join(slices.Sorted(maps.Keys(unread)), ", "), strings.Join(names, ", "))
	}

	return p, nil
}

// BuildAnalyzers gives the analyzers that are on, in the order of
// analyzers.All.
func (p plugin) BuildAnalyzers() ([]*analysis.Analyzer, error) {
	return p.on, nil
}

// GetLoadMode asks for type information, which the analyzers read models
// from.
func (plugin) GetLoadMode() string {
	return register.LoadModeTypesInfo
}
