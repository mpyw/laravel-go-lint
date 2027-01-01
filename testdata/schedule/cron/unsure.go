package cron

import (
	"context"
	"time"

	queuejob "go.laravel.com/queue"
	"go.laravel.com/schedule"
)

// Box is a generic job, whose %T the analyzer doesn't spell.
type Box[T any] struct{ V T }

// Handle runs the job.
func (Box[T]) Handle(context.Context) error { return nil }

var (
	name = "report"
	line = "emails:send"
	path = "report.log"
	args = []string{"--force"}
	days = []time.Weekday{time.Monday}
	d    = time.Minute
	// job is one that the analyzer can't name, since %T prints the type of the value it holds.
	job   queuejob.Job
	task  = S.Call("report", run)
	queue = make(chan int)
)

// These return a method's arguments, all of them in one call.
func times() (string, string)                      { return "08:00", "nine" }
func hours() (int, int)                            { return 9, 24 }
func hoursAt() (int, int, int)                     { return 9, 24, 0 }
func dayAt() (int, string)                         { return 0, "10:00" }
func weekdayAt() (time.Weekday, string)            { return 8, "10:00" }
func daysAt() (int, int, string)                   { return 1, 32, "10:00" }
func dateAt() (time.Month, int, string)            { return 13, 1, "10:00" }
func weekdays() (time.Weekday, time.Weekday)       { return 1, 8 }
func lines() (string, string)                      { return "emails:send", "--force" }
func named() (string, func(context.Context) error) { return "report", run }

// Unsure are the cases the analyzer stays silent on because it can't read
// a value that decides the framework's message, and one that shows the
// command registry it takes as holding the command. The oracle doesn't run
// them: with any value the framework gives the problem, or with an
// unregistered command, another one. So analysistest checks them only.
var Unsure = []func(Ctx, *Sched){
	// An earlier time it can't read may fail first, and At may write the
	// minute that HourlyAt then overwrites: "nine" fails with the time.
	func(_ Ctx, s *Sched) { s.Call("report", run).At(at).HourlyAt(60) },
	func(_ Ctx, s *Sched) { s.Call("report", run).Between(at, "nine") },
	func(_ Ctx, s *Sched) { s.Call("report", run).Cron(expr).HourlyAt(60).Cron("* * *") },
	func(_ Ctx, s *Sched) { s.Call("report", run).WithoutOverlappingFor(d).HourlyAt(60) },
	// The fields hold a number it can't read.
	func(_ Ctx, s *Sched) { s.Call("report", run).HourlyAt(n).Days(9) },
	func(_ Ctx, s *Sched) { s.Call("report", run).Days(days...) },
	func(_ Ctx, s *Sched) { s.Call("report", run).TwiceDaily(n, 24) },
	// The message names the task, by a name it can't read.
	func(_ Ctx, s *Sched) { s.Call(name, run).HourlyAt(60) },
	func(_ Ctx, s *Sched) { s.Call("\xff", run).HourlyAt(60) },
	func(_ Ctx, s *Sched) { s.Call("report", run).Name(name).HourlyAt(60) },
	func(_ Ctx, s *Sched) { s.Command(line).HourlyAt(60) },
	func(_ Ctx, s *Sched) { s.Command("emails:send", args...).HourlyAt(60) },
	func(_ Ctx, s *Sched) { s.Command("emails:send", name).HourlyAt(60) },
	func(_ Ctx, s *Sched) { s.Command("emails:send", "é").HourlyAt(60) },
	func(_ Ctx, s *Sched) { s.Exec(name).HourlyAt(60) },
	func(_ Ctx, s *Sched) { s.Exec("node", "é").HourlyAt(60) },
	func(_ Ctx, s *Sched) { s.Job(job).HourlyAt(60) },
	func(_ Ctx, s *Sched) { s.Job(Box[int]{}).HourlyAt(60) },
	// The arguments are one call of several results, which the analyzer
	// doesn't read.
	func(_ Ctx, s *Sched) { s.Call("report", run).Between(times()) },
	func(_ Ctx, s *Sched) { s.Call("report", run).UnlessBetween(times()) },
	func(_ Ctx, s *Sched) { s.Call("report", run).TwiceDaily(hours()) },
	func(_ Ctx, s *Sched) { s.Call("report", run).TwiceDailyAt(hoursAt()) },
	func(_ Ctx, s *Sched) { s.Call("report", run).WeeklyOn(weekdayAt()) },
	func(_ Ctx, s *Sched) { s.Call("report", run).Days(weekdays()) },
	func(_ Ctx, s *Sched) { s.Call("report", run).MonthlyOn(dayAt()) },
	func(_ Ctx, s *Sched) { s.Call("report", run).DaysOfMonth(hours()) },
	func(_ Ctx, s *Sched) { s.Call("report", run).TwiceMonthly(daysAt()) },
	func(_ Ctx, s *Sched) { s.Call("report", run).QuarterlyOn(dayAt()) },
	func(_ Ctx, s *Sched) { s.Call("report", run).YearlyOn(dateAt()) },
	func(_ Ctx, s *Sched) { s.Call(named()).HourlyAt(60) },
	func(_ Ctx, s *Sched) { s.Command(lines()).HourlyAt(60) },
	func(_ Ctx, s *Sched) { s.Exec(lines()).HourlyAt(60) },
	// An output, queue, or connection it can't read may be empty or not,
	// which decides a kind check and silences the checks after it.
	func(_ Ctx, s *Sched) { s.Call("report", run).SendOutputTo(path).HourlyAt(60) },
	func(_ Ctx, s *Sched) { s.Call("report", run).SendOutputTo(path).OnQueue("emails").Hourly() },
	func(_ Ctx, s *Sched) { s.Command("schedule:run").OnConnection(name).Hourly() },
	func(_ Ctx, s *Sched) { s.Command("emails:send").OnQueue(name).HourlyAt(60) },
	// A name it can't read silences a kind check's report too.
	func(_ Ctx, s *Sched) { s.Call(name, run).SendOutputTo("x").Hourly() },
	// A lifetime it can't read may fail first.
	func(_ Ctx, s *Sched) { s.Command("schedule:run").WithoutOverlappingFor(d).Hourly() },
	// The task is in a variable, which other code may configure.
	func(Ctx, *Sched) { task.HourlyAt(60) },
	func(Ctx, *Sched) { (*schedule.Task).HourlyAt(task, 60) },
	func(Ctx, *Sched) { (task.HourlyAt)(60) },
	func(Ctx, *Sched) { ((task).HourlyAt)(60) },
	func(Ctx, *Sched) { <-queue },
	func(_ Ctx, s *Sched) { s.UseCache(nil) },
	func(Ctx, *Sched) { time.Now().Day() },
	func(Ctx, *Sched) { time.Sleep(0) },
	func(Ctx, *Sched) { _ = run(nil) },
	func(Ctx, *Sched) { run(nil) },
	// A command the application doesn't register fails before the parse
	// with "the application has no command named reports:missing".
	// Analyze.sound takes the registry as holding the command of a task
	// whose problem is the parse's, and Analyze.registry_needed shows this
	// case. The kind checks come before the registry, so their reports
	// need no such hypothesis (Analyze.sound_task).
	func(_ Ctx, s *Sched) { s.Command("reports:missing").HourlyAt(60) }, // want `the task reports:missing: the cron expression "60 \* \* \* \*": the minute "60" isn't from 0 to 59`
}
