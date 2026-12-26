// Package due holds the tasks that are due at other times than their chains read, and
// those that are due when they say.
package due

import (
	"context"
	"time"

	"go.laravel.com/schedule"
)

var at = "08:00"

// run does nothing.
func run(context.Context) error { return nil }

func busy(context.Context) (bool, error) { return false, nil }

// Cases are schedule functions that each add one task.
var Cases = []func(context.Context, *schedule.Schedule){
	func(_ context.Context, s *schedule.Schedule) {
		s.Call("a", run).Daily().Between("08:00", "17:00") // want `the task a never runs, since it is due at 00:00 only, and Between\("08:00", "17:00"\) doesn't let it run then: give it a time in the window, as in At\("08:00"\)`
	},
	func(_ context.Context, s *schedule.Schedule) {
		s.Call("b", run).Between("08:00", "17:00").DailyAt("18:30") // want `the task b never runs, since it is due at 18:30 only, and Between\("08:00", "17:00"\) doesn't let it run then: give it a time in the window, as in At\("08:00"\)`
	},
	func(_ context.Context, s *schedule.Schedule) {
		s.Call("c", run).DailyAt("23:30").UnlessBetween("23:00", "04:00") // want `the task c never runs, since it is due at 23:30 only, and UnlessBetween\("23:00", "04:00"\) doesn't let it run then`
	},
	func(_ context.Context, s *schedule.Schedule) {
		s.Call("d", run).Daily().Between("01:00", "02:00").UnlessBetween("03:00", "04:00") // want `the task d never runs, since it is due at 00:00 only, and Between\("01:00", "02:00"\) and UnlessBetween\("03:00", "04:00"\) don't let it run then`
	},
	func(_ context.Context, s *schedule.Schedule) {
		s.Call("e", run).TwiceDaily(1, 13).Between("14:00", "18:00") // want `the task e never runs, since Between\("14:00", "18:00"\) lets it run at no time at which it is due: give it a time in the window, as in At\("14:00"\)`
	},
	func(_ context.Context, s *schedule.Schedule) {
		s.Call("f", run).Hourly().Between("08:30", "08:45") // want `the task f never runs, since Between\("08:30", "08:45"\) lets it run at no time at which it is due: give it a time in the window, as in At\("08:30"\)`
	},
	func(_ context.Context, s *schedule.Schedule) {
		s.Call("g", run).Daily().UnlessBetween("22:00", "06:00").Between("23:00", "05:00") // want `the task g never runs, since it is due at 00:00 only, and UnlessBetween\("22:00", "06:00"\) and Between\("23:00", "05:00"\) don't let it run then`
	},
	func(_ context.Context, s *schedule.Schedule) {
		s.Call("g2", run).TwiceDaily(1, 2).Between("03:00", "04:00").UnlessBetween("05:00", "06:00") // want `the task g2 never runs, since Between\("03:00", "04:00"\) and UnlessBetween\("05:00", "06:00"\) let it run at no time at which it is due`
	},
	func(_ context.Context, s *schedule.Schedule) {
		s.Call("h", run).At("08:00").Weekly() // want `Weekly replaces the time that At gives the task h, since the last call wins: call At after Weekly`
	},
	func(_ context.Context, s *schedule.Schedule) {
		s.Call("i", run).Weekdays().Weekly() // want `Weekly replaces the day of the week that Weekdays gives the task i, since the last call wins: call Weekdays after Weekly`
	},
	func(_ context.Context, s *schedule.Schedule) {
		s.Call("j", run).Mondays().Weekly() // want `Weekly replaces the day of the week that Mondays gives the task j, since the last call wins: call Mondays after Weekly`
	},
	func(_ context.Context, s *schedule.Schedule) {
		s.Call("k", run).DailyAt("13:00").Hourly() // want `Hourly replaces the time that DailyAt gives the task k, since the last call wins`
	},
	func(_ context.Context, s *schedule.Schedule) {
		s.Call("l", run).WeeklyOn(time.Monday, "08:00").Daily() // want `Daily replaces the time that WeeklyOn gives the task l, since the last call wins: call WeeklyOn after Daily`
	},
	func(_ context.Context, s *schedule.Schedule) {
		s.Call("m", run).DaysOfMonth(15).Monthly() // want `Monthly replaces the day of the month that DaysOfMonth gives the task m, since the last call wins: call DaysOfMonth after Monthly`
	},
	func(_ context.Context, s *schedule.Schedule) {
		s.Call("n", run).YearlyOn(time.March, 1, "00:00").Yearly() // want `Yearly replaces the month that YearlyOn gives the task n, since the last call wins: call YearlyOn after Yearly`
	},
	func(_ context.Context, s *schedule.Schedule) {
		s.Call("o", run).HourlyAt(30).EveryTwoHours() // want `EveryTwoHours replaces the time that HourlyAt gives the task o, since the last call wins`
	},
	func(_ context.Context, s *schedule.Schedule) {
		s.Call("p", run).Monthly().Mondays() // want `the task p runs on the days that Monthly names and on those that Mondays names, since cron takes a day that matches either`
	},
	func(_ context.Context, s *schedule.Schedule) {
		s.Call("q", run).Fridays().LastDayOfMonth("15:00") // want `the task q runs on the days that LastDayOfMonth names and on those that Fridays names, since cron takes a day that matches either`
	},
	func(_ context.Context, s *schedule.Schedule) {
		s.Call("r", run).Weekly().MonthlyOn(1, "00:00") // want `the task r runs on the days that MonthlyOn names and on those that Weekly names, since cron takes a day that matches either`
	},
	func(_ context.Context, s *schedule.Schedule) {
		s.Call("s", run).QuarterlyOn(1, "14:00").Weekends() // want `the task s runs on the days that QuarterlyOn names and on those that Weekends names, since cron takes a day that matches either`
	},
	func(_ context.Context, s *schedule.Schedule) {
		s.Call("s2", run).WeeklyOn(time.Monday, "08:00").Monthly() // want `the task s2 runs on the days that Monthly names and on those that WeeklyOn names, since cron takes a day that matches either$`
	},
	func(_ context.Context, s *schedule.Schedule) {
		s.Call("s3", run).WeeklyOn(time.Friday, "08:00").Quarterly() // want `the task s3 runs on the days that Quarterly names and on those that WeeklyOn names, since cron takes a day that matches either$`
	},
	func(_ context.Context, s *schedule.Schedule) {
		s.Call("s4", run).WeeklyOn(time.Monday, "08:00").Yearly() // want `the task s4 runs on the days that Yearly names and on those that WeeklyOn names, since cron takes a day that matches either$`
	},
	func(_ context.Context, s *schedule.Schedule) {
		s.Call("s5", run).MonthlyOn(1, "08:00").Weekly() // want `the task s5 runs on the days that MonthlyOn names and on those that Weekly names, since cron takes a day that matches either$`
	},
	func(_ context.Context, s *schedule.Schedule) {
		s.Call("s6", run).QuarterlyOn(1, "08:00").Weekly() // want `the task s6 runs on the days that QuarterlyOn names and on those that Weekly names, since cron takes a day that matches either$`
	},
	func(_ context.Context, s *schedule.Schedule) {
		s.Call("s7", run).YearlyOn(time.July, 1, "08:00").Weekly() // want `the task s7 runs on the days that YearlyOn names and on those that Weekly names, since cron takes a day that matches either$`
	},
	func(_ context.Context, s *schedule.Schedule) {
		s.Call("s8", run).LastDayOfMonth("08:00").Weekly() // want `the task s8 runs on the days that LastDayOfMonth names and on those that Weekly names, since cron takes a day that matches either$`
	},
	func(_ context.Context, s *schedule.Schedule) {
		s.Call("s9", run).TwiceMonthly(1, 15, "08:00").Weekly() // want `Weekly replaces the time that TwiceMonthly gives the task s9, since the last call wins$`
	},
	func(_ context.Context, s *schedule.Schedule) {
		s.Call("s10", run).HourlyAt(30).Daily() // want `Daily replaces the time that HourlyAt gives the task s10, since the last call wins$`
	},
	func(_ context.Context, s *schedule.Schedule) {
		s.Call("s11", run).HourlyAt(30).Weekly() // want `Weekly replaces the time that HourlyAt gives the task s11, since the last call wins$`
	},
	func(_ context.Context, s *schedule.Schedule) {
		s.Call("t", run).Mondays() // want `the task t runs every minute of every Monday, since Mondays picks no time: give it one, as in At\("08:00"\), or call EveryMinute if each minute is meant`
	},
	func(_ context.Context, s *schedule.Schedule) {
		s.Call("u", run).Days(time.Sunday).WithoutOverlapping() // want `the task u runs every minute of each of its Days, since Days picks no time: give it one, as in At\("08:00"\), or call EveryMinute if each minute is meant`
	},
	func(_ context.Context, s *schedule.Schedule) {
		s.Call("v", run).Weekdays().Sundays() // want `the task v runs every minute of every Sunday, since Sundays picks no time: give it one, as in At\("08:00"\), or call EveryMinute if each minute is meant`
	},
}

