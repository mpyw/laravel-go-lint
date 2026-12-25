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
	"go.laravel.com/workflow"

	"example.com/app/queue/boot"
	"example.com/app/queue/callback"
	"example.com/app/queue/concurrent"
	"example.com/app/queue/flowsignature"
	"example.com/app/queue/handle"
	"example.com/app/queue/jobsignature"
	"example.com/app/queue/listed"
	"example.com/app/queue/optional"
	"example.com/app/queue/repeated"
	"example.com/app/queue/shared"
	"example.com/app/queue/started"
	"example.com/app/queue/uncalled"
	"example.com/app/queue/uncaught"
)

// workflowArea is the cases of the workflows that an application lists, one of
// which that can't run stops the boot. listed.Unsure isn't here: the analyzer is
// silent on it.
var workflowArea = func() area {
	var options laravel.Options
	a := area{
		groups:  map[string][]func(){},
		origins: map[string][]any{},
		use:     func(context.Context) {},
		outcome: func(run func()) (string, bool) {
			run()
			app, err := queueApp(options)
			if err == nil {
				_ = app.Close()

				return "", false
			}

			return strings.CutPrefix(err.Error(), "workflow: ")
		},
	}
	for _, list := range listed.Lists {
		a.groups["queue/listed.Lists"] = append(a.groups["queue/listed.Lists"], func() { options = list() })
		a.origins["queue/listed.Lists"] = append(a.origins["queue/listed.Lists"], list)
	}

	return a
}()

// repeatedArea is the cases of the operations that a workflow reaches. A run of one
// that reaches a name twice fails. repeated.Unsure isn't here: the analyzer is silent
// on it.
var repeatedArea = func() area {
	var flow repeated.Flow
	a := area{
		groups:  map[string][]func(){},
		origins: map[string][]any{},
		use:     func(context.Context) {},
		outcome: func(run func()) (string, bool) {
			run()
			failure, err := failureOf(flow)
			if err != nil {
				return err.Error(), false
			}

			return strings.CutPrefix(failure, fmt.Sprintf("the workflow %s.Flow ", reflect.TypeOf(flow).PkgPath()))
		},
	}
	for i, steps := range repeated.Cases {
		a.groups["queue/repeated.Cases"] = append(a.groups["queue/repeated.Cases"], func() { flow = repeated.Flow{Case: i} })
		a.origins["queue/repeated.Cases"] = append(a.origins["queue/repeated.Cases"], steps)
	}

	return a
}()

// concurrentArea is the cases of the operations that a workflow reaches after it started
// a task. concurrent's unsure.go has none: the analyzer is silent on it.
var concurrentArea = func() area {
	var flow any
	a := area{
		groups:  map[string][]func(){},
		origins: map[string][]any{},
		use:     func(context.Context) {},
		outcome: func(run func()) (string, bool) {
			run()
			failure, err := failureOf(flow)
			if err != nil {
				return err.Error(), false
			}

			return failure, strings.Contains(failure, "while a task is outstanding")
		},
	}
	for _, c := range concurrent.Cases {
		a.groups["queue/concurrent.Cases"] = append(a.groups["queue/concurrent.Cases"], func() { flow = c.Flow })
		a.origins["queue/concurrent.Cases"] = append(a.origins["queue/concurrent.Cases"], c.Handle)
	}

	return a
}()

// callbackArea is the cases of the callbacks of a batch, whose dispatch fails for one
// that lacks the method of its place. callback.Unsure isn't here: the analyzer is silent
// on it.
var callbackArea = func() area {
	var batch callback.Case
	a := area{
		groups:  map[string][]func(){},
		origins: map[string][]any{},
		use:     func(context.Context) {},
		outcome: func(run func()) (string, bool) {
			run()
			if err := runQueued(batch.Known, batch.Run); err != nil {
				return strings.CutPrefix(err.Error(), "queue: ")
			}

			return "", false
		},
	}
	for _, c := range callback.Cases {
		a.groups["queue/callback.Cases"] = append(a.groups["queue/callback.Cases"], func() { batch = c })
		a.origins["queue/callback.Cases"] = append(a.origins["queue/callback.Cases"], c.Run)
	}

	return a
}()

