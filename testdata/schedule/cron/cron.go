// Package cron holds the cases of go.laravel.com/schedule tasks whose cron
// fields and times the schedule analyzer checks. Each case is a schedule
// function, shaped as laravel.New calls one, and adds its task to the
// schedule s it receives. The oracle runs each case on a new schedule S,
// then holds Schedule.Check's error to its want.
package cron

import (
	"context"
	"time"

	"go.laravel.com/schedule"
)

// S is the schedule a case adds its task to. The oracle makes a new one
// for each case, with Commands as the application's commands.
var S = schedule.New(schedule.Config{Commands: Commands})

// Ctx and Sched shorten a case's signature, func(_ Ctx, s *Sched), which
// is func(context.Context, *schedule.Schedule).
type (
	Ctx   = context.Context
	Sched = schedule.Schedule
)

// Commands are the commands the cases schedule, which the application
// registers.
var Commands = []string{"emails:send", "reports:build"}

// Digest is a job.
type Digest struct{}

// Handle runs the job.
func (Digest) Handle(context.Context) error { return nil }

func run(context.Context) error { return nil }

// expr, at, and n hold values the framework accepts, which the analyzer
// can't read.
var (
	expr = "* * * * *"
	at   = "08:00"
	n    = 5
)

// Cron are the cases of Cron.
var Cron = []func(Ctx, *Sched){
	func(_ Ctx, s *Sched) { s.Command("emails:send").Cron("*/5 8-17 * * MON-FRI") },
	func(_ Ctx, s *Sched) { s.Command("emails:send").Cron("0 0 L * *") },
	func(_ Ctx, s *Sched) { s.Command("emails:send").Cron("0 0 * * 7") },
	func(_ Ctx, s *Sched) { s.Command("emails:send").Cron("0 0 1,15 jan,DEC ſun") },
	func(_ Ctx, s *Sched) { s.Command("emails:send").Cron("0-59/15 */2 L,1 FEB-nov 1-5/2") },
	func(_ Ctx, s *Sched) { s.Command("emails:send").Cron(expr) },
	func(_ Ctx, s *Sched) { s.Command("emails:send").Cron("*/5 8-17 * *") },                   // want `the task emails:send: the cron expression "\*/5 8-17 \* \*" needs five fields, such as \*/5 8-17 \* \* MON-FRI$`
	func(_ Ctx, s *Sched) { s.Command("emails:send").Cron("0 0 * * 8") },                      // want `the task emails:send: the cron expression "0 0 \* \* 8": the day of the week "8" isn't from 0 to 7`
	func(_ Ctx, s *Sched) { s.Command("emails:send").Cron("0  0 * * 8") },                     // want `the task emails:send: the cron expression "0 0 \* \* 8": the day of the week "8" isn't from 0 to 7`
	func(_ Ctx, s *Sched) { s.Command("emails:send").Cron("*/0 * * * *") },                    // want `the task emails:send: the cron expression "\*/0 \* \* \* \*": the minute step "0" isn't a whole number above zero`
	func(_ Ctx, s *Sched) { s.Command("emails:send").Cron("* 17-8 * * *") },                   // want `the task emails:send: the cron expression "\* 17-8 \* \* \*": the hour range "17-8" runs backward(?<hint> \(to go past 23, write 17-23,0-8\))$`
	func(_ Ctx, s *Sched) { s.Command("emails:send").Cron("* * * FOO *") },                    // want `the task emails:send: the cron expression "\* \* \* FOO \*": the month "FOO" isn't from 1 to 12`
	func(_ Ctx, s *Sched) { s.Command("emails:send").Cron("* * L,32 * *") },                   // want `the task emails:send: the cron expression "\* \* L,32 \* \*": the day of the month "32" isn't from 1 to 31`
	func(_ Ctx, s *Sched) { s.Command("emails:send").Cron("* * * * -1") },                     // want `the task emails:send: the cron expression "\* \* \* \* -1": the day of the week "" isn't from 0 to 7(?<hint> \("-1" is read as a range without a start\))$`
	func(_ Ctx, s *Sched) { s.Command("emails:send").Cron("* * * * MON-") },                   // want `the task emails:send: the cron expression "\* \* \* \* MON-": the day of the week "" isn't from 0 to 7$`
	func(_ Ctx, s *Sched) { s.Command("emails:send").Cron("* * * * 1/x") },                    // want `the task emails:send: the cron expression "\* \* \* \* 1/x": the day of the week step "x" isn't a whole number above zero`
	func(_ Ctx, s *Sched) { s.Command("emails:send").Cron("60 24 * * *") },                    // want `the task emails:send: the cron expression "60 24 \* \* \*": the minute "60" isn't from 0 to 59`
	func(_ Ctx, s *Sched) { s.Command("emails:send").Cron("0/9223372036854775807 99 * * *") }, // want `the task emails:send: the cron expression "0/9223372036854775807 99 \* \* \*": the hour "99" isn't from 0 to 23`
	// The minute's loop passes the largest int, wraps, and panics on a
	// negative shift before the hour is read. The panic is a runtime
	// error, not the framework's words, so the analyzer is silent.
	func(_ Ctx, s *Sched) { s.Command("emails:send").Cron("1/9223372036854775807 99 * * *") },
	// A range that runs backward is two, up to the end of its field and from its start.
	func(_ Ctx, s *Sched) { s.Command("emails:send").Cron("50-0 * * * *") },    // want `the task emails:send: the cron expression "50-0 \* \* \* \*": the minute range "50-0" runs backward(?<hint> \(to go past 59, write 50-59,0\))$`
	func(_ Ctx, s *Sched) { s.Command("emails:send").Cron("59-10 * * * *") },   // want `the task emails:send: the cron expression "59-10 \* \* \* \*": the minute range "59-10" runs backward(?<hint> \(to go past 59, write 59,0-10\))$`
	func(_ Ctx, s *Sched) { s.Command("emails:send").Cron("0 0 25-5 * *") },    // want `the task emails:send: the cron expression "0 0 25-5 \* \*": the day of the month range "25-5" runs backward(?<hint> \(to go past 31, write 25-31,1-5\))$`
	func(_ Ctx, s *Sched) { s.Command("emails:send").Cron("0 0 1 nov-2 *") },   // want `the task emails:send: the cron expression "0 0 1 nov-2 \*": the month range "nov-2" runs backward(?<hint> \(to go past DEC, write nov-DEC,1-2\))$`
	func(_ Ctx, s *Sched) { s.Command("emails:send").Cron("0 0 1 11-FEB *") },  // want `the task emails:send: the cron expression "0 0 1 11-FEB \*": the month range "11-FEB" runs backward(?<hint> \(to go past 12, write 11-12,JAN-FEB\))$`
	func(_ Ctx, s *Sched) { s.Command("emails:send").Cron("0 0 * * FRI-MON") }, // want `the task emails:send: the cron expression "0 0 \* \* FRI-MON": the day of the week range "FRI-MON" runs backward(?<hint> \(to go past SAT, write FRI-SAT,SUN-MON\))$`
	func(_ Ctx, s *Sched) { s.Command("emails:send").Cron("0 0 * * SAT-SUN") }, // want `the task emails:send: the cron expression "0 0 \* \* SAT-SUN": the day of the week range "SAT-SUN" runs backward(?<hint> \(to go past SAT, write SAT,SUN\))$`
	func(_ Ctx, s *Sched) { s.Command("emails:send").Cron("0 0 * * 7-1") },     // want `the task emails:send: the cron expression "0 0 \* \* 7-1": the day of the week range "7-1" runs backward(?<hint> \(to go past 6, write 7,0-1\))$`
	func(_ Ctx, s *Sched) { s.Command("emails:send").Cron("0 24-5 * * *") },    // want `the task emails:send: the cron expression "0 24-5 \* \* \*": the hour "24" isn't from 0 to 23$`
	// The steps of the two would start again at midnight.
	func(_ Ctx, s *Sched) { s.Command("emails:send").Cron("0 17-8/2 * * *") }, // want `the task emails:send: the cron expression "0 17-8/2 \* \* \*": the hour range "17-8" runs backward$`
	// The hours after midnight are those of the next day, and the minutes of the next hour.
	func(_ Ctx, s *Sched) { s.Command("emails:send").Cron("* 17-8 * * MON") }, // want `the task emails:send: the cron expression "\* 17-8 \* \* MON": the hour range "17-8" runs backward$`
	func(_ Ctx, s *Sched) { s.Command("emails:send").Cron("50-10 17 * * *") }, // want `the task emails:send: the cron expression "50-10 17 \* \* \*": the minute range "50-10" runs backward$`
	// What the hints say to write.
	func(_ Ctx, s *Sched) { s.Command("emails:send").Cron("* 17-23,0-8 * * *") },
	func(_ Ctx, s *Sched) { s.Command("emails:send").Cron("50-59,0 * * * *") },
	func(_ Ctx, s *Sched) { s.Command("emails:send").Cron("59,0-10 * * * *") },
	func(_ Ctx, s *Sched) { s.Command("emails:send").Cron("0 0 25-31,1-5 * *") },
	func(_ Ctx, s *Sched) { s.Command("emails:send").Cron("0 0 1 nov-DEC,1-2 *") },
	func(_ Ctx, s *Sched) { s.Command("emails:send").Cron("0 0 1 11-12,JAN-FEB *") },
	func(_ Ctx, s *Sched) { s.Command("emails:send").Cron("0 0 * * FRI-SAT,SUN-MON") },
	func(_ Ctx, s *Sched) { s.Command("emails:send").Cron("0 0 * * SAT,SUN") },
	func(_ Ctx, s *Sched) { s.Command("emails:send").Cron("0 0 * * 7,0-1") },
	func(_ Ctx, s *Sched) { s.Command("emails:send").Days(time.Monday).At("08:00") },
	func(_ Ctx, s *Sched) { s.Command("emails:send").DaysOfMonth(1) },
	func(_ Ctx, s *Sched) { s.Command("emails:send # a comment").Hourly() },
}

