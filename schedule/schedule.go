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
//
// It also reports a laravel.Tick literal that laravel.New rejects, which
// stops the boot in the same way: one without a name, a Run function, or a
// positive interval, one with the name of another tick of its list, or one
// whose jitter isn't shorter than its interval. It reads the ticks of a
// laravel.Options literal that is returned, or given to laravel.New or
// laravel.Run, and those a Register function gives to Registrar.Ticks.
package schedule

import (
	"golang.org/x/tools/go/analysis"
	"golang.org/x/tools/go/analysis/passes/inspect"

	"github.com/mpyw/laravel-go-lint/internal/schedule/chain"
	"github.com/mpyw/laravel-go-lint/internal/schedule/tick"
)

// Analyzer reports schedule tasks that Schedule.Check rejects, and ticks
// that laravel.New rejects.
var Analyzer = &analysis.Analyzer{
	Name:     "schedule",
	Doc:      "report go.laravel.com/schedule tasks that Schedule.Check rejects: a cron expression, time of day, or frequency the scheduler can't parse, or a task's kind and options that don't go together; and laravel.Tick literals that laravel.New rejects",
	URL:      "https://mpyw.github.io/laravel-go-lint/scheduling/#what-it-reports",
	Requires: []*analysis.Analyzer{inspect.Analyzer},
	Run: func(pass *analysis.Pass) (any, error) {
		chain.Run(pass)
		tick.Run(pass)
		return nil, nil
	},
}
