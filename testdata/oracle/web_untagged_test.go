package oracle_test

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"go.laravel.com/web"

	"example.com/app/web/untagged"
	tagged "example.com/app/web/untagged/fixed"
)

// TestTagsOfOtherLibrariesDoNothing runs each case of package untagged with an input that
// its tags would refuse, or name. A rule's tag checks nothing, and a name's tag fills
// nothing. Package fixed has the form of each kind as the report says to write it.
//
// untagged.Silent isn't here: the analyzer is silent on it.
func TestTagsOfOtherLibrariesDoNothing(t *testing.T) {
	const body = `{"email": "nope", "user_role": "admin"}`
	run := func(read func(r *web.Request) (string, error)) (string, error) {
		request := httptest.NewRequest("POST", "/?page_number=0", strings.NewReader(body))
		request.Header.Set("Content-Type", "application/json")

		return read(web.NewRequest(request))
	}
	// The values that each case reads of its form.
	want := []string{"nope", "", "", "nope", "nope", "nope", "nope", "nope", "nope", "nope"}
	if len(untagged.Cases) != len(want) {
		t.Fatal("a case has no value that it reads")
	}
	for i, c := range untagged.Cases {
		t.Run(fmt.Sprintf("Cases:%d", i), func(t *testing.T) {
			if got, err := run(c); got != want[i] || err != nil {
				t.Errorf("the case reads %q, and gives %v", got, err)
			}
		})
	}
	for i, want := range []string{"", "adminnope", "", ""} {
		got, err := run(tagged.Cases[i])
		if i == 1 {
			if got != want || err != nil {
				t.Errorf("fixed case %d reads %q, and gives %v", i, got, err)
			}
		} else if web.StatusOf(err) != http.StatusUnprocessableEntity {
			t.Errorf("fixed case %d gives %v", i, err)
		}
	}
}