// Times are the cases of the methods that take a time of day.
var Times = []func(Ctx, *Sched){
	func(_ Ctx, s *Sched) { s.Command("emails:send").At("8:00") },
	func(_ Ctx, s *Sched) { s.Command("emails:send").DailyAt("23:59") },
	func(_ Ctx, s *Sched) { s.Command("emails:send").At(at) },
	func(_ Ctx, s *Sched) { s.Command("emails:send").Between("08:00", "17:00") },
	func(_ Ctx, s *Sched) { s.Command("emails:send").DailyAt("8am") },                      // want `the task emails:send: the time "8am" isn't a time of day such as 13:00`
	func(_ Ctx, s *Sched) { s.Command("emails:send").At("25:00") },                         // want `the task emails:send: the time "25:00" isn't a time of day such as 13:00`
	func(_ Ctx, s *Sched) { s.Command("emails:send").At("08:0") },                          // want `the task emails:send: the time "08:0" isn't a time of day such as 13:00`
	func(_ Ctx, s *Sched) { s.Command("emails:send").At(" 8:00") },                         // want `the task emails:send: the time " 8:00" isn't a time of day such as 13:00`
	func(_ Ctx, s *Sched) { s.Command("emails:send").Between("08:00", "nine") },            // want `the task emails:send: the time "nine" isn't a time of day such as 13:00`
	func(_ Ctx, s *Sched) { s.Command("emails:send").UnlessBetween("24:00", "nine") },      // want `the task emails:send: the time "24:00" isn't a time of day such as 13:00`
	func(_ Ctx, s *Sched) { s.Command("emails:send").WeeklyOn(time.Monday, "8") },          // want `the task emails:send: the time "8" isn't a time of day such as 13:00`
	func(_ Ctx, s *Sched) { s.Command("emails:send").MonthlyOn(1, "x") },                   // want `the task emails:send: the time "x" isn't a time of day such as 13:00`
	func(_ Ctx, s *Sched) { s.Command("emails:send").TwiceMonthly(1, 15, "13:60") },        // want `the task emails:send: the time "13:60" isn't a time of day such as 13:00`
	func(_ Ctx, s *Sched) { s.Command("emails:send").LastDayOfMonth("1300") },              // want `the task emails:send: the time "1300" isn't a time of day such as 13:00`
	func(_ Ctx, s *Sched) { s.Command("emails:send").QuarterlyOn(1, "") },                  // want `the task emails:send: the time "" isn't a time of day such as 13:00`
	func(_ Ctx, s *Sched) { s.Command("emails:send").YearlyOn(time.March, 1, "12:00:00") }, // want `the task emails:send: the time "12:00:00" isn't a time of day such as 13:00`
}

