package cron

import (
	"context"
	"strings"
	"time"
)

// Later are tasks a closure in the schedule function adds: a task's run
// function, or one of its hooks. laravel.New calls the schedule function,
// then Check once (schedule_commands.go:59-69), and these closures run
// only when the task does, after Check. So Check never sees their tasks,
// and the analyzer reads no statement inside a closure. A deferred call
// runs as the schedule function returns, before Check, so it is read.
// Statements that call no method of a schedule or a task are read and
// passed over. The oracle runs these: the framework rejects only the
// deferred task.
var Later = []func(Ctx, *Sched){
	func(_ Ctx, s *Sched) {
		var b strings.Builder
		b.Reset()
		defer time.Sleep(0)
	},
	func(_ Ctx, s *Sched) {
		s.Call("report", func(context.Context) error {
			s.Command("emails:send").Cron("0 0 * * 8")
			return nil
		})
	},
	func(_ Ctx, s *Sched) {
		s.Command("emails:send").Before(func(context.Context) error {
			s.Command("emails:send").Cron("0 0 * * 8")
			return nil
		})
	},
	func(_ Ctx, s *Sched) {
		s.Command("emails:send").When(func(context.Context) (bool, error) {
			s.Command("emails:send").Cron("0 0 * * 8")
			return true, nil
		})
	},
	func(_ Ctx, s *Sched) { defer s.Command("emails:send").Cron("0 0 * * 8") }, // want `the task emails:send: the cron expression "0 0 \* \* 8": the day of the week "8" isn't from 0 to 7`
}

// Closures are tasks a closure adds that Check may see. A goroutine may
// add its task before Check or after it, and a closure the schedule
// function calls, or defers, adds it before. The analyzer can't tell when
// a closure runs, so it is silent on each. The oracle doesn't run them:
// on S, Check may reject them.
var Closures = []func(Ctx, *Sched){
	func(_ Ctx, s *Sched) {
		go func() { s.Command("emails:send").Cron("0 0 * * 8") }()
	},
	func(_ Ctx, s *Sched) {
		func() { s.Command("emails:send").Cron("0 0 * * 8") }()
	},
	func(_ Ctx, s *Sched) {
		defer func() { s.Command("emails:send").Cron("0 0 * * 8") }()
	},
}
