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
// case of the group calls on cron.S. cron.Unsure, cron.Receivers, and
// cron.Closures aren't here: the analyzer is silent on them, which the
// framework rejects (see their comments).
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
		"schedule/cron.Later":       cron.Later,
		"schedule/cron.Schedule":    {cron.Schedule},
	} {
		for _, c := range cases {
			a.groups[name] = append(a.groups[name], func() { c(context.Background(), cron.S) })
			a.origins[name] = append(a.origins[name], c)
		}
	}
	a.groups["schedule/cron.Kernel"] = []func(){func() { cron.Kernel{}.Schedule(context.Background(), cron.S) }}
	a.origins["schedule/cron.Kernel"] = []any{cron.Kernel.Schedule}

	return a
}()

// scheduleOutcome runs a case on a new schedule that registers
// cron.Commands, and returns Schedule.Check's error without "schedule: ",
// or the panic of the case or of Check, such as the runtime error of a
// cron step that passes the largest int. Each case adds one task, so the
// error is Task.check's, "the task %s: %s" (schedule/task.go:287), with
// that task's name. Its message is this area's unless the problem after
// the name is the command registry's (schedule/task.go:278-279), which
// the analyzer leaves out. A message of any other shape is taken as this
// area's, so that a case without a want fails on it.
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
	tasks := cron.S.Tasks()
	if len(tasks) != 1 {
		return got, true
	}
	problem, ok := strings.CutPrefix(got, "the task "+tasks[0].Name+": ")
	if !ok {
		return got, true
	}

	return got, !strings.HasPrefix(problem, "the application has no command named ")
}
