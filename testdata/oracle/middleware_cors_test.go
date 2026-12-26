package oracle_test

import (
	"fmt"
	"net/http/httptest"
	"regexp"
	"testing"

	"go.laravel.com"
	"go.laravel.com/middleware"
	"go.laravel.com/web"

	"example.com/app/app/cors"
)

// TestCORSLetsTheReportedOriginIn runs each case of package cors on a stack, and
// sends a request from the origin that a report names. For a report on
// credentials, which names none, the origin is a site of its own. The framework
// must answer that the origin may read the response. cors.Right and Literals
// aren't here: the analyzer is silent.
func TestCORSLetsTheReportedOriginIn(t *testing.T) {
	named := regexp.MustCompile(`^\^?(https?://\S+) can read`)
	// Each case, and the function that has its wants.
	type given struct {
		run cors.Case
		at  any
	}
	cases := []given{{func(s *web.Stack) {
		m := &laravel.Middleware{Global: *s}
		cors.Options.Middleware(m, nil)
		*s = m.Global
	}, cors.Open}}
	for _, c := range cors.Cases {
		cases = append(cases, given{c, c})
	}
	for _, c := range cases {
		file, start, end := linesOf(t, c.at)
		t.Run(fmt.Sprintf("%d", start), func(t *testing.T) {
			stack := web.Stack{middleware.HandleCORS{}}
			c.run(&stack)
			handler := stack[0]
			wants := 0
			for line := start; line <= end; line++ {
				for _, want := range wantsAt(t, file, line) {
					wants++
					origin, credentials := "https://another.test", "true"
					// The want is the report, quoted for regexp.
					if m := named.FindStringSubmatch(unquoted(want.String())); m != nil {
						origin, credentials = m[1], ""
					}
					request := httptest.NewRequest("GET", "/api/users", nil)
					request.Header.Set("Origin", origin)
					res := handler.Handle(web.NewRequest(request), func(*web.Request) *web.Response { return web.NoContent() })
					if got := res.Header.Get("Access-Control-Allow-Origin"); got != origin {
						t.Errorf("the origin %s is answered with %q", origin, got)
					}
					if got := res.Header.Get("Access-Control-Allow-Credentials"); credentials != "" && got != credentials {
						t.Errorf("the origin %s is answered with credentials %q", origin, got)
					}
				}
			}
			if wants == 0 {
				t.Error("no want")
			}
		})
	}
}

// unquoted is a text that regexp.QuoteMeta has quoted.
func unquoted(s string) string {
	return regexp.MustCompile(`\\(.)`).ReplaceAllString(s, "$1")
}
