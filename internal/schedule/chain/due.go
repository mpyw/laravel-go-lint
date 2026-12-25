package chain

import (
	"fmt"
	"go/ast"
	"go/types"
	"slices"
	"strconv"
	"strings"

	"github.com/mpyw/laravel-go-lint/internal/schedule/cron"
)

// The reports below are of a task that Check accepts, and that is due at other times than
// its chain reads, so their words are ours. Line numbers are those of go.laravel.com v0.5.0.

// dueWeekdayMethods are the methods that pick a day of the week.
var dueWeekdayMethods = []string{
	"Mondays", "Tuesdays", "Wednesdays", "Thursdays", "Fridays", "Saturdays", "Sundays",
	"Days", "Weekdays", "Weekends", "WeeklyOn", "Weekly",
}

// dueSingleDays are the methods whose name says on which days a task runs, and nothing of
// how often. Weekdays and Weekends read as a limit on a task of each minute, so they
// aren't among them.
var dueSingleDays = []string{
	"Mondays", "Tuesdays", "Wednesdays", "Thursdays", "Fridays", "Saturdays", "Sundays", "Days",
}

// duePeriods are the methods whose name promises one run in a period.
var duePeriods = []string{
	"Monthly", "MonthlyOn", "LastDayOfMonth", "Quarterly", "QuarterlyOn", "Yearly", "YearlyOn",
}

// dueChosen are, for each field, the methods that the caller gives the field's value to,
// or whose name it is.
var dueChosen = [5][]string{
	{"At", "DailyAt", "WeeklyOn", "MonthlyOn", "QuarterlyOn", "YearlyOn", "TwiceMonthly", "LastDayOfMonth", "TwiceDaily", "TwiceDailyAt", "HourlyAt"},
	{"At", "DailyAt", "WeeklyOn", "MonthlyOn", "QuarterlyOn", "YearlyOn", "TwiceMonthly", "LastDayOfMonth", "TwiceDaily", "TwiceDailyAt"},
	{"MonthlyOn", "QuarterlyOn", "YearlyOn", "TwiceMonthly", "DaysOfMonth", "LastDayOfMonth"},
	{"YearlyOn"},
	{"Mondays", "Tuesdays", "Wednesdays", "Thursdays", "Fridays", "Saturdays", "Sundays", "Days", "Weekdays", "Weekends", "WeeklyOn"},
}

var dueFields = [5]string{"time", "time", "day of the month", "month", "day of the week"}

// dueFrequencies are the methods without an argument that set a time again, each with
// whether calling the replaced method after it keeps both.
var dueFrequencies = map[string]bool{
	"Daily": true, "Weekly": true, "Monthly": true, "Quarterly": true, "Yearly": true,
	"Hourly": false, "EveryTwoHours": false, "EveryThreeHours": false, "EveryFourHours": false, "EverySixHours": false,
}

// dueElsewhere is the call of an accepted task to report at, and the report.
func dueElsewhere(info *types.Info, st state, calls []*ast.CallExpr) (int, string, bool) {
	texts, ok := st.accepted()
	if !ok {
		return 0, "", false
	}
	for _, find := range []func(*types.Info, state, []*ast.CallExpr, [5]string) (int, string, bool){
		dueNever, dueReplaced, dueEither, dueEveryMinute,
	} {
		if at, message, ok := find(info, st, calls, texts); ok {
			return at, message, true
		}
	}

	return 0, "", false
}

// dueNever is a task whose windows let it run at none of the times at which it is due. A
// window is asked at the due minute only (schedule/run.go:356-374).
func dueNever(info *types.Info, st state, calls []*ast.CallExpr, texts [5]string) (int, string, bool) {
	type window struct {
		start, end int
		inside     bool
	}
	var windows []window
	var written []string
	var start string
	last := 0
	for i, call := range calls {
		name := methodName(call)
		if name != "Between" && name != "UnlessBetween" {
			continue
		}
		// The task is accepted, so both are constants that the framework parses.
		from, to := args{info}.str(call.Args[0]).v, args{info}.str(call.Args[1]).v
		a, _ := cron.ParseTime(from)
		b, _ := cron.ParseTime(to)
		windows = append(windows, window{a, b, name == "Between"})
		written = append(written, fmt.Sprintf("%s(%q, %q)", name, from, to))
		start, last = from, i
	}
	if windows == nil {
		return 0, "", false
	}
	minutes, hours := cron.Values(0, texts[0]), cron.Values(1, texts[1])
	for _, hour := range hours {
		for _, minute := range minutes {
			at := hour*60 + minute
			if !slices.ContainsFunc(windows, func(w window) bool {
				within := w.start <= at && at <= w.end
				if w.start > w.end {
					within = at >= w.start || at <= w.end
				}

				return within != w.inside
			}) {
				return 0, "", false
			}
		}
	}
	shut := strings.Join(written, " and ")
	why := shut + " let it run at no time at which it is due"
	if len(windows) == 1 {
		why = shut + " lets it run at no time at which it is due"
	}
	if len(minutes) == 1 && len(hours) == 1 {
		why = fmt.Sprintf("it is due at %02d:%02d only, and %s", hours[0], minutes[0], shut+" doesn't let it run then")
		if len(windows) > 1 {
			why = fmt.Sprintf("it is due at %02d:%02d only, and %s", hours[0], minutes[0], shut+" don't let it run then")
		}
	}
	message := fmt.Sprintf("the task %s never runs, since %s", st.name.v, why)
	if len(windows) == 1 && windows[0].inside {
		message += fmt.Sprintf(": give it a time in the window, as in At(%q)", start)
	}

	return last, message, true
}

