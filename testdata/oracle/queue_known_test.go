package oracle_test

import (
	"context"
	"fmt"
	"log/slog"
	"path/filepath"
	"reflect"
	"regexp"
	"slices"
	"strings"
	"testing"
	"time"

	"go.laravel.com"
	"go.laravel.com/db"
	"go.laravel.com/db/sqlite"
	"go.laravel.com/queue"

	"example.com/app/queue/onlypointer"
	"example.com/app/queue/onlypointer/jobs"
	"example.com/app/queue/onlypointerflow"
	"example.com/app/queue/onlypointerflow/flows"
	"example.com/app/queue/released"
	"example.com/app/queue/unknown"
	"example.com/app/queue/unknown/listing"
	"example.com/app/queue/unknown/sender"
	"example.com/app/queue/unstarted"
	"example.com/app/queue/unstarted/roster"
	"example.com/app/queue/unstarted/starter"
)

// A line is a queue driver that keeps one job. A released job is there at once, and
// each reservation is one more attempt, as in the framework's own drivers.
type line struct {
	payload  []byte
	attempts int
}

func (l *line) Push(_ context.Context, _ string, payload []byte, _ time.Duration) error {
	l.payload = payload

	return nil
}

func (l *line) Reserve(context.Context, []string) (queue.Reserved, error) {
	if l.payload == nil {
		return nil, nil
	}
	l.attempts++

	return &reservation{l, l.payload}, nil
}

func (l *line) Clear(context.Context, string) (int64, error) { return 0, nil }

type reservation struct {
	line    *line
	payload []byte
}

func (*reservation) Queue() string                       { return "default" }
func (r *reservation) Payload() []byte                   { return r.payload }
func (r *reservation) Attempts() int                     { return r.line.attempts }
func (*reservation) Renew(context.Context) (bool, error) { return true, nil }

func (r *reservation) Delete(context.Context) (bool, error) {
	r.line.payload = nil

	return true, nil
}

func (*reservation) Release(context.Context, time.Duration) (bool, error) { return true, nil }

// workOn dispatches job to a queue, and lets a worker of it run three times. It
// returns the error of the last run of the worker that had the job.
func workOn(t *testing.T, job queue.Job) (last error) {
	t.Helper()
	options := laravel.Options{
		Config: appConfig(), Drivers: []db.Driver{sqlite.Driver}, Logger: slog.New(slog.DiscardHandler), Jobs: []any{job},
		QueueConnections: map[string]queue.Connection{"line": {Driver: &line{}}},
	}
	options.Config.Queue.Default = "line"
	options.Config.Queue.Failed.Discard = true
	app, err := laravel.New(options)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = app.Close() }()
	ctx := app.Context(context.Background())
	if _, err := queue.Dispatch(ctx, job); err != nil {
		t.Fatal(err)
	}
	worker, err := queue.From(ctx).Worker("line")
	if err != nil {
		t.Fatal(err)
	}
	for range 3 {
		reserved, err := worker.Reserve(ctx, []string{"default"})
		if err != nil {
			t.Fatal(err)
		}
		if reserved == nil {
			break
		}
		processed, err := worker.Process(ctx, reserved)
		if err != nil {
			t.Fatal(err)
		}
		last = processed.Err
	}

	return last
}

// TestAReleaseIsTheEnd runs each case of package released on a worker. One with a want
// must release itself once, and then fail before it runs again. One without must
// release itself again. On the sync connection, each job runs once, and the release is
// dropped without an error.
func TestAReleaseIsTheEnd(t *testing.T) {
	for i, c := range released.Cases {
		t.Run(fmt.Sprintf("Cases:%d:%T", i, c.Job), func(t *testing.T) {
			file, at := placeOf(c.At)
			reported := len(wantsAt(t, file, at)) > 0
			released.Releases = 0
			err := workOn(t, c.Job.(queue.Job))
			if again := released.Releases > 1; again == reported {
				t.Errorf("the job releases itself %d times, and an analyzer reports it: %t", released.Releases, reported)
			}
			if !reported {
				return
			}
			if err == nil || !strings.HasSuffix(err.Error(), "has been attempted more than its 1 Tries allow") {
				t.Errorf("the job ends with %v, not for its tries", err)
			}
			released.Releases = 0
			app, err := queueApp(laravel.Options{Jobs: []any{c.Job}})
			if err != nil {
				t.Fatal(err)
			}
			defer func() { _ = app.Close() }()
			if _, err := queue.Dispatch(app.Context(context.Background()), c.Job.(queue.Job)); err != nil || released.Releases != 1 {
				t.Errorf("on sync, the job releases itself %d times, and gives %v", released.Releases, err)
			}
		})
	}
}

// failureOn is the error of run on an application with options, without its package's
// prefix, or "".
func failureOn(options laravel.Options, run func(ctx context.Context) error) (string, error) {
	app, err := queueApp(options)
	if err != nil {
		return "", err
	}
	defer func() { _ = app.Close() }()
	if err := run(app.Context(context.Background())); err != nil {
		_, words, _ := strings.Cut(err.Error(), ": ")

		return words, nil
	}

	return "", nil
}