// Right are tasks that are due when their chains read.
var Right = []func(context.Context, *schedule.Schedule){
	func(_ context.Context, s *schedule.Schedule) { s.Call("a", run).Weekly().Mondays().At("13:00") },
	func(_ context.Context, s *schedule.Schedule) { s.Call("b", run).Mondays().At("08:00") },
	func(_ context.Context, s *schedule.Schedule) { s.Call("c", run).At("08:00").Mondays() },
	func(_ context.Context, s *schedule.Schedule) { s.Call("d", run).Weekdays() },
	func(_ context.Context, s *schedule.Schedule) { s.Call("e", run).EveryTenSeconds().Mondays() },
	func(_ context.Context, s *schedule.Schedule) { s.Call("f", run).Mondays().EveryMinute() },
	func(_ context.Context, s *schedule.Schedule) { s.Call("g", run).Mondays().Between("09:00", "17:00") },
	func(_ context.Context, s *schedule.Schedule) {
		s.Call("h", run).Mondays().UnlessBetween("09:00", "17:00")
	},
	func(_ context.Context, s *schedule.Schedule) { s.Call("i", run).Mondays().When(busy) },
	func(_ context.Context, s *schedule.Schedule) { s.Call("j", run).Hourly().Between("08:00", "17:00") },
	func(_ context.Context, s *schedule.Schedule) { s.Call("k", run).Daily().Between("23:00", "01:00") },
	func(_ context.Context, s *schedule.Schedule) { s.Call("l", run).Days(time.Monday).Hourly() },
	func(_ context.Context, s *schedule.Schedule) { s.Call("m", run).At("00:00").Weekly() },
	func(_ context.Context, s *schedule.Schedule) { s.Call("n", run).Sundays().Weekly() },
	func(_ context.Context, s *schedule.Schedule) { s.Call("o", run).Monthly().At("15:00") },
	func(_ context.Context, s *schedule.Schedule) {
		s.Call("p", run).Daily().At("10:00").Daily().At("11:00")
	},
	func(_ context.Context, s *schedule.Schedule) { s.Call("q", run).Cron("0 8 1 * 1") },
	func(_ context.Context, s *schedule.Schedule) { s.Call("r", run).Monthly().Cron("0 8 * * 1") },
	func(_ context.Context, s *schedule.Schedule) { s.Call("s", run).Cron("0 8 * * *").Weekly() },
	func(_ context.Context, s *schedule.Schedule) { s.Call("t", run).DaysOfMonth(1, 15).Mondays() },
	func(_ context.Context, s *schedule.Schedule) { s.Call("u", run).LastDayOfMonth("15:00") },
	func(_ context.Context, s *schedule.Schedule) { s.Call("v", run).Mondays().Cron("0 8 * * *") },
	func(_ context.Context, s *schedule.Schedule) { s.Call("w", run).At("08:00").Daily().At("09:00") },
	func(_ context.Context, s *schedule.Schedule) {
		s.Call("x", run).Cron("*/5 8-17 * * *").Between("09:00", "10:00")
	},
}

// Held are tasks that the analyzer can't tell of: a value that it can't read, or a task
// that is configured after its statement.
var Held = []func(context.Context, *schedule.Schedule){
	func(_ context.Context, s *schedule.Schedule) { s.Call("a", run).Daily().Between(at, "17:00") },
	func(_ context.Context, s *schedule.Schedule) { s.Call("b", run).At(at).Weekly() },
	func(_ context.Context, s *schedule.Schedule) {
		task := s.Call("c", run).Mondays()
		task.At("08:00")
	},
}
