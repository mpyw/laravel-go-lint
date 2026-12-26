// Package commandline holds the programs of Schedule.Exec that are whole command lines.
package commandline

import (
	"context"

	"go.laravel.com/schedule"
)

const line = "backup --all"

// Failed is how a task of Cases failed, when it did.
var Failed error

// failed keeps the error of a task.
func failed(_ context.Context, result schedule.Result) error {
	Failed = result.Err

	return nil
}

// Cases are schedule functions that each add one task.
var Cases = []func(context.Context, *schedule.Schedule){
	func(_ context.Context, s *schedule.Schedule) {
		s.Exec("node scripts/report.js").EveryMinute().OnFailure(failed) // want `this task never starts its program, since Exec takes all of "node scripts/report\.js" as its name: write Exec\("node", "scripts/report\.js"\)`
	},
	func(_ context.Context, s *schedule.Schedule) {
		s.Exec("git gc").EveryMinute().OnFailure(failed) // want `this task never starts its program, since Exec takes all of "git gc" as its name: write Exec\("git", "gc"\)`
	},
	func(_ context.Context, s *schedule.Schedule) {
		s.Exec(line, "/tmp").EveryMinute().OnFailure(failed) // want `this task never starts its program, since Exec takes all of "backup --all" as its name: write Exec\("backup", "--all", \.\.\.\)`
	},
	func(_ context.Context, s *schedule.Schedule) {
		s.Exec("find /tmp -name x").EveryMinute().OnFailure(failed) // want `this task never starts its program, since Exec takes all of "find /tmp -name x" as its name: write Exec\("find", "/tmp", "-name", "x"\)`
	},
	func(_ context.Context, s *schedule.Schedule) {
		s.Exec("ls | wc").EveryMinute().OnFailure(failed) // want `this task never starts its program, since Exec takes all of "ls \| wc" as its name: call Shell`
	},
	func(_ context.Context, s *schedule.Schedule) {
		s.Exec("ls | wc", "-l").EveryMinute().OnFailure(failed) // want `this task never starts its program, since Exec takes all of "ls \| wc" as its name$`
	},
	func(_ context.Context, s *schedule.Schedule) {
		s.Exec(`grep "a b"`).EveryMinute().OnFailure(failed) // want `this task never starts its program, since Exec takes all of "grep \\"a b\\"" as its name$`
	},
	func(_ context.Context, s *schedule.Schedule) {
		s.Exec("TZ=UTC date").EveryMinute().OnFailure(failed) // want `this task never starts its program, since Exec takes all of "TZ=UTC date" as its name$`
	},
	func(_ context.Context, s *schedule.Schedule) {
		(*schedule.Schedule).Exec(s, "git gc").EveryMinute().OnFailure(failed) // want `this task never starts its program, since Exec takes all of "git gc" as its name: write Exec\("git", "gc"\)`
	},
	func(_ context.Context, s *schedule.Schedule) {
		s.Exec("TZ=UTC /bin/date").EveryMinute().OnFailure(failed) // want `this task never starts its program, since Exec takes all of "TZ=UTC /bin/date" as its name$`
	},
	func(_ context.Context, s *schedule.Schedule) {
		s.Exec("git gc; git prune").EveryMinute().OnFailure(failed) // want `this task never starts its program, since Exec takes all of "git gc; git prune" as its name$`
	},
	func(_ context.Context, s *schedule.Schedule) {
		s.Exec("My Tool.exe --all").EveryMinute().OnFailure(failed) // want `this task never starts its program, since Exec takes all of "My Tool\.exe --all" as its name$`
	},
	func(_ context.Context, s *schedule.Schedule) {
		s.Exec("Save & Exit --all").EveryMinute().OnFailure(failed) // want `this task never starts its program, since Exec takes all of "Save & Exit --all" as its name$`
	},
	func(_ context.Context, s *schedule.Schedule) {
		s.Exec("backup && restore").EveryMinute().OnFailure(failed) // want `this task never starts its program, since Exec takes all of "backup && restore" as its name: call Shell`
	},
	func(_ context.Context, s *schedule.Schedule) {
		s.Exec("ls *.txt").EveryMinute().OnFailure(failed) // want `this task never starts its program, since Exec takes all of "ls \*\.txt" as its name$`
	},
	func(_ context.Context, s *schedule.Schedule) {
		s.Exec("php artisan").EveryMinute().OnFailure(failed) // want `this task never starts its program, since Exec takes all of "php artisan" as its name: write Exec\("php", "artisan"\)`
	},
	func(_ context.Context, s *schedule.Schedule) {
		s.Exec("My Apps/tool --all").EveryMinute().OnFailure(failed) // want `this task never starts its program, since Exec takes all of "My Apps/tool --all" as its name$`
	},
}

// Silent are programs that may be the names of files.
var Silent = []func(context.Context, *schedule.Schedule){
	func(_ context.Context, s *schedule.Schedule) { s.Exec("echo", "a b").EveryMinute() },
	func(_ context.Context, s *schedule.Schedule) { s.Exec("My Tool.exe", "--all").EveryMinute() },
	func(_ context.Context, s *schedule.Schedule) { s.Exec("Rock & Roll").EveryMinute() },
	func(_ context.Context, s *schedule.Schedule) { s.Exec("Tom's a=b tool").EveryMinute() },
	func(_ context.Context, s *schedule.Schedule) { s.Exec("echo done").EveryMinute() },
	func(_ context.Context, s *schedule.Schedule) { s.Exec("  ").EveryMinute() },
	func(_ context.Context, s *schedule.Schedule) { s.Exec("/opt/app *").EveryMinute() },
	func(_ context.Context, s *schedule.Schedule) { s.Exec("/opt/My App/bin/tool").EveryMinute() },
	func(_ context.Context, s *schedule.Schedule) { s.Exec(`C:\Program Files\tool.exe`).EveryMinute() },
	func(_ context.Context, s *schedule.Schedule) { s.Exec("My Apps/tool").EveryMinute() },
	func(_ context.Context, s *schedule.Schedule) { s.Exec("/opt/my tool --help").EveryMinute() },
	func(_ context.Context, s *schedule.Schedule) { s.Exec("My Apps/v -2/tool").EveryMinute() },
	func(_ context.Context, s *schedule.Schedule) { s.Exec("My Apps/tool - old").EveryMinute() },
	func(_ context.Context, s *schedule.Schedule) { s.Exec("node modules/.bin/tsc").EveryMinute() },
	func(_ context.Context, s *schedule.Schedule) { s.Exec("sh scripts/x.py").EveryMinute() },
	func(_ context.Context, s *schedule.Schedule) { s.Exec(" /usr/bin/true").EveryMinute() },
	func(_ context.Context, s *schedule.Schedule) { s.Shell("git gc").EveryMinute() },
	func(_ context.Context, s *schedule.Schedule) { s.Exec(dynamic()).EveryMinute() },
	func(_ context.Context, s *schedule.Schedule) { s.Exec(pair()).EveryMinute() },
	func(_ context.Context, s *schedule.Schedule) {
		exec := s.Exec
		exec("git gc").EveryMinute()
	},
	func(_ context.Context, s *schedule.Schedule) { (*schedule.Schedule).Exec(both(s)).EveryMinute() },
}

func dynamic() string { return "git gc" }

func pair() (string, string) { return "echo", "done" }

func both(s *schedule.Schedule) (*schedule.Schedule, string) { return s, "git gc" }