// failureOf runs a workflow until it ends, and gives the error that the run fails
// with, or "".
func failureOf(flow any) (string, error) {
	app, err := queueApp(laravel.Options{Workflows: []any{flow}})
	if err != nil {
		return "", err
	}
	defer func() { _ = app.Close() }()
	ctx := app.Context(context.Background())
	id, err := workflow.Start(ctx, flow)
	if err != nil {
		return "", err
	}
	run, _, err := workflow.Find(ctx, id)
	if err == nil && run.Status != workflow.Completed && run.Status != workflow.Failed {
		err = fmt.Errorf("the run is %s, and hasn't ended", run.Status)
	}

	return run.Error, err
}

// The other cases of the queue area aren't an area of the oracle. A list of jobs may
// stop the boot with several errors at once, and each must have a report.

// TestAListedJobStopsTheBoot boots an application with each case of package boot. It
// must fail with exactly the errors that the case has wants for, whole, or boot when
// it has none.
func TestAListedJobStopsTheBoot(t *testing.T) {
	for _, list := range boot.Lists {
		file, line := placeOf(list)
		t.Run(fmt.Sprintf("Lists:%d", line), func(t *testing.T) {
			var got []string
			app, err := queueApp(list())
			if err == nil {
				_ = app.Close()
			} else {
				got = strings.Split(err.Error(), "\n")
			}
			wants := wantsAt(t, file, line)
			for _, words := range got {
				words = strings.TrimPrefix(words, "queue: ")
				if matching(wants, words) == nil {
					t.Errorf("the boot fails with %q, which no report says", words)
				}
			}
			if len(got) != len(wants) {
				t.Errorf("the boot fails with %d errors, and the case has %d reports: %q", len(got), len(wants), got)
			}
		})
	}
}

// queuejob and workflow report the cases below in words of ours. A dispatch that fails has one message
// or another, by what laravel.Options.Jobs has, and so has a start, by what
// laravel.Options.Workflows has. A method that is never called has none.
//
// The Unsure functions aren't here: the analyzer is silent on them.

