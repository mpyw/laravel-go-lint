package oracle_test

import (
	"fmt"
	"net/http/httptest"
	"reflect"
	"runtime"
	"strings"
	"testing"

	"go.laravel.com/web"

	"example.com/app/web/failnil"
)

// TestFailIsGivenNilExactlyWhereItIsReported runs each case of package
// failnil, whose response holds the framework's error. failnil.Unsure isn't
// here: the analyzer is silent on it.
func TestFailIsGivenNilExactlyWhereItIsReported(t *testing.T) {
	for _, c := range failnil.Handlers {
		fn := runtime.FuncForPC(reflect.ValueOf(c).Pointer())
		file, line := fn.FileLine(fn.Entry())
		t.Run(fmt.Sprintf("%d", line), func(t *testing.T) {
			message := ""
			if err := c(web.NewRequest(httptest.NewRequest("GET", "/", nil))).Cause(); err != nil && err.Error() == "web: Fail needs an error, but it was given nil" {
				message = strings.TrimPrefix(err.Error(), "web: ")
			}
			switch wants := wantsAt(t, file, line); {
			case len(wants) == 0 && message != "":
				t.Errorf("no analyzer reports it: %s", message)
			case len(wants) > 0 && matching(wants, message) == nil:
				t.Errorf("the framework says %q, not %v", message, wants)
			}
		})
	}
}
