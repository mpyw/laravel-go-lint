// Command laravelgolint reports, before a program runs, the mistakes that
// Laravel Go (go.laravel.com) panics on at run time. Today it checks
// go.laravel.com/model: the relationship and column names that calls pass,
// and the model and db struct tags that declare them. It checks the column
// that an auth.ModelUsers finds the user of a login by. It checks the cron
// fields, times, and options of go.laravel.com/schedule tasks, and
// laravel.Tick literals, which stop the application from booting, and the
// calls of go.laravel.com/task that panic for a limit below 1 or no functions.
// It checks the patterns of go.laravel.com/validation/rule's Regex and
// NotRegex, which panic on one that doesn't compile, and the forms that web
// and validation are given, which panic on a misplaced validation.Sometimes,
// a Rules method that they can't call, and a JSON name that two fields have or
// that has a dot. It checks the fields and the Authorize methods of the forms that
// web is given, which panics on a field that input can't bind to, on a wrong
// transform tag, and on a method that it would ignore, can't call, or runs on nil,
// and that what it binds input to is a pointer.
// It checks the field pointers that a form's rules are given, which panic when
// they aren't of a field that input can name, and the fields that rule.Each is
// given to, which panics on one that isn't a slice, an array, or a map with
// string keys.
// It checks the operators that go.laravel.com/db's query builder refuses, the
// values that it can't read as a list, and the destinations that it can't scan
// rows into. It checks the defaults of a migration's columns, the calls of its
// blueprint that fail on every database, such as an Enum without values, and
// the list of migrations, which migrate refuses for a wrong entry, and which may
// leave out a file that migrate then skips. It reports the queries that run outside the
// transaction around them, as github.com/mpyw/txbypass does.
// It checks the paths of go.laravel.com/routing routes, one of which stops the
// boot when the router can't read it.
// It checks that the jobs that go.laravel.com/queue is given have a Handle method
// that it can call, and optional methods that it doesn't skip, and the same of the
// workflows that go.laravel.com/workflow is given, that a list of either has none that
// stops the boot, or that is listed in another form than it is given in, that a job that
// releases itself may run again, and that a run of a workflow reaches no step, sleep, or
// wait twice.
// It checks that an Inertia page has no function among its props that Laravel
// doesn't call, no prop called head, and a title template with one %s.
// It checks that the logged-in user is read as a type that a guard of
// go.laravel.com/auth can log in, that the result of a check of what a user may do
// isn't dropped, and that a form with an Authorize method is validated, not only bound.
// It checks that background work runs no query or HTTP request with the request
// that started it, whose context is canceled once the response is sent, and that
// work that waits for a commit runs no query with the transaction that has ended.
// It checks that an application's services are built as the type that
// laravel.ServicesOf asks for, and that the defaults and the checks of a
// go.laravel.com/console prompt are of the type of its answers.
// It checks that a console command has no optional method, such as Flags, that
// go.laravel.com never calls, and that its Flags method binds no option to a copy of
// the command.
// It checks that a function that needs the application, in any package, isn't
// given a context without one, such as context.Background().
// It checks that a notification builds no message that its notifiable can't receive
// or that no channel sends, and no route of the wrong type.
// It checks that a job, and a callback of a batch or a chain, is of a type that
// encoding/json/v2 can encode, since the queue stores it as JSON.
// It checks that an event has no optional method, such as BroadcastWith, that
// go.laravel.com never calls, that a listener for a model's event can run, and that
// go.laravel.com/routing can read the pattern of a broadcast channel, and doesn't refuse
// each subscription to it. It checks that a channel's callback reads only parameters
// that its pattern has.
// It checks that each duration that the framework is given has a unit, that a lock of
// go.laravel.com/cache guards its work, and is released, that
// an email, a text, or a notification with a delay or a queue isn't sent at once, and
// that an application lists each action of its Slack buttons and menus.
// It checks that the models listed for go.laravel.com/search have search tags and
// methods that it takes, which otherwise stop the boot, and that a search filters
// and sorts only by the columns tagged for it, and has options, terms, and a limit that
// agree.
// And it reports the calls that do nothing, with no message, because the
// changed copy they return is dropped, such as a router's Middleware.
package main

import (
	"fmt"
	"os"

	"golang.org/x/tools/go/analysis/multichecker"

	"github.com/mpyw/laravel-go-lint/analyzers"
	"github.com/mpyw/laravel-go-lint/internal/release"
)

func main() {
	_, _ = fmt.Fprint(os.Stderr, release.Notice(os.Args[1:]))
	multichecker.Main(analyzers.All...)
}
