package oracle_test

import (
	"fmt"
	"net/http/httptest"
	"regexp"
	"strings"
	"testing"

	"go.laravel.com/validation"
	"go.laravel.com/web"

	"example.com/app/validation/dated"
)

// dateMessage is what the framework says of a field that fails a date rule,
// which doesn't tell that no value passes, or the message that a case gives the
// rule.
var dateMessage = regexp.MustCompile(`^(The .* field must be (a valid date|a date (after|before|equal to) .*)\.|The .* field must match the format .*\.|Wrong\.)$`)

// comparedMessage is that of a rule that compares dates alone.
var comparedMessage = regexp.MustCompile(`^The .* field must be a date (after|before) .*\.$`)

// TestADateRuleFailsOnAnotherKindOfDate runs each case of package dated against
// the framework, with a request that has a good value for every field. The
// reports are in our words, since the framework's don't tell why the rule fails.
// A rule with a want must fail, and one without must pass, or, in dated.Today,
// ask for the application's clock, which only a rule that has read a date does.
// The rules of dated.Skipped have a want, but no value to check, so they pass.
//
// dated.Unsure isn't here: the analyzer is silent on it.
func TestADateRuleFailsOnAnotherKindOfDate(t *testing.T) {
	const asks = "asks for the clock"
	for group, cases := range map[string][]dated.Case{
		"Rules": dated.Rules, "Fields": dated.Fields, "Limits": dated.Limits, "Elements": dated.Elements,
		"Texts": dated.Texts, "Layouts": dated.Layouts, "Direct": dated.Direct, "Skipped": dated.Skipped, "Today": dated.Today,
	} {
		if len(cases) == 0 {
			t.Errorf("%s has no cases", group)
		}
		for _, c := range cases {
			file, line := startOf(c)
			t.Run(fmt.Sprintf("%s:%d", group, line), func(t *testing.T) {
				want := rulePasses
				if group == "Today" {
					want = asks
				}
				if len(wantsAt(t, file, line)) > 0 && group != "Skipped" {
					want = ruleFails
				}
				r := httptest.NewRequest("POST", "/", strings.NewReader(dated.Body))
				r.Header.Set("Content-Type", "application/json")
				message := dateMessage
				if group == "Layouts" {
					// The text must match its layout.
					message = comparedMessage
				}
				got := outcome(message, func() (validation.Errors, error) { return c(web.NewRequest(r)) })
				if strings.Contains(got, "date.Now needs the application's context") {
					got = asks
				}
				if got != want {
					t.Errorf("the rule %s, but by its want it %s", got, want)
				}
			})
		}
	}
}
