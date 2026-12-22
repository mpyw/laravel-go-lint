package oracle_test

import (
	"context"
	"net/http/httptest"
	"strings"

	"go.laravel.com/web"

	"example.com/app/validation/regex"
	"example.com/app/validation/sometimes"
)

// validationArea is the cases of the rules of go.laravel.com/validation/rule
// that panic when they are built, and of the forms with a misplaced
// validation.Sometimes. regex.Unsure and sometimes.Unsure aren't here: the
// analyzer is silent on them, and the framework panics. Neither is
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
			form := strings.HasSuffix(got, " can only be used as a direct struct field")
			if form {
				got = strings.TrimPrefix(got, "validation: ")
			}

			return got, form || strings.HasPrefix(got, "regexp: ")
		},
	}
	for name, cases := range map[string][]func(*web.Request){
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
