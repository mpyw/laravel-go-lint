package plugin_test

import (
	"slices"
	"strings"
	"testing"

	"github.com/golangci/plugin-module-register/register"
	"golang.org/x/tools/go/analysis"

	"github.com/mpyw/laravel-go-lint/analyzers"
	_ "github.com/mpyw/laravel-go-lint/plugin"
)

func TestPluginGivesTheAnalyzersThatAreOn(t *testing.T) {
	all := names(analyzers.All)
	for name, tt := range map[string]struct {
		settings any
		want     []string
	}{
		"no settings":      {nil, all},
		"one off":          {map[string]any{"droppedresult": false}, without(all, "droppedresult")},
		"two off":          {map[string]any{"schedule": false, "validationform": false}, without(all, "schedule", "validationform")},
		"one on, not only": {map[string]any{"modeltag": true}, all},
	} {
		t.Run(name, func(t *testing.T) {
			p, err := newPlugin(t)(tt.settings)
			if err != nil {
				t.Fatal(err)
			}
			got, err := p.BuildAnalyzers()
			if err != nil {
				t.Fatal(err)
			}
			if names := names(got); !slices.Equal(names, tt.want) {
				t.Errorf("the plugin gives %v, want %v", names, tt.want)
			}
			if p.GetLoadMode() != register.LoadModeTypesInfo {
				t.Errorf("the plugin asks for %s, want %s", p.GetLoadMode(), register.LoadModeTypesInfo)
			}
		})
	}
}

func TestPluginRefusesSettingsItCannotRead(t *testing.T) {
	for name, tt := range map[string]struct {
		settings any
		want     string
	}{
		"an unknown name":           {map[string]any{"validation": false, "modeltag": false}, "no analyzer is named validation: the names are modelrelation, "},
		"a value that isn't a bool": {map[string]any{"modeltag": "off"}, "reading settings: "},
		"a list":                    {[]any{"modeltag"}, "reading settings: "},
	} {
		t.Run(name, func(t *testing.T) {
			_, err := newPlugin(t)(tt.settings)
			if err == nil || !strings.Contains(err.Error(), tt.want) {
				t.Errorf("got the error %v, want one with %q", err, tt.want)
			}
		})
	}
}

// newPlugin is the constructor that the package registers.
func newPlugin(t *testing.T) register.NewPlugin {
	t.Helper()
	p, err := register.GetPlugin("laravelgolint")
	if err != nil {
		t.Fatal(err)
	}

	return p
}

func names(as []*analysis.Analyzer) []string {
	var names []string
	for _, a := range as {
		names = append(names, a.Name)
	}

	return names
}

func without(names []string, off ...string) []string {
	return slices.DeleteFunc(slices.Clone(names), func(name string) bool { return slices.Contains(off, name) })
}
