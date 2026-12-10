package cron

import (
	"time"

	"go.laravel.com/schedule"
)

// Job is a job type the analyzer can't name, since %T prints the
// dynamic type of the value it holds.
type Job interface{ Handle() }

// Box is a generic job, whose %T the analyzer doesn't spell.
type Box[T any] struct{ V T }

var (
	name  = "report"
	line  = "emails:send"
	path  = "report.log"
	args  = []string{"--force"}
	days  = []time.Weekday{time.Monday}
	d     = time.Minute
	job   Job
	task  = S.Call("report", run)
	queue = make(chan int)
)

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
	func(_ Ctx, s *Sched) { s.Job(42).HourlyAt(60) },
	// An output it can't read may be empty or not.
	func(_ Ctx, s *Sched) { s.Call("report", run).SendOutputTo(path).HourlyAt(60) },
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
	// A command the application doesn't register fails first with "the
	// application has no command named reports:missing". Analyze.sound
	// takes the registry as holding the task's command, and
	// Analyze.registry_needed shows this case.
	func(_ Ctx, s *Sched) { s.Command("reports:missing").HourlyAt(60) }, // want `the task reports:missing: the cron expression "60 \* \* \* \*": the minute "60" isn't from 0 to 59`
}
