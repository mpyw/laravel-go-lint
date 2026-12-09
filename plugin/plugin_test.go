package plugin_test

import (
	"testing"

	"github.com/golangci/plugin-module-register/register"

	_ "github.com/mpyw/laravel-go-lint/plugin"
)

func TestPluginGivesTheThreeAnalyzers(t *testing.T) {
	newPlugin, err := register.GetPlugin("laravelgolint")
	if err != nil {
		t.Fatal(err)
	}
	p, err := newPlugin(nil)
	if err != nil {
		t.Fatal(err)
	}
	analyzers, err := p.BuildAnalyzers()
	if err != nil {
		t.Fatal(err)
	}
	var names []string
	for _, a := range analyzers {
		names = append(names, a.Name)
	}
	if len(names) != 3 || names[0] != "modelrelation" || names[1] != "modelcolumn" || names[2] != "modeltag" {
		t.Errorf("the plugin gives %v, want modelrelation, modelcolumn, modeltag", names)
	}
	if p.GetLoadMode() != register.LoadModeTypesInfo {
		t.Errorf("the plugin asks for %s, want %s", p.GetLoadMode(), register.LoadModeTypesInfo)
	}
}
