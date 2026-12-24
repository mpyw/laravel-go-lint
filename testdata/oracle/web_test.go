package oracle_test

import (
	"context"
	"net/http/httptest"
	"regexp"
	"strings"

	"go.laravel.com/web"

	"example.com/app/web/authorize"
	"example.com/app/web/binding"
	"example.com/app/web/target"
)

// webWords matches the panics that webform reports. It leaves out those of an
// Authorize method that the framework runs on nil.
var webWords = regexp.MustCompile(`^the Authorize method of |^nested struct .* Authorize|^unexported embedded |^embedded non-struct type | needs? a non-nil pointer|^field .* has (unbindable|unknown transform|transform) |^cannot bind request input into `)

// webArea is the cases of the forms that web.Request is given: those with a field
// that input can't bind to, those with an Authorize method, and those that aren't
// a pointer to a struct. binding.Unsure, authorize.Unsure, and target.Unsure
// aren't here: the analyzer is silent on them, and the framework panics on most.
// Neither are binding.Once and authorize.Once, whose wants are outside their
// cases.
var webArea = func() area {
	a := area{
		groups:  map[string][]func(){},
		origins: map[string][]any{},
		use:     func(context.Context) {},
		outcome: func(run func()) (string, bool) {
			got, ok := strings.CutPrefix(panicOf(run), "web: ")

			return got, ok && webWords.MatchString(got)
		},
	}
	for name, cases := range map[string][]func(*web.Request){
		"web/binding.Types":        binding.Types,
		"web/binding.Transforms":   binding.Transforms,
		"web/authorize.Signatures": authorize.Signatures,
		"web/authorize.Nested":     authorize.Nested,
		"web/authorize.Embedded":   authorize.Embedded,
		"web/target.Destinations":  target.Destinations,
	} {
		for _, c := range cases {
			a.groups[name] = append(a.groups[name], func() { c(web.NewRequest(httptest.NewRequest("GET", "/", nil))) })
			a.origins[name] = append(a.origins[name], c)
		}
	}

	return a
}()
