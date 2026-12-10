package plugin_test

import (
	"slices"
	"testing"

	"github.com/golangci/plugin-module-register/register"
	"golang.org/x/tools/go/analysis"

	"github.com/mpyw/laravel-go-lint/analyzers"
	_ "github.com/mpyw/laravel-go-lint/plugin"
)

func TestPluginGivesEveryAnalyzer(t *testing.T) {
	newPlugin, err := register.GetPlugin("laravelgolint")
	if err != nil {
		t.Fatal(err)
	}
	p, err := newPlugin(nil)
	if err != nil {
		t.Fatal(err)
	}
	got, err := p.BuildAnalyzers()
	if err != nil {
		t.Fatal(err)
	}
	if names, want := names(got), names(analyzers.All); !slices.Equal(names, want) {
		t.Errorf("the plugin gives %v, want %v", names, want)
	}
	if p.GetLoadMode() != register.LoadModeTypesInfo {
		t.Errorf("the plugin asks for %s, want %s", p.GetLoadMode(), register.LoadModeTypesInfo)
	}
}

func names(as []*analysis.Analyzer) []string {
	var names []string
	for _, a := range as {
		names = append(names, a.Name)
	}

	return names
}
