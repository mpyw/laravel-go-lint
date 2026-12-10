package cron

import (
	"context"

	"go.laravel.com/schedule"
)

// Schedule is shaped as the schedule function laravel.New calls, so the
// analyzer reads the schedule it receives.
func Schedule(ctx context.Context, s *schedule.Schedule) {
	s.Command("emails:send").Cron("0 0 * * 8") // want `the task emails:send: the cron expression "0 0 \* \* 8": the day of the week "8" isn't from 0 to 7`
}

// Kernel's Schedule method has the same shape.
type Kernel struct{}

func (Kernel) Schedule(_ context.Context, s *schedule.Schedule) {
	s.Command("emails:send").Cron("0 0 * * 9") // want `the task emails:send: the cron expression "0 0 \* \* 9": the day of the week "9" isn't from 0 to 7`
}

// Receivers are chains on a schedule that nothing shows laravel.New
// checks: one in a variable, one schedule.New makes, a parameter its
// function assigns, overwrites, or takes the address of, and the
// parameter of a function of another shape. Check may never run on them,
// or, once the schedule is overwritten, never see them, so the analyzer
// is silent. The oracle doesn't run them, since on S Check rejects each
// but the overwritten one.
var Receivers = []func(Ctx, *Sched){
	func(_ Ctx, s *Sched) { S.Command("emails:send").Cron("0 0 * * 8") },
	func(_ Ctx, s *Sched) { schedule.New(schedule.Config{}).Command("emails:send").Cron("0 0 * * 8") },
	func(_ Ctx, s *Sched) {
		s = S
		s.Command("emails:send").Cron("0 0 * * 8")
	},
	func(_ Ctx, s *Sched) {
		func() { s = S }()
		s.Command("emails:send").Cron("0 0 * * 8")
	},
	func(_ Ctx, s *Sched) {
		s.Command("emails:send").Cron("0 0 * * 8")
		*s = schedule.Schedule{}
	},
	func(_ Ctx, s *Sched) {
		p := &s
		(*p).Command("emails:send").Cron("0 0 * * 8")
		s.Command("emails:send").Cron("0 0 * * 8")
	},
	func(_ Ctx, s *Sched) {
		for _, s = range []*Sched{S} {
			s.Command("emails:send").Cron("0 0 * * 8")
		}
	},
	func(_ Ctx, s *Sched) {
		func(s *Sched) { s.Command("emails:send").Cron("0 0 * * 8") }(s)
		func(n int, s *Sched) { s.Command("emails:send").Cron("0 0 * * 8") }(0, s)
		func(_ Ctx, s **Sched) { (*s).Command("emails:send").Cron("0 0 * * 8") }(nil, &S)
		func(_ Ctx, n int) { S.Command("emails:send").Cron("0 0 * * 8") }(nil, 0)
		_ = func(_ Ctx, s *Sched) error {
			s.Command("emails:send").Cron("0 0 * * 8")
			return nil
		}(nil, s)
	},
}
