package oracle_test

import (
	"context"
	"strings"

	"example.com/app/validation/regex"
)

// validationArea is the cases of the rules of go.laravel.com/validation/rule
// that panic when they are built. regex.Unsure isn't here: the analyzer is
// silent on it, and the framework panics.
var validationArea = area{
	groups: map[string][]func(){
		"validation/regex.Patterns": regex.Patterns,
		"validation/regex.Imports":  regex.Imports,
	},
	use: func(context.Context) {},
	outcome: func(run func()) (string, bool) {
		got := panicOf(run)

		return got, strings.HasPrefix(got, "regexp: ")
	},
}