// Frequencies are the cases of the methods that write a number into a
// field, which the framework checks only when it parses the fields.
var Frequencies = []func(Ctx, *Sched){
	func(_ Ctx, s *Sched) {
		s.Command("emails:send").EveryMinute().EverySecond().EveryTwoSeconds().EveryFiveSeconds().
			EveryTenSeconds().EveryFifteenSeconds().EveryTwentySeconds().EveryThirtySeconds().
			EveryTwoMinutes().EveryThreeMinutes().EveryFourMinutes().EveryFiveMinutes().
			EveryTenMinutes().EveryFifteenMinutes().EveryThirtyMinutes().Hourly().
			EveryTwoHours().EveryThreeHours().EveryFourHours().EverySixHours().Daily().Weekly().
			Weekdays().Weekends().Mondays().Tuesdays().Wednesdays().Thursdays().Fridays().
			Saturdays().Sundays().Monthly().Quarterly().Yearly().Cron("* * * * *")
	},
	func(_ Ctx, s *Sched) { s.Command("emails:send").YearlyOn(time.February, 29, "00:00") },
	func(_ Ctx, s *Sched) { s.Command("emails:send").QuarterlyOn(31, "23:00").TwiceDailyAt(0, 23, 59) },
	func(_ Ctx, s *Sched) { s.Command("emails:send").HourlyAt(n) },
	func(_ Ctx, s *Sched) { s.Command("emails:send").HourlyAt(60) },             // want `the task emails:send: the cron expression "60 \* \* \* \*": the minute "60" isn't from 0 to 59`
	func(_ Ctx, s *Sched) { s.Command("emails:send").HourlyAt(-1) },             // want `the task emails:send: the cron expression "-1 \* \* \* \*": the minute "" isn't from 0 to 59(?<hint> \("-1" is read as a range without a start\))$`
	func(_ Ctx, s *Sched) { s.Command("emails:send").MonthlyOn(0, "10:00") },    // want `the task emails:send: the cron expression "0 10 0 \* \*": the day of the month "0" isn't from 1 to 31`
	func(_ Ctx, s *Sched) { s.Command("emails:send").TwiceDaily(9, 24) },        // want `the task emails:send: the cron expression "0 9,24 \* \* \*": the hour "24" isn't from 0 to 23`
	func(_ Ctx, s *Sched) { s.Command("emails:send").TwiceDailyAt(1, 2, 75) },   // want `the task emails:send: the cron expression "75 1,2 \* \* \*": the minute "75" isn't from 0 to 59`
	func(_ Ctx, s *Sched) { s.Command("emails:send").Days() },                   // want `the task emails:send: the cron expression "\* \* \* \* " needs five fields, such as \*/5 8-17 \* \* MON-FRI(?<hint> \(give Days a day, such as time\.Monday\))$`
	func(_ Ctx, s *Sched) { s.Command("emails:send").DaysOfMonth() },            // want `the task emails:send: the cron expression "0 0  \* \*" needs five fields, such as \*/5 8-17 \* \* MON-FRI(?<hint> \(give DaysOfMonth a day, such as 1\))$`
	func(_ Ctx, s *Sched) { s.Command("emails:send").Days(time.Weekday(9)) },    // want `the task emails:send: the cron expression "\* \* \* \* 9": the day of the week "9" isn't from 0 to 7`
	func(_ Ctx, s *Sched) { s.Command("emails:send").DaysOfMonth(1, 32) },       // want `the task emails:send: the cron expression "0 0 1,32 \* \*": the day of the month "32" isn't from 1 to 31`
	func(_ Ctx, s *Sched) { s.Command("emails:send").YearlyOn(13, 1, "00:00") }, // want `the task emails:send: the cron expression "0 0 1 13 \*": the month "13" isn't from 1 to 12`
}

