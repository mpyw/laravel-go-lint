package oracle_test

import (
	"context"
	"strings"

	"example.com/app/schedule/task"
)

// taskArea is the cases of go.laravel.com/task's functions, which panic
// for their arguments. task.Unsure isn't here: the analyzer is silent on
// it, and the framework panics.
var taskArea = area{
	groups: map[string][]func(){
		"schedule/task.Calls":   task.Calls,
		"schedule/task.Imports": task.Imports,
	},
	use: func(ctx context.Context) { task.Ctx = ctx },
	outcome: func(run func()) (string, bool) {
		got := panicOf(run)

		return got, strings.HasPrefix(got, "task.")
	},
}
