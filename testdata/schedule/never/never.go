// Package never holds the tasks whose cron fields name a day that no year has.
package never

import (
	"context"
	"time"

	"go.laravel.com/schedule"
)

// month isn't a constant, so a case with it is silent.
var month = time.February

var (
	name = "p"
	life = time.Minute
)

// run does nothing.
func run(context.Context) error { return nil }

// Cases are schedule functions that each add one task.
var Cases = []func(context.Context, *schedule.Schedule){
	func(_ context.Context, s *schedule.Schedule) { s.Call("a", run).YearlyOn(time.February, 30, "00:00") }, // want `the task a never runs, since no month of the cron expression "0 0 30 2 \*" has a day 30 or later`
	func(_ context.Context, s *schedule.Schedule) { s.Call("b", run).Cron("0 0 31 4 *") },                   // want `the task b never runs, since no month of the cron expression "0 0 31 4 \*" has a day 31 or later`
	func(_ context.Context, s *schedule.Schedule) { s.Call("c", run).Cron("0 0 31 2,4,6,9,11 *") },          // want `the task c never runs, since no month of the cron expression "0 0 31 2,4,6,9,11 \*" has a day 31 or later`
	func(_ context.Context, s *schedule.Schedule) { s.Call("d", run).Cron("0 0 30,31 feb *") },              // want `the task d never runs, since no month of the cron expression "0 0 30,31 feb \*" has a day 30 or later`
	func(_ context.Context, s *schedule.Schedule) { s.Call("e", run).Cron("0 0 31 4-6/2 *") },               // want `the task e never runs, since no month of the cron expression "0 0 31 4-6/2 \*" has a day 31 or later`
	func(_ context.Context, s *schedule.Schedule) {
		s.Call("f", run).Cron("0 0 30-31/9223372036854775000 2/9223372036854775000 *") // want `the task f never runs, since no month of the cron expression "0 0 30-31/9223372036854775000 2/9223372036854775000 \*" has a day 30 or later`
	},
	func(_ context.Context, s *schedule.Schedule) { s.Call("g", run).DaysOfMonth(31).Cron("0 0 31 11 *") }, // want `the task g never runs, since no month of the cron expression "0 0 31 11 \*" has a day 31 or later`
	func(_ context.Context, s *schedule.Schedule) {
		s.Call("g2", run).
			Cron("0 0 30 2 *"). // want `the task g2 never runs, since no month of the cron expression "0 0 30 2 \*" has a day 30 or later`
			Name("g2")
	},
	func(_ context.Context, s *schedule.Schedule) { s.Call("i2", run).Cron("0 0 L,30 2 *") },
	func(_ context.Context, s *schedule.Schedule) { s.Call("k2", run).Cron("0 0 31,30 4 *") },
	func(_ context.Context, s *schedule.Schedule) { s.Call("m2", run).Cron("0 0 31 2/3 *") },
	// February 29 comes every leap year, on each day of the week in turn.
	func(_ context.Context, s *schedule.Schedule) { s.Call("h", run).Cron("0 0 29 2 *") },
	// The last day is a day of every month.
	func(_ context.Context, s *schedule.Schedule) { s.Call("i", run).Cron("0 0 30,L 2 *") },
	// With a day of the week, either day will do.
	func(_ context.Context, s *schedule.Schedule) { s.Call("j", run).Cron("0 0 30 2 MON") },
	// Some month has the day.
	func(_ context.Context, s *schedule.Schedule) { s.Call("k", run).Cron("0 0 31 4,5 *") },
	func(_ context.Context, s *schedule.Schedule) { s.Call("l", run).Cron("0 0 31 */2 *") },
	func(_ context.Context, s *schedule.Schedule) { s.Call("m", run).Cron("0 0 31 2-3 *") },
	func(_ context.Context, s *schedule.Schedule) { s.Call("n", run).MonthlyOn(31, "00:00") },
	func(_ context.Context, s *schedule.Schedule) { s.Call("o", run).Cron("0 0 * 2 *") },
	// A later call writes the day again.
	func(_ context.Context, s *schedule.Schedule) { s.Call("q", run).Cron("0 0 30 2 *").DaysOfMonth(1) },
}

// Unsure are tasks that the analyzer can't tell of: a value that it can't read may
// stop the boot, or write another day.
var Unsure = []func(context.Context, *schedule.Schedule){
	// The month isn't known.
	func(_ context.Context, s *schedule.Schedule) { s.Call("p", run).YearlyOn(month, 30, "00:00") },
	// The name isn't known, or a call before may have failed, or a kind check may.
	func(_ context.Context, s *schedule.Schedule) { s.Call(name, run).Cron("0 0 30 2 *") },
	func(_ context.Context, s *schedule.Schedule) {
		s.Call("r", run).WithoutOverlappingFor(life).Cron("0 0 30 2 *")
	},
	func(_ context.Context, s *schedule.Schedule) { s.Call("t", run).SendOutputTo(name).Cron("0 0 30 2 *") },
}

// Panics is a task whose expression the framework panics on as it reads it.
func Panics(_ context.Context, s *schedule.Schedule) {
	s.Call("u", run).Cron("1/9223372036854775807 0 30 2 *")
}
