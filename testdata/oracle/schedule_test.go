package oracle_test

import (
	"context"
	"strings"

	"go.laravel.com/schedule"

	"example.com/app/schedule/cron"
)

// scheduleArea is the cases of go.laravel.com/schedule's tasks, whose
// problems Schedule.Check returns as a fixed error that stops the
// application from booting. Each case is a schedule function, which a
// case of the group calls on cron.S. cron.Unsure and cron.Receivers aren't
// here: the analyzer is silent on them, which the framework rejects (see
// their comments).
var scheduleArea = func() area {
	a := area{
		groups:  map[string][]func(){},
		origins: map[string][]any{},
		use:     func(context.Context) {},
		outcome: scheduleOutcome,
	}
	for name, cases := range map[string][]func(context.Context, *schedule.Schedule){
		"schedule/cron.Cron":        cron.Cron,
		"schedule/cron.Times":       cron.Times,
		"schedule/cron.Frequencies": cron.Frequencies,
		"schedule/cron.Names":       cron.Names,
		"schedule/cron.Kinds":       cron.Kinds,
		"schedule/cron.Chains":      cron.Chains,
	} {
		for _, c := range cases {
			a.groups[name] = append(a.groups[name], func() { c(context.Background(), cron.S) })
			a.origins[name] = append(a.origins[name], c)
		}
	}

	return a
}()

// scheduleOutcome runs a case on a new schedule that registers
// cron.Commands, and returns Schedule.Check's error without "schedule: ",
// or the panic of the case or of Check, such as the runtime error of a
// cron step that passes the largest int. Each case adds one task, so the
// error is its task's. Its message is this area's when the problem after
// the task's name is a cron expression's or a time's.
func scheduleOutcome(run func()) (string, bool) {
	cron.S = schedule.New(schedule.Config{Commands: cron.Commands})
	var err error
	if got := panicOf(func() {
		run()
		err = cron.S.Check()
	}); got != "" {
		return got, false
	}
	if err == nil {
		return "", false
	}
	got := strings.TrimPrefix(err.Error(), "schedule: ")
	_, problem, _ := strings.Cut(strings.TrimPrefix(got, "the task "), ": ")
	if strings.Contains(got, "\n") {
		// Two tasks: no case adds more than one.
		return got, true
	}

	return got, strings.HasPrefix(problem, "the cron expression ") || strings.HasPrefix(problem, "the time ")
}
