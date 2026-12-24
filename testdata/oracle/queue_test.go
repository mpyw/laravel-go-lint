package oracle_test

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"reflect"
	"regexp"
	"runtime"
	"slices"
	"strings"
	"testing"

	"go.laravel.com"
	"go.laravel.com/db"
	"go.laravel.com/db/sqlite"
	"go.laravel.com/queue"
	"go.laravel.com/schedule"

	"example.com/app/queue/handle"
	"example.com/app/queue/optional"
	"example.com/app/queue/shared"
)

// The cases of the queue area aren't an area of the oracle: queuejob reports in
// words of ours. A dispatch that fails has one message or another, by what
// laravel.Options.Jobs has, and a method that is never called has none.
//
// The Unsure functions aren't here: the analyzer is silent on them.

// queueApp builds an application whose queue runs each job as it is dispatched,
// and only notes the batches, which would need their tables.
func queueApp(options laravel.Options) (*laravel.App, error) {
	options.Config = appConfig()
	options.Config.Queue.Default = "sync"
	options.Drivers = []db.Driver{sqlite.Driver}
	options.Logger = slog.New(slog.DiscardHandler)
	app, err := laravel.New(options)
	if err == nil {
		queue.From(app.Context(context.Background())).Fake(batchesOnly{})
	}

	return app, err
}

// batchesOnly is a queue.Recorder that takes the batches.
type batchesOnly struct{}

func (batchesOnly) Records(any) bool          { return false }
func (batchesOnly) Record(queue.Pushed)       {}
func (batchesOnly) RecordBatch(queue.Batched) {}

// A runner is a job that runs a case, so that the case has the context of a job.
type runner struct{}

// running is the case that a runner runs.
var running func(ctx context.Context) error

func (runner) Handle(ctx context.Context) error { return running(ctx) }

// runQueued runs a case in a job of a batch, on an application that knows jobs.
// It returns the error that stops the boot, or that of the case.
func runQueued(jobs []any, run func(ctx context.Context) error) error {
	app, err := queueApp(laravel.Options{Jobs: slices.Concat([]any{runner{}}, jobs)})
	if err != nil {
		return err
	}
	defer func() { _ = app.Close() }()
	running = run
	ctx := app.Context(context.Background())

	return queue.From(ctx).Attempt(ctx, runner{}, 1, "batch").Err
}

// placeOf is where a fixture's function starts, which holds its wants.
func placeOf(fn any) (file string, line int) {
	f := runtime.FuncForPC(reflect.ValueOf(fn).Pointer())

	return f.FileLine(f.Entry())
}

// TestADispatchWithoutAHandleMethodFails runs each case of package handle twice
// when it has a want: on an application whose Options.Jobs doesn't have the
// value that can't run, and on one that has it. Both must fail with an error of
// that type. A case without a want must pass.
func TestADispatchWithoutAHandleMethodFails(t *testing.T) {
	check := func(name string, place any, known []any, bad any, run func(ctx context.Context) error) {
		file, line := placeOf(place)
		t.Run(fmt.Sprintf("%s:%d", name, line), func(t *testing.T) {
			if reported := len(wantsAt(t, file, line)) > 0; reported != (bad != nil) {
				t.Fatalf("the case has a report: %t, and a value that can't run: %t", reported, bad != nil)
			}
			if bad == nil {
				if err := runQueued(known, run); err != nil {
					t.Errorf("no analyzer reports the dispatch, but it fails with %q", err)
				}
				return
			}
			unknown := fmt.Sprintf("queue: %T isn't a job the application knows: ", bad)
			if err := runQueued(known, run); err == nil || !strings.HasPrefix(err.Error(), unknown) {
				t.Errorf("an application that doesn't list the job fails with %v, not with %q", err, unknown)
			}
			err := runQueued(append(slices.Clone(known), bad), run)
			if err == nil || !strings.Contains(err.Error(), fmt.Sprintf("%T", bad)) {
				t.Errorf("an application that lists the job fails with %v, not with an error of %T", err, bad)
			}
		})
	}
	for _, c := range handle.Dispatches {
		check("Dispatches", c.Run, c.Known, c.Bad, c.Run)
	}
	for _, p := range handle.Plans {
		check("Plans", p.Add, p.Known, p.Bad, func(ctx context.Context) (err error) {
			s := schedule.New(schedule.Config{Dispatch: func(_ context.Context, job any, _, _ string) error {
				_, err = queue.Dispatch(ctx, job)

				return err
			}})
			p.Add(s)
			if due, _ := s.Run(ctx, nil); due != 1 {
				return errors.New("the schedule runs no task")
			}

			return err
		})
	}
	for _, listener := range handle.Listeners {
		file, line := placeOf(listener)
		t.Run(fmt.Sprintf("Listeners:%d", line), func(t *testing.T) {
			app, err := queueApp(laravel.Options{Listeners: []laravel.Listener{listener()}})
			if err == nil {
				_ = app.Close()
			}
			if reported := len(wantsAt(t, file, line)) > 0; reported != (err != nil) {
				t.Errorf("an analyzer reports the listener: %t, but the boot gives %v", reported, err)
			}
		})
	}
}

