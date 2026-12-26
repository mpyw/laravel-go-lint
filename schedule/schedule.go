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
//
// And it reports a call of go.laravel.com/task that panics for its
// arguments: Map or Each given a constant limit below 1, or First given no
// functions.
//
// Two reports are in words of ours, since the framework says nothing: a task whose cron
// fields never name a day that exists, such as February 30, never runs, and a program of
// Schedule.Exec that is a whole command line is never started.
//
// And, in words of ours too, a task that is due at other times than its chain reads: one
// whose Between lets it run at none of them, one whose frequency method replaces a time or
// day that an earlier one set, a Monthly or a Yearly with a day of the week, which runs on
// either day, and one that only picks a day, such as Mondays, which runs each minute of it.
package schedule

import (
	"golang.org/x/tools/go/analysis"
	"golang.org/x/tools/go/analysis/passes/inspect"

	"github.com/mpyw/laravel-go-lint/internal/schedule/chain"
	"github.com/mpyw/laravel-go-lint/internal/schedule/program"
	"github.com/mpyw/laravel-go-lint/internal/schedule/task"
	"github.com/mpyw/laravel-go-lint/internal/schedule/tick"
)

// Analyzer reports schedule tasks that Schedule.Check rejects, ticks that
// laravel.New rejects, and calls of package task that panic.
var Analyzer = &analysis.Analyzer{
	Name:     "schedule",
	Doc:      "report go.laravel.com/schedule tasks that Schedule.Check rejects: a cron expression, time of day, or frequency the scheduler can't parse, or a task's kind and options that don't go together; laravel.Tick literals that laravel.New rejects; and calls of go.laravel.com/task's Map, Each, and First that panic for a limit below 1 or no functions; tasks that never run, since their cron fields name no day that exists; programs of Schedule.Exec that are whole command lines; and tasks that are due at other times than their chains read, such as Daily().Between of hours without midnight, At(..).Weekly(), Monthly().Mondays(), and Mondays() alone",
	URL:      "https://mpyw.github.io/laravel-go-lint/latest/scheduling/#schedule",
	Requires: []*analysis.Analyzer{inspect.Analyzer},
	Run: func(pass *analysis.Pass) (any, error) {
		chain.Run(pass)
		tick.Run(pass)
		task.Run(pass)
		program.Run(pass)
		return nil, nil
	},
}
