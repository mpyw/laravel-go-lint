package oracle_test

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"io"
	"net/http/httptest"
	"reflect"
	"strings"
	"testing"

	"go.laravel.com"
	"go.laravel.com/console"
	"go.laravel.com/db"
	"go.laravel.com/db/sqlite"
	"go.laravel.com/schedule"
	"go.laravel.com/web"
	"go.laravel.com/workflow"

	"example.com/app/app/marked"
	"example.com/app/app/memo"
	"example.com/app/app/serving"
	"example.com/app/app/serving/flags"
	"example.com/app/queue/abandoned"
	"example.com/app/schedule/commandline"
	"example.com/app/schedule/never"
)

// The cases below aren't an area of the oracle: schedule, oncevalue, sharedwrite,
// consolemarkup, and workflow report them in words of ours, since the framework says
// nothing. Each test shows what the framework does instead.

// scheduled boots an application with the schedule of define, and calls its command.
func scheduled(t *testing.T, define func(context.Context, *schedule.Schedule), command ...string) error {
	t.Helper()
	app, err := queueApp(laravel.Options{Schedule: define})
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = app.Close() }()

	return app.Call(t.Context(), console.New(nil, io.Discard, io.Discard), command...)
}

// TestATaskOfADayThatNoYearHasNeverRuns lists the task of each case of package never,
// which fails for one without a next run. The task p has a month that no report can read.
func TestATaskOfADayThatNoYearHasNeverRuns(t *testing.T) {
	for _, c := range never.Cases {
		file, line := placeOf(c)
		t.Run(fmt.Sprintf("never:%d", line), func(t *testing.T) {
			err := scheduled(t, c, "schedule:list", "--json")
			wants := wantsWithin(t, file, line)
			switch {
			case err == nil:
				if len(wants) > 0 {
					t.Errorf("a report says that the task never runs, and it has a next run")
				}
			case !strings.Contains(err.Error(), "has no occurrence within four years"):
				t.Fatal(err)
			case len(wants) == 0 && !strings.Contains(err.Error(), "`p`"):
				t.Errorf("the task never runs, and no analyzer says so: %v", err)
			}
		})
	}
}

// TestAProgramThatIsACommandLineNeverStarts runs the task of each case of package
// program, which must fail before the program starts.
func TestAProgramThatIsACommandLineNeverStarts(t *testing.T) {
	for _, c := range commandline.Cases {
		file, line := placeOf(c)
		t.Run(fmt.Sprintf("commandline:%d", line), func(t *testing.T) {
			if len(wantsWithin(t, file, line)) == 0 {
				t.Fatal("the case has no want")
			}
			commandline.Failed = nil
			_ = scheduled(t, c, "schedule:run")
			var exit *schedule.ExitError
			if commandline.Failed == nil || errors.As(commandline.Failed, &exit) {
				t.Errorf("the program starts: %v", commandline.Failed)
			}
		})
	}
}

// TestAValueOfOnceCalledWhereItIsMadeIsNotShared asks twice for the value of each case
// of package memo in one unit of work.
func TestAValueOfOnceCalledWhereItIsMadeIsNotShared(t *testing.T) {
	app, err := queueApp(laravel.Options{})
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = app.Close() }()
	for _, c := range memo.Cases {
		file, line := placeOf(c)
		t.Run(fmt.Sprintf("memo:%d", line), func(t *testing.T) {
			ctx := app.Context(t.Context())
			before := memo.Counted
			if err := errors.Join(c(ctx), c(ctx)); err != nil {
				t.Fatal(err)
			}
			want := 1
			if len(wantsWithin(t, file, line)) > 0 {
				want = 2
			}
			if got := memo.Counted - before; got != want {
				t.Errorf("the value is computed %d times, not %d", got, want)
			}
		})
	}
}

// TestAWriteOfARequestIsSeenByTheNext serves a request with each case of package
// serving, and then reads the configuration and the flag as the next request does.
func TestAWriteOfARequestIsSeenByTheNext(t *testing.T) {
	for _, c := range serving.Cases {
		file, line := placeOf(c)
		t.Run(fmt.Sprintf("serving:%d", line), func(t *testing.T) {
			cfg := appConfig()
			cfg.App.SignedURLIgnore = []string{"utm"}
			options := laravel.Options{Config: cfg, Drivers: []db.Driver{sqlite.Driver}}
			app, err := laravel.New(options)
			if err != nil {
				t.Fatal(err)
			}
			defer func() { _ = app.Close() }()
			flag := *serving.NewAPI
			defer func() { *serving.NewAPI = flag }()
			other := *flags.Search
			defer func() { *flags.Search = other }()
			shared := func() string {
				c := app.Config()

				return fmt.Sprintf("%+v %+v %+v %+v", c.App, c.Server, *serving.NewAPI, *flags.Search)
			}
			before := shared()
			c(web.NewRequest(httptest.NewRequest("GET", "/", nil)).WithContext(app.Context(t.Context())))
			wants := wantsWithin(t, file, line)
			if len(wants) == 0 {
				t.Fatal("the case has no want")
			}
			if shared() == before {
				t.Errorf("the next request sees nothing of the write")
			}
		})
	}
}

// TestAnUnknownTagIsPrinted prints the text of each case of package marked. The tag
// that a want names must be in what it prints, and a silent text prints no tag of a
// report.
func TestAnUnknownTagIsPrinted(t *testing.T) {
	printed := func(print func(*console.Console)) string {
		var out bytes.Buffer
		print(console.New(nil, &out, io.Discard))

		return out.String()
	}
	for _, c := range marked.Cases {
		file, line := placeOf(c)
		t.Run(fmt.Sprintf("marked:%d", line), func(t *testing.T) {
			wants := wantsWithin(t, file, line)
			if len(wants) == 0 {
				t.Fatal("the case has no want")
			}
			tag := strings.TrimPrefix(wants[0].String(), "Markup prints ")
			tag, _, _ = strings.Cut(tag, " as text")
			if out := printed(c); !strings.Contains(out, tag) {
				t.Errorf("Markup prints %q, without %s", out, tag)
			}
		})
	}
}

// TestAnOperationOfAGoStatementDoesNotSuspend starts each workflow of package abandoned. One
// of Cases gets past its go statement, though the operation there hasn't succeeded, and
// one of Silent stops at the operation.
func TestAnOperationOfAGoStatementDoesNotSuspend(t *testing.T) {
	for _, cases := range []struct {
		flows []any
		went  bool
	}{{abandoned.Cases, true}, {abandoned.Silent, false}} {
		for _, flow := range cases.flows {
			t.Run(reflect.TypeOf(flow).Name(), func(t *testing.T) {
				handle := reflect.TypeOf(flow).Method(0).Func.Interface()
				file, line := placeOf(handle)
				if wants := wantsWithin(t, file, line); (len(wants) > 0) != cases.went {
					t.Fatalf("the case has the wants %v", wants)
				}
				app, err := queueApp(laravel.Options{Workflows: []any{flow}})
				if err != nil {
					t.Fatal(err)
				}
				defer func() { _ = app.Close() }()
				abandoned.Went = false
				if _, err := workflow.Start(app.Context(context.Background()), flow); err != nil {
					t.Fatal(err)
				}
				if abandoned.Went != cases.went {
					t.Errorf("Handle gets past the operation: %t, not %t", abandoned.Went, cases.went)
				}
			})
		}
	}
}