// queueApp builds an application whose queue runs each job as it is dispatched,
// and only notes the batches, which would need their tables.
func queueApp(options laravel.Options) (*laravel.App, error) {
	options.Config = appConfig()
	options.Config.Queue.Default = "sync"
	options.Drivers = []db.Driver{sqlite.Driver}
	if options.Logger == nil {
		options.Logger = slog.New(slog.DiscardHandler)
	}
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

// TestAStartOfATypeThatIsNoWorkflowFails runs each case of package started. One with
// a want must fail on an application whose Options.Workflows doesn't have the value
// that can't run, and must stop the boot of one that has it, both with an error of
// that type. A case without a want must pass.
func TestAStartOfATypeThatIsNoWorkflowFails(t *testing.T) {
	start := func(known []any, run func(ctx context.Context) error) error {
		app, err := queueApp(laravel.Options{Workflows: known})
		if err != nil {
			return err
		}
		defer func() { _ = app.Close() }()

		return run(app.Context(context.Background()))
	}
	for _, c := range started.Starts {
		file, line := placeOf(c.Run)
		t.Run(fmt.Sprintf("Starts:%d", line), func(t *testing.T) {
			if reported := len(wantsAt(t, file, line)) > 0; reported != (c.Bad != nil) {
				t.Fatalf("the case has a report: %t, and a value that can't run: %t", reported, c.Bad != nil)
			}
			if c.Bad == nil {
				if err := start(c.Known, c.Run); err != nil {
					t.Errorf("no analyzer reports the start, but it fails with %q", err)
				}
				return
			}
			unknown := fmt.Sprintf("workflow: %T isn't a workflow the application knows: ", c.Bad)
			if err := start(nil, c.Run); err == nil || !strings.HasPrefix(err.Error(), unknown) {
				t.Errorf("an application that doesn't list the workflow fails with %v, not with %q", err, unknown)
			}
			if app, err := queueApp(laravel.Options{Workflows: []any{c.Bad}}); err == nil {
				_ = app.Close()
				t.Errorf("an application that lists %T boots", c.Bad)
			} else if !strings.HasPrefix(err.Error(), "workflow: ") || !strings.Contains(err.Error(), fmt.Sprintf("%T", c.Bad)) {
				t.Errorf("an application that lists the workflow fails with %q, not with an error of %T", err, c.Bad)
			}
		})
	}
}

// optionalMethods are the methods that the framework may call on a job or a
// workflow, besides Handle.
var optionalMethods = []string{"JobOptions", "Middleware", "Failed", "JobName", "UniqueID", "DebounceID", "WorkflowName", "WorkflowOptions"}

var neverCalled = regexp.MustCompile(`never calls the (\w+) method`)

// TestAMethodWithAPointerReceiverIsNeverCalled runs each case of the packages
// optional and uncalled. The framework must call each optional method that the type
// of the job or the workflow, or its pointer, has, but for those that a want of the
// case names.
func TestAMethodWithAPointerReceiverIsNeverCalled(t *testing.T) {
	check := func(name string, place, value any, options laravel.Options, run func(ctx context.Context) error) {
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
			typ := reflect.TypeOf(value)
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
	for _, c := range uncalled.Starts {
		check("Starts", c.Run, c.Workflow, laravel.Options{Workflows: []any{c.Workflow}}, c.Run)
	}
	for _, l := range uncalled.Lists {
		check("Workflows", l.Options, l.Workflow, l.Options(), func(ctx context.Context) error {
			_, err := workflow.Start(ctx, l.Workflow)

			return err
		})
	}
}

// TestAMethodWithAnotherSignatureIsNeverCalled runs each job of package jobsignature and
// each workflow of package flowsignature. The framework must call each optional method
// that the type has, but for those that a want names.
func TestAMethodWithAnotherSignatureIsNeverCalled(t *testing.T) {
	check := func(value any, options laravel.Options, never map[string]string, run func(ctx context.Context) error) {
		t.Run(fmt.Sprintf("%T", value), func(t *testing.T) {
			shared.Called = nil
			app, err := queueApp(options)
			if err != nil {
				t.Fatal(err)
			}
			defer func() { _ = app.Close() }()
			if err := run(app.Context(context.Background())); err != nil {
				t.Fatal(err)
			}
			compareCalled(t, value, optionalMethods, shared.Called, never)
		})
	}
	never := neverCalledMethods(t, jobsignature.Jobs)
	for _, job := range jobsignature.Jobs() {
		check(job, laravel.Options{Jobs: []any{job}}, never, func(ctx context.Context) error {
			_, err := queue.Dispatch(ctx, job)

			return err
		})
	}
	never = neverCalledMethods(t, flowsignature.Workflows)
	for _, flow := range flowsignature.Workflows() {
		check(flow, laravel.Options{Workflows: []any{flow}}, never, func(ctx context.Context) error {
			_, err := workflow.Start(ctx, flow)

			return err
		})
	}
}

// TestAChainNeverRunsACallbackWithoutACatch runs each chain of package uncaught, whose
// job fails. The chain must run the callback of a case without a want, and none of the
// methods of one with a want. The dispatch says nothing of it: it gives the job's error.
func TestAChainNeverRunsACallbackWithoutACatch(t *testing.T) {
	for _, c := range uncaught.Cases {
		file, line := placeOf(c.Run)
		t.Run(fmt.Sprintf("Cases:%d", line), func(t *testing.T) {
			app, err := queueApp(laravel.Options{Jobs: []any{uncaught.Charge{}, c.Callback}})
			if err != nil {
				t.Fatal(err)
			}
			defer func() { _ = app.Close() }()
			shared.Called = nil
			if err := c.Run(app.Context(context.Background())); !errors.Is(err, uncaught.ErrCharge) {
				t.Errorf("the dispatch gives %v, not the error of the job", err)
			}
			want := []string{"Catch"}
			if len(wantsAt(t, file, line)) > 0 {
				want = nil
			}
			if !slices.Equal(shared.Called, want) {
				t.Errorf("the chain calls %q on the callback, not %q", shared.Called, want)
			}
		})
	}
}
