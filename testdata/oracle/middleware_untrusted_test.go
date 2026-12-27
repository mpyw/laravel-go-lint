package oracle_test

import (
	"slices"
	"strings"
	"testing"

	"go.laravel.com"

	"example.com/app/app/untrusted"
)

// TestASettingThatStopsTheBoot gives laravel.New each application of package untrusted. One
// with a report must not start, with the words of the report.
func TestASettingThatStopsTheBoot(t *testing.T) {
	boot := func(t *testing.T, options laravel.Options) string {
		_, err := setUp(t, options)
		if err == nil {
			return ""
		}
		_, words, _ := strings.Cut(err.Error(), ": ")

		return words
	}
	var starts []int
	for _, c := range untrusted.Cases {
		_, line := startOf(c.Middleware)
		starts = append(starts, line)
	}
	wants := commandWants(t, "app/untrustedapp", slices.Sorted(slices.Values(starts)))
	for i, c := range untrusted.Cases {
		got := boot(t, c)
		if all := wants[starts[i]]; len(all) != 1 || matching(all, got) == nil {
			t.Errorf("the application of line %d gives %q, not %v", starts[i], got, all)
		}
	}
	_, line := startOf(untrusted.Balanced.Middleware)
	if all, got := commandWants(t, "app/untrustedstart", []int{line})[line], boot(t, untrusted.Balanced); len(all) != 1 || matching(all, got) == nil {
		t.Errorf("the application of untrustedstart gives %q, not %v", got, all)
	}
	for i, c := range untrusted.Clean {
		if got := boot(t, c); got != "" {
			t.Errorf("clean case %d gives %q", i, got)
		}
	}
	for i, c := range untrusted.Unsure {
		if boot(t, c) == "" {
			t.Errorf("unsure case %d starts", i)
		}
	}
	if got := boot(t, laravel.Options{Middleware: untrusted.Corrected}); got != "" {
		t.Errorf("the function that another corrects gives %q", got)
	}
}