// A receipt is the job of a listener that returns a pointer to it.
type receipt struct{ order int64 }

func (*receipt) Handle(context.Context) error { return nil }

func (r receipt) JobOptions() queue.Options { return queue.Options{Tries: int(r.order)} }

// TestAPointerIsNoFixForAListenersJob shows why the reports on the job of
// laravel.ListenQueued don't suggest one: the boot calls the job's methods on a
// nil pointer.
func TestAPointerIsNoFixForAListenersJob(t *testing.T) {
	got := panicOf(func() {
		listener := laravel.ListenQueued(func(handle.Paid) *receipt { return &receipt{1} })
		_, _ = queueApp(laravel.Options{Listeners: []laravel.Listener{listener}})
	})
	if got == "" {
		t.Error("the application boots with a listener whose job is a pointer")
	}
}

// optionalMethods are the methods that the framework may call on a job, besides
// Handle.
var optionalMethods = []string{"JobOptions", "Middleware", "Failed", "JobName", "UniqueID", "DebounceID"}

var neverCalled = regexp.MustCompile(`never calls the (\w+) method`)

// TestAMethodWithAPointerReceiverIsNeverCalled runs each case of package
// optional. The framework must call each optional method that the job's type or
// its pointer has, but for those that a want of the case names.
func TestAMethodWithAPointerReceiverIsNeverCalled(t *testing.T) {
	check := func(name string, place, job any, options laravel.Options, run func(ctx context.Context) error) {
		file, line := placeOf(place)
		t.Run(fmt.Sprintf("%s:%d", name, line), func(t *testing.T) {
			var never []string
			for _, want := range wantsAt(t, file, line) {
				never = append(never, neverCalled.FindStringSubmatch(want.String())[1])
			}
			shared.Called = nil
			app, err := queueApp(options)
			if err != nil {
				t.Fatal(err)
			}
			defer func() { _ = app.Close() }()
			if err := run(app.Context(context.Background())); err != nil && !errors.Is(err, optional.ErrTried) {
				t.Fatal(err)
			}
			typ := reflect.TypeOf(job)
			if typ.Kind() != reflect.Pointer {
				typ = reflect.PointerTo(typ)
			}
			for _, method := range optionalMethods {
				if _, ok := typ.MethodByName(method); !ok {
					continue
				}
				called, reported := slices.Contains(shared.Called, method), slices.Contains(never, method)
				if called == reported {
					t.Errorf("the framework calls %s: %t, and an analyzer says that it never does: %t", method, called, reported)
				}
			}
		})
	}
	for _, c := range optional.Dispatches {
		check("Dispatches", c.Run, c.Job, laravel.Options{Jobs: []any{c.Job}}, c.Run)
	}
	for _, l := range optional.Lists {
		check("Lists", l.Options, l.Job, l.Options(), func(ctx context.Context) error {
			_, err := queue.Dispatch(ctx, l.Job)

			return err
		})
	}
}
