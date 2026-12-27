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
	"example.com/app/queue/pointed"
	"example.com/app/queue/repeated"
	"example.com/app/queue/shared"
	"example.com/app/queue/started"
	"example.com/app/queue/uncalled"
	"example.com/app/queue/uncaught"
)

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
	for _, c := range uncaught.Cases {
		a.groups["queue/uncaught.Cases"] = append(a.groups["queue/uncaught.Cases"], func() {
			batch = callback.Case{Known: []any{uncaught.Charge{}, c.Callback}, Run: c.Run}
		})
		a.origins["queue/uncaught.Cases"] = append(a.origins["queue/uncaught.Cases"], c.Run)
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

// The other cases of the queue area aren't an area of the oracle. A list of jobs or of
// workflows may stop the boot with several errors at once, and each must have a report.

// TestAListedJobStopsTheBoot boots an application with each case of the packages boot and
// listed. It must fail with exactly the errors that the case has wants for, whole, or boot
// when it has none.
func TestAListedJobStopsTheBoot(t *testing.T) {
	check := func(prefix string, list func() laravel.Options) {
		file, line := placeOf(list)
		t.Run(fmt.Sprintf("%s%d", prefix, line), func(t *testing.T) {
			var got []string
			app, err := queueApp(list())
			if err == nil {
				_ = app.Close()
			} else {
				got = strings.Split(err.Error(), "\n")
			}
			wants := wantsAt(t, file, line)
			for _, words := range got {
				words = strings.TrimPrefix(words, prefix)
				if matching(wants, words) == nil {
					t.Errorf("the boot fails with %q, which no report says", words)
				}
			}
			if len(got) != len(wants) {
				t.Errorf("the boot fails with %d errors, and the case has %d reports: %q", len(got), len(wants), got)
			}
		})
	}
	for _, list := range boot.Lists {
		check("queue: ", list)
	}
	for _, list := range listed.Lists {
		check("workflow: ", list)
	}
}

// queuejob and workflow report the cases below in words of ours. A dispatch that fails has one message
// or another, by what laravel.Options.Jobs has, and so has a start, by what
// laravel.Options.Workflows has.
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

var neverCalled = regexp.MustCompile(`, since its (\w+) method`)

// refusedMethod finds the method in an error that stops the boot.
var refusedMethod = regexp.MustCompile(`^(?:\w+: )?the method \S+\.(\w+) has `)

// TestAnOptionalMethodOfAnotherFormFailsEachDispatch runs each case of the packages
// optional, jobsignature, uncalled, and flowsignature. One with wants must fail on an
// application that doesn't list the type, as it doesn't know it, and must stop the boot of
// one that does, for exactly the methods that its wants name. One without must run, and the
// framework must call each optional method that the type of the value, or its pointer, has.
func TestAnOptionalMethodOfAnotherFormFailsEachDispatch(t *testing.T) {
	check := func(name string, value any, list func(...any) laravel.Options, run func(ctx context.Context) error) {
		file, line := placeOf(run)
		t.Run(fmt.Sprintf("%s:%d", name, line), func(t *testing.T) {
			var refused []string
			for _, want := range wantsAt(t, file, line) {
				refused = append(refused, neverCalled.FindStringSubmatch(want.String())[1])
			}
			// The boot calls the methods that give the name and the options.
			shared.Called = nil
			app, err := queueApp(list(value))
			if len(refused) > 0 {
				if err == nil {
					_ = app.Close()
					t.Fatalf("an application that lists %T boots", value)
				}
				var got []string
				for line := range strings.Lines(err.Error()) {
					if m := refusedMethod.FindStringSubmatch(line); m != nil {
						got = append(got, m[1])
					} else {
						t.Errorf("the boot fails with %q, which no report says", line)
					}
				}
				slices.Sort(got)
				slices.Sort(refused)
				if !slices.Equal(got, refused) {
					t.Errorf("the boot fails for the methods %q, and the reports are on %q", got, refused)
				}
				if app, err = queueApp(list()); err != nil {
					t.Fatal(err)
				}
				defer func() { _ = app.Close() }()
				if err := run(app.Context(context.Background())); err == nil || !strings.Contains(err.Error(), fmt.Sprintf(": %T isn't a ", value)) {
					t.Errorf("an application that doesn't list %T fails with %v", value, err)
				}

				return
			}
			if err != nil {
				t.Fatal(err)
			}
			defer func() { _ = app.Close() }()
			if err := run(app.Context(context.Background())); err != nil && !errors.Is(err, optional.ErrTried) && !errors.Is(err, uncalled.ErrTried) {
				t.Fatal(err)
			}
			compareCalled(t, value, optionalMethods, shared.Called, nil)
		})
	}
	jobs := func(list ...any) laravel.Options { return laravel.Options{Jobs: list} }
	workflows := func(list ...any) laravel.Options { return laravel.Options{Workflows: list} }
	for _, c := range optional.Dispatches {
		check("optional", c.Job, jobs, c.Run)
	}
	for _, c := range jobsignature.Dispatches {
		check("jobsignature", c.Job, jobs, c.Run)
	}
	for _, c := range uncalled.Starts {
		check("uncalled", c.Workflow, workflows, c.Run)
	}
	for _, c := range flowsignature.Starts {
		check("flowsignature", c.Workflow, workflows, c.Run)
	}
}

// TestADispatchWithACallbackOfAnotherFormFails runs each case of package pointed. An application that doesn't list
// the callback doesn't know it, and one that lists it doesn't boot.
func TestADispatchWithACallbackOfAnotherFormFails(t *testing.T) {
	for _, c := range pointed.Cases {
		file, line := placeOf(c.Run)
		t.Run(fmt.Sprintf("Cases:%d", line), func(t *testing.T) {
			if len(wantsAt(t, file, line)) != 1 {
				t.Fatal("the case has no want of its own")
			}
			known := []any{pointed.Import{}}
			if err := runQueued(known, c.Run); err == nil || !strings.HasPrefix(err.Error(), fmt.Sprintf("queue: %T isn't a job the application knows: ", c.Callback)) {
				t.Errorf("an application that doesn't list the callback fails with %v", err)
			}
			if err := runQueued(append(known, c.Callback), c.Run); err == nil || !strings.Contains(err.Error(), fmt.Sprintf("the method %T.", c.Callback)) || !refusedMethod.MatchString(err.Error()) {
				t.Errorf("an application that lists the callback fails with %v", err)
			}
		})
	}
}

// TestAChainRunsItsCallback runs each chain of package uncaught without a want, whose job
// fails. The chain must run the callback.
func TestAChainRunsItsCallback(t *testing.T) {
	for _, c := range uncaught.Cases {
		file, line := placeOf(c.Run)
		if len(wantsAt(t, file, line)) > 0 {
			continue
		}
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
			if want := []string{"Catch"}; !slices.Equal(shared.Called, want) {
				t.Errorf("the chain calls %q on the callback, not %q", shared.Called, want)
			}
		})
	}
}
