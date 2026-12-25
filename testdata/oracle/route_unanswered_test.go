package oracle_test

import (
	"fmt"
	"net/http/httptest"
	"testing"

	"go.laravel.com/routing"
	"go.laravel.com/web"

	"example.com/app/route/unanswered"
)

// TestTheReportedRoutesAnswerNothing boots the routes of each case of package
// unanswered, and sends the request. A case with a want gets the status that
// shows that the reported constraint or fallback did nothing.
// unanswered.Unsure and unanswered.Apart aren't here: the analyzer is silent.
func TestTheReportedRoutesAnswerNothing(t *testing.T) {
	for _, c := range unanswered.Cases {
		file, start, end := linesOf(t, c.Routes)
		t.Run(fmt.Sprintf("%d", start), func(t *testing.T) {
			wants := 0
			for line := start; line <= end; line++ {
				wants += len(wantsAt(t, file, line))
			}
			route := routing.New()
			c.Routes(route)
			handler, err := route.Handler()
			if err != nil {
				t.Fatal(err)
			}
			if got := handler(web.NewRequest(httptest.NewRequest("GET", c.URL, nil))).Status; got != c.Status {
				t.Errorf("%d wants, and %s gets %d, not %d", wants, c.URL, got, c.Status)
			}
		})
	}
}
