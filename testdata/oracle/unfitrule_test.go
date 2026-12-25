package oracle_test

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http/httptest"
	"regexp"
	"strings"
	"testing"

	"go.laravel.com/validation"
	"go.laravel.com/web"

	"example.com/app/validation/bounds"
	"example.com/app/validation/custom"
	"example.com/app/validation/selfsame"
	"example.com/app/validation/untext"
)

// unfitMessage is what the framework says of a field that fails a rule of the
// cases of these packages.
var unfitMessage = regexp.MustCompile(`^(The .*\.|Wrong\.|No\.|Other\.)$`)

// unfitRequest returns a request with a value in every field of package
// untext's form that fits its type.
func unfitRequest(t *testing.T) *web.Request {
	t.Helper()
	body, err := json.Marshal(map[string]any{
		"title": "abc", "mail": "a@b.com", "secret": "abcdefgh", "plain": "abcdefgh", "age": 42, "active": true,
		"amount": "1.5", "at": "2026-01-02T00:00:00Z", "due": "2026-01-02", "slug": "a", "tags": []string{"a@b.com"},
		"address": map[string]string{"city": "x"},
	})
	if err != nil {
		t.Fatal(err)
	}
	r := httptest.NewRequestWithContext(context.Background(), "POST", "/", strings.NewReader(string(body)))
	r.Header.Set("Content-Type", "application/json")

	return web.NewRequest(r)
}

// TestARuleThatNoValuePasses runs each case of packages untext, bounds, and
// selfsame against the framework, with a value that fits the field. The reports
// are in our words, since the framework's don't tell why the rule fails, or it
// says nothing. A rule with a want must fail, or pass when the report says that
// it never fails, and one without must pass.
//
// The Unsure cases of each aren't here: the analyzer is silent on them.
func TestARuleThatNoValuePasses(t *testing.T) {
	for group, cases := range map[string][]func(*web.Request) (validation.Errors, error){
		"untext.Text": untext.Text, "untext.Passwords": untext.Passwords, "untext.Items": untext.Items, "untext.Collections": untext.Collections,
		"untext.Passing": untext.Passing, "untext.Inputs": untext.Inputs,
		"bounds.Never": bounds.Never, "bounds.Passing": bounds.Passing,
		"selfsame.Fails": selfsame.Fails, "selfsame.Dateless": selfsame.Dateless, "selfsame.Never": selfsame.Never, "selfsame.Passing": selfsame.Passing,
	} {
		if len(cases) == 0 {
			t.Errorf("%s has no cases", group)
		}
		for _, c := range cases {
			file, line := startOf(c)
			t.Run(fmt.Sprintf("%s:%d", group, line), func(t *testing.T) {
				want := rulePasses
				if wants := wantsAt(t, file, line); len(wants) > 0 && !strings.Contains(wants[0].String(), "never fails") {
					want = ruleFails
				}
				r := unfitRequest(t)
				if got := outcome(unfitMessage, func() (validation.Errors, error) { return c(r) }); got != want {
					t.Errorf("the rule %s, but by its want it %s", got, want)
				}
			})
		}
	}
}

// TestOnlyANumberThatIsntFiniteIsAnExceptionToItself runs each case of
// selfsame.NotFinite against the framework: the rule does the opposite of what the
// report says of every other value, as the validation page tells. A request can't
// give the values.
func TestOnlyANumberThatIsntFiniteIsAnExceptionToItself(t *testing.T) {
	for _, c := range selfsame.NotFinite {
		file, line := startOf(c)
		want := rulePasses
		if strings.Contains(wantsAt(t, file, line)[0].String(), "never fails") {
			want = ruleFails
		}
		if got := outcome(unfitMessage, func() (validation.Errors, error) { return c(unfitRequest(t)) }); got != want {
			t.Errorf("selfsame.NotFinite:%d: the rule %s, not %s", line, got, want)
		}
	}
	for _, value := range []string{"NaN", "Inf", "-Infinity", "1e999"} {
		for contentType, body := range map[string]string{
			"application/json":                  `{"ratio": "` + value + `"}`,
			"application/x-www-form-urlencoded": "ratio=" + value,
		} {
			r := httptest.NewRequestWithContext(context.Background(), "POST", "/", strings.NewReader(body))
			r.Header.Set("Content-Type", contentType)
			if err := selfsame.Bound(web.NewRequest(r)); err == nil {
				t.Errorf("a request of %s gives a %s", contentType, value)
			}
		}
	}
}

// TestARuleWhoseMethodIsUnseen runs each case of package custom against the
// framework. Each rule of a form's own fails when it runs. One whose Implicit is
// unseen doesn't run on a blank field, and has a want. One whose Bail is unseen runs,
// and one whose Bail is seen never does, so neither has a want.
//
// custom.Unsure isn't here: the analyzer is silent on it.
func TestARuleWhoseMethodIsUnseen(t *testing.T) {
	for group, g := range map[string]struct {
		cases []custom.Case
		fails int
		wants bool
	}{
		"Unseen": {custom.Unseen, 0, true}, "Seen": {custom.Seen, 1, false}, "Checked": {custom.Checked, 1, false},
		"Off": {custom.Off, 0, false}, "Blank": {custom.Blank, 0, false},
	} {
		for _, c := range g.cases {
			file, line := startOf(c)
			t.Run(fmt.Sprintf("%s:%d", group, line), func(t *testing.T) {
				if got := len(wantsAt(t, file, line)) > 0; got != g.wants {
					t.Errorf("the case has a want: %t", got)
				}
				errs, err := c(web.NewRequest(httptest.NewRequestWithContext(context.Background(), "GET", "/", nil)))
				if err != nil {
					t.Fatal(err)
				}
				got := 0
				for _, e := range errs {
					got += len(e.Messages)
				}
				if got != g.fails {
					t.Errorf("the rules fail %d times, not %d: %v", got, g.fails, errs)
				}
			})
		}
	}
}
