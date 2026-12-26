package rules

import (
	"maps"
	"testing"

	"github.com/mpyw/laravel-go-lint/internal/framework"
)

// TestTextRulesAreTheFrameworks holds textRules to the framework's source: it
// has each exported function and variable of package rule that reads the value
// with textOf, which takes numbers, or with stringValue alone, and no other.
// fieldRat reads text as a number for the rules of numbers.
func TestTextRulesAreTheFrameworks(t *testing.T) {
	pkg := framework.Rule(t)
	written := reaching(pkg, map[string]bool{"textOf": true}, map[string]bool{"fieldRat": true})
	got := map[string]textRule{}
	for name := range reaching(pkg, map[string]bool{"stringValue": true}, map[string]bool{"fieldRat": true}) {
		got[name] = textOnly
		if written[name] {
			got[name] = textOrNumber
		}
	}
	// The rules of dates read a time.Time or a date.Date too.
	maps.DeleteFunc(got, func(name string, _ textRule) bool { _, dated := dateRules[name]; return dated })
	if !maps.Equal(got, textRules) {
		t.Errorf("the framework's rules that read text are\n%v\nbut textRules has\n%v", got, textRules)
	}
}
