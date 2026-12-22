package oracle_test

import (
	"context"
	"net/http/httptest"
	"strings"

	"go.laravel.com/web"

	"example.com/app/validation/each"
	"example.com/app/validation/regex"
	"example.com/app/validation/sometimes"
)

// validationArea is the cases of the rules of go.laravel.com/validation/rule
// that panic when they are built, of the forms with a misplaced
// validation.Sometimes, and of the rule.Each given to a field without items.
// regex.Unsure, sometimes.Unsure, and each.Unsure aren't here: the analyzer is
// silent on them, and the framework panics. Neither is
// sometimes.Once, whose wants are outside its cases.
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
			if ok && (strings.HasSuffix(rest, " can only be used as a direct struct field") || strings.HasPrefix(rest, "rule.Each on ")) {
				return rest, true
			}

			return got, strings.HasPrefix(got, "regexp: ")
		},
	}
	for name, cases := range map[string][]func(*web.Request){
		"validation/each.Calls":          each.Calls,
		"validation/each.Rules":          each.Rules,
		"validation/each.Fields":         each.Fields,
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