// A dueWrite is a value that a method writes into a field.
type dueWrite struct {
	field int
	value string
}

// dueWrites are what a method of an accepted task writes. Each value of it is known, and
// the table holds each method.
func dueWrites(info *types.Info, call *ast.CallExpr) []dueWrite {
	var writes []dueWrite
	steps, _ := opsOf(args{info}, call)
	for _, s := range steps {
		switch {
		case s.kind == setOp:
			writes = append(writes, dueWrite{s.field, s.s.v})
		case s.kind == timeOp && s.writes:
			m, _ := cron.ParseTime(s.s.v)
			writes = append(writes, dueWrite{0, strconv.Itoa(m % 60)}, dueWrite{1, strconv.Itoa(m / 60)})
		case s.kind == cronOp:
			parts, _ := cron.Split(s.s.v)
			for i, part := range parts {
				writes = append(writes, dueWrite{i, part})
			}
		}
	}

	return writes
}

// dueReplaced is a value that the caller chose, and that a later frequency method writes
// over (schedule/frequencies.go:128-229).
func dueReplaced(info *types.Info, st state, calls []*ast.CallExpr, _ [5]string) (int, string, bool) {
	var fields [5]dueWrite
	// at is the call that last wrote each field, or 0.
	var at [5]int
	for i := range fields {
		fields[i] = dueWrite{i, "*"}
	}
	for i := 1; i < len(calls); i++ {
		name := methodName(calls[i])
		keeps, frequency := dueFrequencies[name]
		for _, w := range dueWrites(info, calls[i]) {
			before, was := fields[w.field], at[w.field]
			fields[w.field], at[w.field] = w, i
			// A later call that writes the field again makes this one's value moot.
			if !frequency || was == 0 || before.value == w.value || st.fields[w.field].call != i {
				continue
			}
			chosen := methodName(calls[was])
			if !slices.Contains(dueChosen[w.field], chosen) {
				continue
			}
			message := fmt.Sprintf("%s replaces the %s that %s gives the task %s, since the last call wins", name, dueFields[w.field], chosen, st.name.v)
			if keeps {
				message += fmt.Sprintf(": call %s after %s", chosen, name)
			}

			return i, message, true
		}
	}

	return 0, "", false
}

// dueEither is a task of a period whose day of the week is picked too. Cron then runs it
// on a day that matches either (schedule/cron.go:158-170).
func dueEither(_ *types.Info, st state, calls []*ast.CallExpr, texts [5]string) (int, string, bool) {
	day, weekday := st.fields[2].call, st.fields[4].call
	if texts[2] == "*" || texts[4] == "*" {
		return 0, "", false
	}
	period, days := methodName(calls[day]), methodName(calls[weekday])
	if !slices.Contains(duePeriods, period) || !slices.Contains(dueWeekdayMethods, days) {
		return 0, "", false
	}

	return max(day, weekday), fmt.Sprintf("the task %s runs on the days that %s names and on those that %s names, since cron takes a day that matches either", st.name.v, period, days), true
}

// dueEveryMinute is a task whose days are picked and no time, which keeps the minute and
// the hour at *, the default (schedule/frequencies.go:159-189). A window, a When, or a
// Skip may pick the minutes, so a task with one is left alone.
func dueEveryMinute(_ *types.Info, st state, calls []*ast.CallExpr, _ [5]string) (int, string, bool) {
	day := st.fields[4].call
	if st.fields[0].call != 0 || st.fields[1].call != 0 || day == 0 {
		return 0, "", false
	}
	name := methodName(calls[day])
	if !slices.Contains(dueSingleDays, name) || slices.ContainsFunc(calls, func(call *ast.CallExpr) bool {
		return slices.Contains([]string{"Between", "UnlessBetween", "When", "Skip"}, methodName(call))
	}) {
		return 0, "", false
	}
	on := "every " + strings.TrimSuffix(name, "s")
	if name == "Days" {
		on = "each of its Days"
	}

	return day, fmt.Sprintf(`the task %s runs every minute of %s, since %s picks no time: give it one, as in At("08:00"), or call EveryMinute if each minute is meant`, st.name.v, on, name), true
}
