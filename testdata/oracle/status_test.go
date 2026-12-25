package oracle_test

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"reflect"
	"runtime"
	"testing"

	"go.laravel.com/web"

	"example.com/app/web/status"
)

// TestAStatusIsA500ExactlyWhereItIsReported runs each case of package status. A
// case with a want, at the call or at the StatusCode method of the error that
// it fails with, answers with a 500 instead of the status that the want names.
// status.Unsure isn't here: the analyzer is silent on it.
func TestAStatusIsA500ExactlyWhereItIsReported(t *testing.T) {
	for _, c := range status.Cases {
		at := runtime.FuncForPC(reflect.ValueOf(c.At).Pointer())
		file, line := at.FileLine(at.Entry())
		t.Run(fmt.Sprintf("%d", line), func(t *testing.T) {
			got := c.Handler(web.NewRequest(httptest.NewRequest("GET", "/", nil))).Status
			if got != c.Status {
				t.Errorf("answers %d, not %d", got, c.Status)
			}
			if len(wantsAt(t, file, line)) > 0 && got != http.StatusInternalServerError {
				t.Errorf("an analyzer reports it, but it answers %d", got)
			}
		})
	}
}