// Names are the cases that show each name a task's message gives it.
var Names = []func(Ctx, *Sched){
	func(_ Ctx, s *Sched) { s.Call("report", run).HourlyAt(60) },                            // want `the task report: the cron expression "60 \* \* \* \*": the minute "60" isn't from 0 to 59`
	func(_ Ctx, s *Sched) { s.Command("  emails:send --force  ").HourlyAt(60) },             // want `the task emails:send --force: the cron expression "60 \* \* \* \*": the minute "60" isn't from 0 to 59`
	func(_ Ctx, s *Sched) { s.Command("emails:send", "it's", "--to=a b", "").HourlyAt(60) }, // want `the task emails:send 'it'\\''s' '--to=a b' '': the cron expression "60 \* \* \* \*": the minute "60" isn't from 0 to 59`
	func(_ Ctx, s *Sched) { s.Exec("node", "scripts/report.js").HourlyAt(60) },              // want `the task node scripts/report\.js: the cron expression "60 \* \* \* \*": the minute "60" isn't from 0 to 59`
	func(_ Ctx, s *Sched) { s.Shell("node a.js | gzip").HourlyAt(60) },                      // want `the task node a\.js \| gzip: the cron expression "60 \* \* \* \*": the minute "60" isn't from 0 to 59`
	func(_ Ctx, s *Sched) { s.Job(Digest{}).HourlyAt(60) },                                  // want `the task cron\.Digest: the cron expression "60 \* \* \* \*": the minute "60" isn't from 0 to 59`
	func(_ Ctx, s *Sched) { s.Job(&Digest{}).HourlyAt(60) },                                 // want `the task \*cron\.Digest: the cron expression "60 \* \* \* \*": the minute "60" isn't from 0 to 59`
	func(_ Ctx, s *Sched) { s.Call("report", run).Name("renamed").HourlyAt(60) },            // want `the task renamed: the cron expression "60 \* \* \* \*": the minute "60" isn't from 0 to 59`
	func(_ Ctx, s *Sched) { s.Call("report", run).HourlyAt(60).Name("later") },              // want `the task later: the cron expression "60 \* \* \* \*": the minute "60" isn't from 0 to 59`
	// A name may hold ": ", which the message gives as it is.
	func(_ Ctx, s *Sched) { s.Call("a: b", run).HourlyAt(60) }, // want `the task a: b: the cron expression "60 \* \* \* \*": the minute "60" isn't from 0 to 59`
	// The framework splits the line into words, which command and kind
	// checks read, and names the task by the line.
	func(_ Ctx, s *Sched) { s.Command(`emails:send  "a \"b\" \d" 'x y' e\ f # note`).HourlyAt(60) }, // want `the task emails:send  "a \\"b\\" \\d" 'x y' e\\ f # note: the cron expression "60 \* \* \* \*": the minute "60" isn't from 0 to 59`
}

