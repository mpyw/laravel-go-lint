package oracle_test

import (
	"context"
	"net/http/httptest"
	"regexp"
	"strings"

	"go.laravel.com/web"

	"example.com/app/validation/each"
	"example.com/app/validation/moment"
	"example.com/app/validation/pointer"
	"example.com/app/validation/regex"
	"example.com/app/validation/signature"
	"example.com/app/validation/signature/given"
	"example.com/app/validation/signature/nested"
	"example.com/app/validation/signature/order"
	"example.com/app/validation/signature/request"
	"example.com/app/validation/sometimes"
)

// validationWords matches the panics of package validation that the analyzers
// report. It leaves out the one of a JSON name with path syntax, which
// validationrule reports at a field pointer, since validation.Validate says the
// same of a form's type, which no analyzer reports. It also leaves out those of
// an embedded interface's Rules method, which don't say to declare a func.
var validationWords = regexp.MustCompile(` can only be used as a direct struct field$|^rule\.Each on |^cannot reference |^field pointer of type .* (does not point to|refers to an unexported)|^the Rules method of .* declare it as func |^rule\.\w+ (takes a field pointer, |requires a (valid date\.Date|non-zero time\.Time) )`)

// validationArea is the cases of the rules of go.laravel.com/validation/rule
// that panic when they are built, of the forms with a misplaced
// validation.Sometimes or a Rules method that can't be called, of the rule.Each
// given to a field without items, and of the pointers that aren't of a form's
// field. regex.Unsure, moment.Unsure, sometimes.Unsure, unsure.Unsure,
// each.Unsure, and pointer.Unsure aren't here: the analyzers are silent on them, and the
// framework panics. Neither are sometimes.Once and own.Calls, whose wants are
// outside their cases.
var validationArea = func() area {
	a := area{
		groups: map[string][]func(){
			"validation/regex.Patterns": regex.Patterns,
			"validation/regex.Imports":  regex.Imports,
			"validation/moment.Moments": moment.Moments,
		},
		origins: map[string][]any{},
		use:     func(context.Context) {},
		outcome: func(run func()) (string, bool) {
			got := panicOf(run)
			if rest, ok := strings.CutPrefix(got, "validation: "); ok {
				return rest, validationWords.MatchString(rest)
			}

			return got, strings.HasPrefix(got, "regexp: ")
		},
	}
	for name, cases := range map[string][]func(*web.Request){
		"validation/each.Calls":                 each.Calls,
		"validation/each.Rules":                 each.Rules,
		"validation/each.Fields":                each.Fields,
		"validation/pointer.Refused":            pointer.Refused,
		"validation/pointer.Outside":            pointer.Outside,
		"validation/pointer.Rules":              pointer.Rules,
		"validation/pointer.Taken":              pointer.Taken,
		"validation/signature.Signatures":       signature.Signatures,
		"validation/signature/given.Given":      given.Given,
		"validation/signature/order.Order":      order.Order,
		"validation/signature/nested.Places":    nested.Places,
		"validation/signature/request.Requests": request.Requests,
		"validation/sometimes.Calls":            sometimes.Calls,
		"validation/sometimes.Places":           sometimes.Places,
		"validation/sometimes.Validates":        sometimes.Validates,
	} {
		for _, c := range cases {
			a.groups[name] = append(a.groups[name], func() { c(web.NewRequest(httptest.NewRequest("GET", "/", nil))) })
			a.origins[name] = append(a.origins[name], c)
		}
	}

	return a
}()
