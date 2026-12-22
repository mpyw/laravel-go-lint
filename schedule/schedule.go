// Package schedule defines an analyzer that reports a go.laravel.com/schedule
// task that Schedule.Check rejects, which stops the application from
// booting: a cron expression, time of day, or numeric frequency the
// scheduler can't parse, a command line it can't split, an overlap lock
// without a lifetime, or a kind of task and an option that don't go
// together. It reads a task built in one statement, from its constructor,
// such as s.Command("emails:send").Cron("0 0 * * 8"), on the schedule s
// that a schedule function, func(context.Context, *schedule.Schedule),
// receives. It reports the framework's message at the call that wrote the
// field or option, or failed.
package schedule

import (
	"golang.org/x/tools/go/analysis"
	"golang.org/x/tools/go/analysis/passes/inspect"

	"github.com/mpyw/laravel-go-lint/internal/schedule/chain"
)

// Analyzer reports schedule tasks that Schedule.Check rejects.
var Analyzer = &analysis.Analyzer{
	Name:     "schedule",
	Doc:      "report go.laravel.com/schedule tasks that Schedule.Check rejects: a cron expression, time of day, or frequency the scheduler can't parse, or a task's kind and options that don't go together",
	URL:      "https://mpyw.github.io/laravel-go-lint/scheduling/#what-it-reports",
	Requires: []*analysis.Analyzer{inspect.Analyzer},
	Run: func(pass *analysis.Pass) (any, error) {
		chain.Run(pass)
		return nil, nil
	},
}
