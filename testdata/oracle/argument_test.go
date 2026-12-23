package oracle_test

import (
	"context"
	"fmt"
	"regexp"
	"slices"
	"testing"
	"time"

	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"

	"example.com/app/validation/delimiter"
	"example.com/app/validation/layout"
)

// formatMessage is what the framework says of a text that fails rule.DateFormat,
// rule.Regex, or rule.NotRegex, or the message that a case gives the rule.
var formatMessage = regexp.MustCompile(`^(The text field must match the format .*\.|The text field format is invalid\.|Wrong\.)$`)

// ruleOnText tells what a rule does with a text.
func ruleOnText(built validation.Rule, text string) string {
	return outcome(formatMessage, func() (validation.Errors, error) {
		form := struct {
			Text string `json:"text"`
		}{text}

		return validation.Validate(context.Background(), &form, rule.Field(&form.Text, built))
	})
}

// writtenDates are some dates and times in many forms.
func writtenDates() []string {
	var texts []string
	for _, at := range []time.Time{
		time.Date(2024, time.February, 29, 8, 9, 7, 0, time.UTC),
		time.Date(1999, time.December, 31, 23, 59, 58, 123456789, time.FixedZone("JST", 9*60*60)),
		time.Date(2006, time.January, 2, 15, 4, 5, 0, time.UTC),
	} {
		for _, form := range []string{
			time.Layout, time.ANSIC, time.UnixDate, time.RubyDate, time.RFC822, time.RFC822Z, time.RFC850, time.RFC1123, time.RFC1123Z,
			time.RFC3339, time.RFC3339Nano, time.Kitchen, time.Stamp, time.StampNano, time.DateTime, time.DateOnly, time.TimeOnly,
			"2006/01/02", "02/01/2006", "01/02/2006", "2/1/2006", "1/2/2006", "2/1/06", "02.01.2006", "20060102", "2006-01", "2006", "January 2, 2006",
			"02/01/2006 15:04", "2006-01-02 15:04", "2006-01-02T15:04", "15:04", "Monday", "January", "2", "1",
		} {
			texts = append(texts, at.Format(form))
		}
	}

	return texts
}

// TestALayoutWithoutADateAcceptsOnlyItself runs each case of package layout
// against the framework. Every rule must pass the texts that its case gives. A
// rule with a want must fail every date, in whatever form. One without passes
// two texts or more, so it reads something in them.
//
// layout.Unsure isn't here: the analyzer is silent on it.
func TestALayoutWithoutADateAcceptsOnlyItself(t *testing.T) {
	if len(layout.Layouts) == 0 {
		t.Error("Layouts has no cases")
	}
	for _, c := range layout.Layouts {
		file, line := startOf(c)
		t.Run(fmt.Sprintf("Layouts:%d", line), func(t *testing.T) {
			built, accepted := c()
			for _, text := range accepted {
				if got := ruleOnText(built, text); got != rulePasses {
					t.Errorf("the rule %s for %q, which its case says it accepts", got, text)
				}
			}
			if len(wantsAt(t, file, line)) == 0 {
				if len(accepted) < 2 {
					t.Error("the case gives one text, which may be the layout")
				}

				return
			}
			for _, text := range writtenDates() {
				if got := ruleOnText(built, text); got != ruleFails {
					t.Errorf("the rule %s for %q, but an analyzer says that it accepts only %q", got, text, accepted)
				}
			}
		})
	}
}

// TestAPatternThatNoTextMatches runs each case of package delimiter against the
// framework. A rule.Regex with a want must fail the text that its case gives,
// and the texts of the other cases, and a rule.NotRegex with one must pass them.
// Without a want, the pattern matches the text of its case. So does each pattern
// of Fixes, which the reports tell to write.
//
// delimiter.Unsure isn't here: the analyzer is silent on it.
func TestAPatternThatNoTextMatches(t *testing.T) {
	groups := map[string][]delimiter.Case{"Regexes": delimiter.Regexes, "NotRegexes": delimiter.NotRegexes, "Fixes": delimiter.Fixes}
	texts := []string{"/", "//", "/a/", "/abc/", "/abc/i", "^a$", "/^a$/", "/^[a-z]+$/", "/\na\n/"}
	for _, cases := range groups {
		for _, c := range cases {
			_, text := c()
			texts = append(texts, text)
		}
	}
	for group, cases := range groups {
		if len(cases) == 0 {
			t.Errorf("%s has no cases", group)
		}
		matched, unmatched := rulePasses, ruleFails
		if group == "NotRegexes" {
			matched, unmatched = ruleFails, rulePasses
		}
		for _, c := range cases {
			file, line := startOf(c)
			t.Run(fmt.Sprintf("%s:%d", group, line), func(t *testing.T) {
				built, text := c()
				if len(wantsAt(t, file, line)) == 0 {
					if got := ruleOnText(built, text); got != matched {
						t.Errorf("the rule %s for %q, which its pattern matches", got, text)
					}

					return
				}
				for _, text := range slices.Compact(slices.Sorted(slices.Values(texts))) {
					if got := ruleOnText(built, text); got != unmatched {
						t.Errorf("the rule %s for %q, but an analyzer says that no text matches its pattern", got, text)
					}
				}
			})
		}
	}
}
