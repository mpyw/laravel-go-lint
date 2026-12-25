package oracle_test

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"go.laravel.com/web"

	norules "example.com/app/web/unrun"
	"example.com/app/web/unrun/publisher/drafts"
	"example.com/app/web/unrun/publisher/posts"
	"example.com/app/web/unrun/validated"
)

// TestAReadFormRunsNoRules runs each case of package unrun with an empty object, which
// the rules of each form refuse. A call with a want must give no error, and the call that
// the report names, which package validated has at the same place, must give a 422.
//
// The cases of the program publisher have their reports at its main function. It saves a post
// without its rules, and publishes it with them, so that call has none.
//
// unrun.Silent isn't here: the analyzer is silent on it.
func TestAReadFormRunsNoRules(t *testing.T) {
	run := func(read func(r *web.Request) error) error {
		request := httptest.NewRequest("POST", "/", strings.NewReader("{}"))
		request.Header.Set("Content-Type", "application/json")

		return read(web.NewRequest(request))
	}
	if len(norules.Cases) != len(validated.Cases) {
		t.Fatal("a case has no call that follows its report")
	}
	for i, c := range norules.Cases {
		file, line := placeOf(c)
		t.Run(fmt.Sprintf("Cases:%d", line), func(t *testing.T) {
			if len(wantsAt(t, file, line)) == 0 {
				t.Error("no analyzer reports the case")
			}
			if err := run(c); err != nil {
				t.Errorf("an analyzer says that the call runs no rules, but it gives %v", err)
			}
			if err := run(validated.Cases[i]); web.StatusOf(err) != http.StatusUnprocessableEntity {
				t.Errorf("the call that the report names gives %v", err)
			}
		})
	}
	if len(drafts.Cases) != len(posts.Cases) {
		t.Fatal("a case of the program has no call that follows its report")
	}
	var starts []int
	for _, c := range drafts.Cases {
		_, line := placeOf(c)
		starts = append(starts, line)
	}
	wants := commandWants(t, "web/unrun/publisher", starts)
	for i, c := range drafts.Cases {
		t.Run(fmt.Sprintf("Drafts:%d", starts[i]), func(t *testing.T) {
			if len(wants[starts[i]]) != 1 {
				t.Errorf("the case has the wants %v", wants[starts[i]])
			}
			if err := run(c); err != nil {
				t.Errorf("an analyzer says that the call runs no rules, but it gives %v", err)
			}
			if err := run(posts.Cases[i]); web.StatusOf(err) != http.StatusUnprocessableEntity {
				t.Errorf("the call that the report names gives %v", err)
			}
		})
	}
	t.Run("a draft", func(t *testing.T) {
		if err := run(drafts.Store); err != nil {
			t.Errorf("a draft without a title gives %v", err)
		}
		if err := run(posts.Store); web.StatusOf(err) != http.StatusUnprocessableEntity {
			t.Errorf("a post without a title gives %v", err)
		}
	})
	t.Run("a form that Validate panics on", func(t *testing.T) {
		defer func() {
			if got := fmt.Sprint(recover()); !strings.Contains(got, "unexported embedded struct") {
				t.Errorf("Validate panics with %s, so the silence is wrong", got)
			}
		}()
		_ = run(validated.Refuse)
	})
}
