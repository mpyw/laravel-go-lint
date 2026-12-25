package oracle_test

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"go.laravel.com/web"

	norules "example.com/app/web/unrun"
	"example.com/app/web/unrun/validated"
)

// TestAReadFormRunsNoRules runs each case of package unrun with an empty object, which
// the rules of each form refuse. A call with a want must give no error, and the call that
// the report names, which package validated has at the same place, must give a 422.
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
}
