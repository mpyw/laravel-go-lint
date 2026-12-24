package oracle_test

import (
	"encoding/json"
	"fmt"
	"net/http/httptest"
	"regexp"
	"slices"
	"strings"
	"testing"

	"go.laravel.com/validation"
	"go.laravel.com/web"

	"example.com/app/validation/size"
)

// sizeMessage is what the framework says of a field that fails a rule of
// package size's cases: a size rule, or one that compares dates.
var sizeMessage = regexp.MustCompile(`^(The .* field must (not )?(be|have|contain) (accepted|declined|at least|between|more than|less than|greater than|a date (after|before)|\d).*\.|Wrong\.)$`)

// TestASizeRuleFailsWithoutASize runs each case of package size against the
// framework, with values of the size 1, 2, and 3. The reports are in our words,
// since the framework's don't tell why the rule fails. A rule with a want must
// fail for all three. One without must pass for one and fail for another, which
// shows that it measured them.
//
// size.Unsure isn't here: the analyzer is silent on it.
func TestASizeRuleFailsWithoutASize(t *testing.T) {
	for group, cases := range map[string][]size.Case{
		"Rules": size.Rules, "Fields": size.Fields, "Pairs": size.Pairs, "Dates": size.Dates, "Elements": size.Elements, "Inputs": size.Inputs,
	} {
		if len(cases) == 0 {
			t.Errorf("%s has no cases", group)
		}
		for _, c := range cases {
			file, line := startOf(c)
			t.Run(fmt.Sprintf("%s:%d", group, line), func(t *testing.T) {
				want := []string{ruleFails, rulePasses}
				if len(wantsAt(t, file, line)) > 0 {
					want = []string{ruleFails}
				}
				var got []string
				for n := 1; n <= 3; n++ {
					r := sizing(t, n)
					got = append(got, outcome(sizeMessage, func() (validation.Errors, error) { return c(r, n) }))
				}
				if each := slices.Compact(slices.Sorted(slices.Values(got))); !slices.Equal(each, want) {
					t.Errorf("for the sizes 1, 2, and 3 the rule %v, but by its want each of %v must be there, and nothing else", got, want)
				}
			})
		}
	}
}

// sizing returns a request that gives the fields of package size's form values
// of the size n, and those that they are compared with values of the size 2.
func sizing(t *testing.T, n int) *web.Request {
	t.Helper()
	shipping := map[string]string{}
	for _, key := range []string{"a", "b", "c"}[:n] {
		shipping[key] = "x"
	}
	body, err := json.Marshal(map[string]any{
		"active":    n > 1,
		"hidden":    n > 1,
		"starts_at": fmt.Sprintf("2026-01-0%dT00:00:00Z", n),
		"due":       fmt.Sprintf("2026-01-0%d", n),
		"title":     strings.Repeat("a", n),
		"copies":    n,
		"shipping":  shipping,
		"extra":     n,
		"short":     "aa",
		"least":     2,
		"day":       "2026-01-02",
		"visible":   true,
	})
	if err != nil {
		t.Fatal(err)
	}
	r := httptest.NewRequest("POST", "/", strings.NewReader(string(body)))
	r.Header.Set("Content-Type", "application/json")

	return web.NewRequest(r)
}
