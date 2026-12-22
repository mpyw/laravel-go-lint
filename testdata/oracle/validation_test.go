package oracle_test

import (
	"context"
	"net/http/httptest"
	"regexp"
	"strings"

	"go.laravel.com/web"

	"example.com/app/validation/each"
	"example.com/app/validation/pointer"
	"example.com/app/validation/regex"
	"example.com/app/validation/sometimes"
)

// validationWords matches the panics of package validation that the analyzer
// reports. It leaves out the one of a JSON name with path syntax, which the
// analyzer reports at a field pointer, since validation.Validate says the same
// of a form's type, which it doesn't report.
var validationWords = regexp.MustCompile(` can only be used as a direct struct field$|^rule\.Each on |^cannot reference |^field pointer of type .* (does not point to|refers to an unexported)`)

// validationArea is the cases of the rules of go.laravel.com/validation/rule
// that panic when they are built, of the forms with a misplaced
// validation.Sometimes, of the rule.Each given to a field without items, and
// of the pointers that aren't of a form's field. regex.Unsure,
// sometimes.Unsure, each.Unsure, and pointer.Unsure aren't here: the analyzer
// is silent on them, and the framework panics. Neither is sometimes.Once,
// whose wants are outside its cases.
var validationArea = func() area {
	a := area{
		groups: map[string][]func(){
			"validation/regex.Patterns": regex.Patterns,
			"validation/regex.Imports":  regex.Imports,
		},
		origins: map[string][]any{},
		use:     func(context.Context) {},
		outcome: func(run func()) (string, bool) {
			got := panicOf(run)
			rest, ok := strings.CutPrefix(got, "validation: ")
			if ok && validationWords.MatchString(rest) {
				return rest, true
			}

			return got, strings.HasPrefix(got, "regexp: ")
		},
	}
	for name, cases := range map[string][]func(*web.Request){
		"validation/each.Calls":          each.Calls,
		"validation/each.Rules":          each.Rules,
		"validation/each.Fields":         each.Fields,
		"validation/pointer.Refused":     pointer.Refused,
		"validation/pointer.Outside":     pointer.Outside,
		"validation/pointer.Rules":       pointer.Rules,
		"validation/pointer.Taken":       pointer.Taken,
		"validation/sometimes.Calls":     sometimes.Calls,
		"validation/sometimes.Places":    sometimes.Places,
		"validation/sometimes.Validates": sometimes.Validates,
	} {
		for _, c := range cases {
			a.groups[name] = append(a.groups[name], func() { c(web.NewRequest(httptest.NewRequest("GET", "/", nil))) })
			a.origins[name] = append(a.origins[name], c)
		}
	}

	return a
}()