// Kinds are the cases of a task's kind and options. check reads a method
// that failed first, then the kind checks in order, then the fields. The
// command registry comes after the kind checks: an unregistered command
// fails in words that aren't this analyzer's, and it stays silent.
var Kinds = []func(Ctx, *Sched){
	func(_ Ctx, s *Sched) { s.Job(Digest{}).OnQueue("emails").OnConnection("redis").HourlyAt(60) }, // want `the task cron\.Digest: the cron expression "60 \* \* \* \*": the minute "60" isn't from 0 to 59`
	func(_ Ctx, s *Sched) { s.Command("emails:send").AppendOutputTo("send.log").HourlyAt(60) },     // want `the task emails:send: the cron expression "60 \* \* \* \*": the minute "60" isn't from 0 to 59`
	func(_ Ctx, s *Sched) {
		s.Call("report", run).WithoutOverlapping().WithoutOverlappingFor(time.Minute).HourlyAt(60) // want `the task report: the cron expression "60 \* \* \* \*": the minute "60" isn't from 0 to 59`
	},
	func(_ Ctx, s *Sched) {
		s.Call("report", run).Blocking().OnOneRunner().Environments("production").
			When(func(context.Context) (bool, error) { return true, nil }).
			Skip(func(context.Context) (bool, error) { return false, nil }).
			Before(run).After(nil).OnSuccess(nil).OnFailure(nil).HourlyAt(60) // want `the task report: the cron expression "60 \* \* \* \*": the minute "60" isn't from 0 to 59`
	},
	// A function needs a name, reported at the call that last named it.
	func(_ Ctx, s *Sched) { s.Call("", run).HourlyAt(60) }, // want `the task : a function needs a name`
	func(_ Ctx, s *Sched) {
		s.Call("report", run).
			Name(""). // want `the task : a function needs a name`
			HourlyAt(60)
	},
	func(_ Ctx, s *Sched) { s.Call("", run).Name("report").HourlyAt(60) },         // want `the task report: the cron expression "60 \* \* \* \*": the minute "60" isn't from 0 to 59`
	func(_ Ctx, s *Sched) { s.Job(Digest{}).Name("").HourlyAt(60) },               // want `the task : the cron expression "60 \* \* \* \*": the minute "60" isn't from 0 to 59`
	func(_ Ctx, s *Sched) { s.Call("", run).SendOutputTo("report.log").Hourly() }, // want `the task : a function needs a name`
	// Only commands, programs, and shell commands send output to a file,
	// reported at the call that last wrote the output.
	func(_ Ctx, s *Sched) {
		s.Call("report", run).
			SendOutputTo("report.log"). // want `the task report: only commands, programs, and shell commands have output to send to a file: log from a function or job instead`
			HourlyAt(60)
	},
	func(_ Ctx, s *Sched) { s.Call("a: the time b", run).SendOutputTo("report.log").HourlyAt(60) }, // want `the task a: the time b: only commands, programs, and shell commands have output to send to a file: log from a function or job instead`
	func(_ Ctx, s *Sched) { s.Job(Digest{}).AppendOutputTo("digest.log").Hourly() },                // want `the task cron\.Digest: only commands, programs, and shell commands have output to send to a file: log from a function or job instead`
	func(_ Ctx, s *Sched) { s.Call("report", run).SendOutputTo("report.log").SendOutputTo("").Hourly() },
	func(_ Ctx, s *Sched) { s.Exec("node").SendOutputTo("node.log").HourlyAt(60) }, // want `the task node: the cron expression "60 \* \* \* \*": the minute "60" isn't from 0 to 59`
	// The output's check comes before the queue's.
	func(_ Ctx, s *Sched) { s.Call("report", run).OnQueue("emails").SendOutputTo("report.log").Hourly() }, // want `the task report: only commands, programs, and shell commands have output to send to a file: log from a function or job instead`
	// OnQueue and OnConnection apply only to jobs, reported at the call
	// that wrote a queue that isn't empty, else at the connection's.
	func(_ Ctx, s *Sched) { s.Command("emails:send").OnQueue("emails").HourlyAt(60) }, // want `the task emails:send: OnQueue and OnConnection only apply to jobs scheduled with Schedule\.Job`
	func(_ Ctx, s *Sched) { s.Shell("true").OnConnection("redis").HourlyAt(60) },      // want `the task true: OnQueue and OnConnection only apply to jobs scheduled with Schedule\.Job`
	func(_ Ctx, s *Sched) {
		s.Call("report", run).
			OnQueue("").
			OnConnection("redis"). // want `the task report: OnQueue and OnConnection only apply to jobs scheduled with Schedule\.Job`
			Hourly()
	},
	func(_ Ctx, s *Sched) {
		s.Call("report", run).
			OnQueue("emails"). // want `the task report: OnQueue and OnConnection only apply to jobs scheduled with Schedule\.Job`
			OnConnection("redis").
			Hourly()
	},
	// A queue it can't read is reported at the connection it can.
	func(_ Ctx, s *Sched) {
		s.Call("report", run).
			OnQueue(name).
			OnConnection("redis"). // want `the task report: OnQueue and OnConnection only apply to jobs scheduled with Schedule\.Job`
			Hourly()
	},
	func(_ Ctx, s *Sched) { s.Call("report", run).OnQueue("emails").OnQueue("").Hourly() },
	// The queue's check comes before the registry's.
	func(_ Ctx, s *Sched) { s.Command("reports:missing").OnQueue("emails").Hourly() }, // want `the task reports:missing: OnQueue and OnConnection only apply to jobs scheduled with Schedule\.Job`
	func(_ Ctx, s *Sched) { s.Command("reports:missing").Hourly() },
	// The registry's message names the task by a line that holds ": ".
	func(_ Ctx, s *Sched) { s.Command("reports: missing").Hourly() },
	// The scheduler's own commands, by the line's first word.
	func(_ Ctx, s *Sched) { s.Command("schedule:run").HourlyAt(60) },   // want `the task schedule:run: the scheduler's commands can't be scheduled`
	func(_ Ctx, s *Sched) { s.Command(`'schedule:run' --x`).Hourly() }, // want `the task 'schedule:run' --x: the scheduler's commands can't be scheduled`
	func(_ Ctx, s *Sched) { s.Command("emails:send schedule:run").Hourly() },
	// A command line that doesn't split fails at the constructor, which
	// names the task by the trimmed line.
	func(_ Ctx, s *Sched) { s.Command(`emails:send "unclosed`).HourlyAt(60) },  // want `the task emails:send "unclosed: the command line "emails:send \\"unclosed" has an unmatched quote or escape`
	func(_ Ctx, s *Sched) { s.Command("emails:send 'unclosed ").HourlyAt(60) }, // want `the task emails:send 'unclosed: the command line "emails:send 'unclosed" has an unmatched quote or escape`
	func(_ Ctx, s *Sched) { s.Command(`emails:send \`).HourlyAt(60) },          // want `the task emails:send \\: the command line "emails:send \\\\" has an unmatched quote or escape`
	func(_ Ctx, s *Sched) { s.Command("# a comment").HourlyAt(60) },            // want `the task # a comment: the command line is empty(?<hint> \(put the command before the #, which starts a comment\))$`
	func(_ Ctx, s *Sched) { s.Command("   ").HourlyAt(60) },                    // want `the task : the command line is empty$`
	// An overlap lock needs a lifetime longer than zero. It fails where
	// it is called, before the kind checks.
	func(_ Ctx, s *Sched) { s.Call("report", run).WithoutOverlappingFor(0).HourlyAt(60) }, // want `the task report: the overlap lock needs a lifetime longer than zero, but it was given 0s`
	func(_ Ctx, s *Sched) {
		s.Call("report", run).
			WithoutOverlappingFor(-time.Minute). // want `the task report: the overlap lock needs a lifetime longer than zero, but it was given -1m0s`
			Hourly()
	},
	func(_ Ctx, s *Sched) {
		s.Call("", run).
			SendOutputTo("x").
			WithoutOverlappingFor(-1). // want `the task : the overlap lock needs a lifetime longer than zero, but it was given -1ns`
			Hourly()
	},
	func(_ Ctx, s *Sched) {
		s.Call("report", run).
			WithoutOverlappingFor(0). // want `the task report: the overlap lock needs a lifetime longer than zero, but it was given 0s`
			At("nine")
	},
	func(_ Ctx, s *Sched) { s.Command("schedule:run").WithoutOverlappingFor(time.Second).Hourly() }, // want `the task schedule:run: the scheduler's commands can't be scheduled`
}

// Chains are the cases of more than one method that writes the fields or
// fails. check reports the first method that failed, else the first field
// that doesn't parse, as the last method to write it left it.
var Chains = []func(Ctx, *Sched){
	func(_ Ctx, s *Sched) {
		s.Call("report", run).
			At("nine"). // want `the task report: the time "nine" isn't a time of day such as 13:00`
			Cron("* * *")
	},
	func(_ Ctx, s *Sched) {
		s.Call("report", run).
			Cron("* * *"). // want `the task report: the cron expression "\* \* \*" needs five fields, such as \*/5 8-17 \* \* MON-FRI`
			HourlyAt(60)
	},
	func(_ Ctx, s *Sched) {
		s.Call("report", run).
			HourlyAt(60). // want `the task report: the cron expression "60 \* \* \* 9": the minute "60" isn't from 0 to 59`
			Days(9)
	},
	func(_ Ctx, s *Sched) {
		s.Call("report", run).
			Days(9). // want `the task report: the cron expression "5 \* \* \* 9": the day of the week "9" isn't from 0 to 7`
			HourlyAt(5)
	},
	func(_ Ctx, s *Sched) { s.Call("report", run).HourlyAt(60).HourlyAt(0) },
	func(_ Ctx, s *Sched) { s.Call("report", run).HourlyAt(60).At("10:00") },
	func(_ Ctx, s *Sched) { s.Call("report", run).Cron("0 0 * * 8").Days(1) },
	func(_ Ctx, s *Sched) { s.Call("report", run).Cron("0 0 * * *").DaysOfMonth() }, // want `the task report: the cron expression "0 0  \* \*" needs five fields, such as \*/5 8-17 \* \* MON-FRI(?<hint> \(give DaysOfMonth a day, such as 1\))$`
	// A method, a constructor, or the schedule in parentheses is the same
	// call.
	func(_ Ctx, s *Sched) { (s).Call("report", run).HourlyAt(60) }, // want `the task report: the cron expression "60 \* \* \* \*": the minute "60" isn't from 0 to 59`
	func(_ Ctx, s *Sched) { (s.Call("report", run).HourlyAt)(60) }, // want `the task report: the cron expression "60 \* \* \* \*": the minute "60" isn't from 0 to 59`
	func(_ Ctx, s *Sched) { (s.Call)("report", run).HourlyAt(60) }, // want `the task report: the cron expression "60 \* \* \* \*": the minute "60" isn't from 0 to 59`
	func(_ Ctx, s *Sched) { ((s.Call("report", run)).Days)(9) },    // want `the task report: the cron expression "\* \* \* \* 9": the day of the week "9" isn't from 0 to 7`
	func(_ Ctx, s *Sched) { (s.Call("report", run).HourlyAt)(0) },
}
