package oracle_test

import (
	"context"
	"fmt"
	"reflect"
	"regexp"
	"runtime"
	"strings"
	"testing"

	"go.laravel.com/validation"

	"example.com/app/validation/database"
)

// ruleMessage is what the framework says of a field that fails a database
// rule, which doesn't tell why, or the message that a case gives the rule.
var ruleMessage = regexp.MustCompile(`^(The selected .* is invalid\.|The .* has already been taken\.|Wrong\.)$`)

// TestADatabaseRuleFailsWithoutAQuery runs each case of package database
// against the framework, with no database. The reports are in our words, since
// the framework's don't tell why the rule fails, so the cases aren't an area.
// A rule with a want must fail, and one without must ask for the database,
// which panics. The rules of database.Skipped have a want, but no value to
// check, so nothing may happen.
//
// database.Unsure isn't here: the analyzer is silent on it.
func TestADatabaseRuleFailsWithoutAQuery(t *testing.T) {
	const (
		fails  = "fails without a query"
		asks   = "asks for the database"
		passes = "passes without a query"
	)
	for group, cases := range map[string][]database.Case{
		"Rules": database.Rules, "Fields": database.Fields, "Elements": database.Elements, "Inputs": database.Inputs, "Skipped": database.Skipped,
	} {
		if len(cases) == 0 {
			t.Errorf("%s has no cases", group)
		}
		for _, c := range cases {
			fn := runtime.FuncForPC(reflect.ValueOf(c).Pointer())
			file, line := fn.FileLine(fn.Entry())
			t.Run(fmt.Sprintf("%s:%d", group, line), func(t *testing.T) {
				want := asks
				if len(wantsAt(t, file, line)) > 0 {
					want = fails
				}
				if group == "Skipped" {
					want = passes
				}
				var errs validation.Errors
				var err error
				panicked := panicOf(func() { errs, err = c(context.Background()) })
				var got string
				switch {
				case strings.Contains(panicked, "needs the application's context"):
					got = asks
				case panicked != "" || err != nil:
					got = fmt.Sprintf("panics with %q, or returns the error %v", panicked, err)
				case len(errs) == 0:
					got = passes
				case len(errs) == 1 && len(errs[0].Messages) == 1 && ruleMessage.MatchString(errs[0].Messages[0]):
					got = fails
				default:
					got = fmt.Sprintf("fails with %v", errs)
				}
				if got != want {
					t.Errorf("the rule %s, but by its want it %s", got, want)
				}
			})
		}
	}
}
