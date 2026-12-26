package oracle_test

import (
	"cmp"
	"context"
	"errors"
	"fmt"
	"log/slog"
	"regexp"
	"slices"
	"strings"
	"testing"

	"go.laravel.com"
	"go.laravel.com/workflow"

	"example.com/app/json/restored"
	"example.com/app/json/stepped"
)

// jsonError matches what encoding/json/v2 says of a value that it can't encode or
// decode: which of the two, the type that it fails at, and the place and the reason, if it has them.
var jsonError = regexp.MustCompile(`json: (?:cannot|unable to) (marshal|unmarshal)(?: JSON .*?)?(?: from| into) Go (.+?)(?: within "([^"]*)")?(?:: (.*))?$`)

// judge holds the failure of a case, or "", to its wants. A want says which of the
// mistakes it is: a value that can't be encoded, one that can't be decoded, or a
// field that is lost, for which the case fails with lost. stage matches the
// framework's words before those of encoding/json/v2, for each of the first two.
func judge(t *testing.T, wants []*regexp.Regexp, failure string, lost error, stage map[string]string) {
	t.Helper()
	if len(wants) == 0 {
		if failure != "" {
			t.Errorf("no analyzer reports the case, but it fails with %q", failure)
		}
		return
	}
	want := wants[0].String()
	if strings.Contains(want, " loses ") {
		if failure != lost.Error() {
			t.Errorf("an analyzer says that the case loses a field, but it gives %q", failure)
		}
		return
	}
	m := jsonError.FindStringSubmatch(failure)
	if m == nil {
		t.Fatalf("an analyzer reports the case, but it gives %q", failure)
	}
	says := map[string]string{"marshal": " can't be written as JSON", "unmarshal": " back, since "}[m[1]]
	if !strings.Contains(want, says) || !regexp.MustCompile(stage[m[1]]).MatchString(failure) {
		t.Errorf("the framework fails with %q, but the want is %s", failure, want)
	}
	// The fix may name the type too, so only the place counts: a field of the type, or the
	// value itself.
	typ := regexp.QuoteMeta(m[2])
	said := strings.Contains(want, ", a "+typ+", ") || strings.Contains(want, ", an "+typ+", ") || strings.Contains(want, " a method of "+typ+", ")
	if m[3] == "" {
		said = !strings.Contains(want, " its ") && strings.Contains(want, typ)
	} else if strings.HasPrefix(m[4], "cannot derive concrete type for nil interface") {
		// The report says only that it is an interface.
		said = strings.Contains(want, ", an interface, held")
	}
	if !said {
		t.Errorf("json/v2 refuses %s, but the want is %s", m[2], want)
	}
	if m[3] != "" {
		place := regexp.MustCompile(`its (?:field|element) ([^ ,]+)`).FindStringSubmatch(want)
		if place == nil || strings.Trim(regexp.MustCompile(`\W+`).ReplaceAllString(place[1], "/"), "/") != strings.Trim(m[3], "/") {
			t.Errorf("json/v2 refuses %s, but the want is %s", m[3], want)
		}
	}
	// The report gives the reasons for a struct, and says in words of its own what is
	// wrong with a time.Duration and an interface.
	if strings.HasPrefix(m[4], "Go struct") && !strings.Contains(want, regexp.QuoteMeta(" ("+m[4]+")")) {
		t.Errorf("json/v2 gives the reason %q, but the want is %s", m[4], want)
	}
}

// logged is a slog.Handler that keeps the first error that the queue logs, but for that
// of the job that fails so that a callback runs. It is that of the callback.
type logged struct {
	slog.Handler
	first *string
}

func (logged) Enabled(context.Context, slog.Level) bool { return true }

func (l logged) WithAttrs([]slog.Attr) slog.Handler { return l }

func (l logged) WithGroup(string) slog.Handler { return l }

func (l logged) Handle(_ context.Context, r slog.Record) error {
	if r.Level >= slog.LevelError && *l.first == "" && r.Message != restored.ErrBroken.Error() {
		*l.first = r.Message
	}

	return nil
}