// hinted gives the framework's words in a want, and the analyzer's hint after them.
func hinted(want *regexp.Regexp) (words, hint string) {
	unescape := strings.NewReplacer(`\`, "")

	return unescape.Replace(want.String()), strings.TrimSuffix(unescape.Replace(hintOf[want]), ")$")
}

// TestAnApplicationKnowsOneForm runs each case of the packages unknown and unstarted.
// One with a want must fail with its words, whole but for the hint, and one without must run. No
// application can know both forms of a type that a report is on.
func TestAnApplicationKnowsOneForm(t *testing.T) {
	check := func(name string, list func() laravel.Options, both func(forms []any) laravel.Options, bad any, run func(context.Context) error) {
		file, at := placeOf(run)
		t.Run(fmt.Sprintf("%s:%d", name, at), func(t *testing.T) {
			var wants []string
			for _, want := range wantsAt(t, file, at) {
				words, _ := hinted(want)
				wants = append(wants, words)
			}
			got, err := failureOn(list(), run)
			switch {
			case err != nil:
				t.Fatal(err)
			case len(wants) == 0 && got != "":
				t.Errorf("no analyzer reports the case, but it fails with %q", got)
			case len(wants) > 0 && !slices.Contains(wants, got):
				t.Errorf("the case fails with %q, but the wants are %v", got, wants)
			}
			if bad == nil {
				return
			}
			app, err := queueApp(both([]any{bad, otherForm(bad)}))
			if err == nil {
				_ = app.Close()
			}
			if err == nil || !strings.Contains(err.Error(), "are both named") {
				t.Errorf("an application that lists both forms of %T gives %v", bad, err)
			}
		})
	}
	for _, c := range unknown.Cases {
		check("Dispatches", c.Options, func(forms []any) laravel.Options { return laravel.Options{Jobs: forms} }, c.Job, c.Run)
	}
	for _, c := range unstarted.Cases {
		check("Starts", c.Options, func(forms []any) laravel.Options { return laravel.Options{Workflows: forms} }, c.Workflow, c.Run)
	}
}

// TestAnApplicationThatListsThePointerDoesntKnowTheValue runs each case of the packages
// onlypointer and onlypointerflow. One with a want must fail, as the application doesn't
// know the value, whatever its methods, and one without must run.
func TestAnApplicationThatListsThePointerDoesntKnowTheValue(t *testing.T) {
	check := func(name string, options laravel.Options, run func(context.Context) error) {
		file, at := placeOf(run)
		t.Run(fmt.Sprintf("%s:%d", name, at), func(t *testing.T) {
			got, err := failureOn(options, run)
			if err != nil {
				t.Fatal(err)
			}
			if reported := len(wantsAt(t, file, at)) > 0; reported != strings.Contains(got, " the application knows: ") || !reported && got != "" {
				t.Errorf("an analyzer reports the case: %t, and it gives %q", reported, got)
			}
		})
	}
	for _, run := range onlypointer.Cases {
		check("Dispatches", laravel.Options{Jobs: jobs.All}, run)
	}
	for _, run := range onlypointerflow.Cases {
		check("Starts", laravel.Options{Workflows: flows.All}, run)
	}
}

// otherForm is what a pointer points to, or a pointer to a value.
func otherForm(value any) any {
	v := reflect.ValueOf(value)
	if v.Kind() == reflect.Pointer {
		return v.Elem().Interface()
	}
	pointer := reflect.New(v.Type())
	pointer.Elem().Set(v)

	return pointer.Interface()
}

// TestTheListHasTheDispatchesOfItsImports runs what the packages sender and starter
// give, on the applications of the packages that list it. The wants at the lists must
// have the error of each that fails, and its place, and no other.
func TestTheListHasTheDispatchesOfItsImports(t *testing.T) {
	// The value is given on the line of its function, or below it.
	check := func(options func() laravel.Options, dir string, below int, runs ...func(context.Context) error) {
		file, at := placeOf(options)
		hints := map[string]string{}
		for _, want := range wantsAt(t, file, at) {
			words, hint := hinted(want)
			hints[words] = hint
		}
		failed := map[string]int{}
		for _, run := range runs {
			got, err := failureOn(options(), run)
			if err != nil {
				t.Fatal(err)
			}
			if got == "" {
				continue
			}
			failed[got]++
			file, at := placeOf(run)
			place := fmt.Sprintf("%s/%s:%d", dir, filepath.Base(file), at+below)
			// A hint has the first three places.
			if failed[got] <= 3 && !strings.Contains(hints[got], place) {
				t.Errorf("%s fails with %q, and the hint after that is %q", place, got, hints[got])
			}
		}
		if len(failed) == 0 || len(failed) != len(hints) {
			t.Errorf("the values fail with %v, but the wants are %v", failed, hints)
		}
		for words, n := range failed {
			if places := strings.Count(hints[words], ".go:"); places != min(n, 3) || n > 3 && !strings.HasSuffix(hints[words], fmt.Sprintf(" and %d more)", n-3)) {
				t.Errorf("%d values fail with %q, but the hint after that is %q", n, words, hints[words])
			}
		}
	}
	check(listing.Options, reflect.TypeFor[sender.Digest]().PkgPath(), 0, sender.Cases...)
	check(roster.Options, reflect.TypeFor[starter.Trial]().PkgPath(), 1, starter.Start)
}