// TestAJobThatCantBeReadBackFails runs each case of package restored on an application
// that lists its jobs, and whose queue runs each job at once, from what it stored. One
// with a want must fail as the want says, and each other must run.
func TestAJobThatCantBeReadBackFails(t *testing.T) {
	for _, c := range restored.Dispatches {
		file, line := placeOf(c.Run)
		t.Run(fmt.Sprintf("Restored:%d", line), func(t *testing.T) {
			var log string
			app, err := queueApp(laravel.Options{Jobs: c.Known, Logger: slog.New(logged{first: &log})})
			if err != nil {
				t.Fatal(err)
			}
			defer func() { _ = app.Close() }()
			failure := ""
			if err := c.Run(app.Context(context.Background())); err != nil {
				failure = err.Error()
			}
			if failure == restored.ErrBroken.Error() {
				failure = log
			}
			judge(t, wantsAt(t, file, line), failure, restored.ErrLost, map[string]string{
				"marshal":   `^queue: the (job|callback) \S+ couldn't be encoded: `,
				"unmarshal": `^queue: the job \S+ couldn't be read back: `,
			})
		})
	}
}

// TestAWorkflowThatCantBeStoredFails runs each case of package stepped: the starts, the
// steps, the outputs, and the resumes. One with a want must fail as the want says, in
// the call or in the run, and each other must complete.
func TestAWorkflowThatCantBeStoredFails(t *testing.T) {
	// ended runs a case, and gives the error of the call, or else that of the run.
	ended := func(flow any, waits bool, run func(ctx context.Context) error) string {
		app, err := queueApp(laravel.Options{Workflows: []any{flow}})
		if err != nil {
			t.Fatal(err)
		}
		defer func() { _ = app.Close() }()
		ctx := app.Context(context.Background())
		if waits {
			if _, err := workflow.Start(ctx, flow); err != nil {
				t.Fatal(err)
			}
		}
		if err := run(ctx); err != nil {
			return err.Error()
		}
		runs, err := workflow.Runs(ctx, workflow.Filter{})
		if err != nil || len(runs) != 1 {
			t.Fatalf("the application has the runs %v: %v", runs, err)
		}
		info, _, err := workflow.Find(ctx, runs[0].ID)
		if err != nil {
			t.Fatal(err)
		}
		if info.Status == workflow.Completed {
			return ""
		}

		return cmp.Or(info.Error, fmt.Sprintf("the run is %s", info.Status))
	}
	check := func(name string, place, flow any, waits bool, run func(ctx context.Context) error) {
		file, line := placeOf(place)
		t.Run(fmt.Sprintf("%s:%d", name, line), func(t *testing.T) {
			judge(t, wantsAt(t, file, line), ended(flow, waits, run), stepped.ErrLost, map[string]string{
				"marshal":   `^workflow: the (workflow \S+|value for the token \S+) couldn't be encoded: |returned a value that doesn't encode as JSON: `,
				"unmarshal": ` doesn't decode as \S+: `,
			})
		})
	}
	start := func(flow any) func(ctx context.Context) error {
		return func(ctx context.Context) error {
			_, err := workflow.Start(ctx, flow)

			return err
		}
	}
	for _, c := range stepped.Starts {
		check("Starts", c.Run, c.Workflow, false, c.Run)
	}
	for i, steps := range stepped.Steps {
		flow := stepped.Flow{Case: i}
		check("Steps", steps, flow, false, start(flow))
	}
	for _, o := range stepped.Outputs {
		check("Outputs", o.Handle, o.Workflow, false, start(o.Workflow))
	}
	for _, c := range stepped.Resumes {
		check("Resumes", c.Run, c.Workflow, true, c.Run)
	}
}

// TestAStepGivesWhatWasStored shows that a run isn't replayed with another value than it
// first had: a step gives what is decoded from the journal the first time too, so a
// field that isn't stored is lost at once.
func TestAStepGivesWhatWasStored(t *testing.T) {
	stepped.Seen = nil
	if failure, err := failureOf(stepped.Replay{}); err != nil || failure != "" {
		t.Fatal(errors.Join(err, errors.New(failure)))
	}
	if want := []stepped.Answer{{Yes: true}, {Yes: true}}; !slices.Equal(stepped.Seen, want) {
		t.Errorf("the run sees the results %v, not %v", stepped.Seen, want)
	}
}
