package oracle_test

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"regexp"
	"slices"
	"strings"
	"testing"

	"go.laravel.com"
	"go.laravel.com/db"
	"go.laravel.com/db/sqlite"
	"go.laravel.com/model"
	"go.laravel.com/queue"
	"go.laravel.com/schedule"
	"go.laravel.com/workflow"

	"example.com/app/json/hidden"
	"example.com/app/queue/enclosed"
	"example.com/app/queue/instep"
	"example.com/app/queue/wholemodel"
)

// enclosedArea is the cases of the chains and the batches that are given where the queue
// takes none. Each runs in a job of a batch. enclosed.Unsure isn't here: the analyzer is
// silent on it.
var enclosedArea = func() area {
	var run func(ctx context.Context) error
	a := area{
		groups:  map[string][]func(){},
		origins: map[string][]any{},
		use:     func(context.Context) {},
		outcome: func(set func()) (string, bool) {
			set()
			if err := runQueued(enclosed.Known, run); err != nil {
				return strings.CutPrefix(err.Error(), "queue: ")
			}

			return "", false
		},
	}
	for _, c := range enclosed.Cases {
		a.groups["queue/enclosed.Cases"] = append(a.groups["queue/enclosed.Cases"], func() { run = c })
		a.origins["queue/enclosed.Cases"] = append(a.origins["queue/enclosed.Cases"], c)
	}

	return a
}()

// tablesApp builds an application whose queue runs each job as it is dispatched, and
// whose database has the tables that statements create.
func tablesApp(t *testing.T, options laravel.Options, statements ...string) context.Context {
	t.Helper()
	options.Config = appConfig()
	options.Config.Queue.Default = "sync"
	options.Drivers = []db.Driver{sqlite.Driver}
	options.Logger = slog.New(slog.DiscardHandler)
	app, err := laravel.New(options)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = app.Close() })
	ctx := app.Context(context.Background())
	for _, statement := range statements {
		if _, err := db.Exec(ctx, statement); err != nil {
			t.Fatal(err)
		}
	}

	return ctx
}

// TestABatchAddedToItsOwnFails runs a batch whose job adds another one. The queue refuses
// it once the job is done, which queue.Attempt leaves out, so the batch needs its tables.
func TestABatchAddedToItsOwnFails(t *testing.T) {
	ctx := tablesApp(t, laravel.Options{Jobs: enclosed.Known})
	if err := queue.CreateTables(ctx); err != nil {
		t.Fatal(err)
	}
	_, err := queue.NewBatch(enclosed.Merge{}).Dispatch(ctx)
	if err == nil {
		t.Fatal("an analyzer reports the batch, but its dispatch gives no error")
	}
	file, line := placeOf(enclosed.Merge.Handle)
	if want := wantsAt(t, file, line); matching(want, strings.TrimPrefix(err.Error(), "queue: ")) == nil {
		t.Errorf("the batch fails with %q, not with %v", err, want)
	}
}

// TestAScheduledChainFails runs each schedule of package enclosed when its task is due. The
// queue must refuse what one with a want dispatches, and take what each other does.
func TestAScheduledChainFails(t *testing.T) {
	for _, plan := range enclosed.Plans {
		file, line := placeOf(plan)
		t.Run(fmt.Sprintf("Plans:%d", line), func(t *testing.T) {
			err := runQueued(enclosed.Known, func(ctx context.Context) (err error) {
				s := schedule.New(schedule.Config{Dispatch: func(_ context.Context, job any, _, _ string) error {
					_, err = queue.Dispatch(ctx, job)

					return err
				}})
				plan(s)
				if due, _ := s.Run(ctx, nil); due != 1 {
					return errors.New("the schedule runs no task")
				}

				return err
			})
			want := wantsAt(t, file, line)
			switch {
			case len(want) == 0 && err != nil:
				t.Errorf("no analyzer reports the task, but it fails with %q", err)
			case len(want) > 0 && (err == nil || matching(want, strings.TrimPrefix(err.Error(), "queue: ")) == nil):
				t.Errorf("the task gives %v, not %v", err, want)
			}
		})
	}
}

// TestCurrentStepNeedsAStep runs each case of package instep. The run of one with a want,
// which may be in the work of a step, must fail with its words, and each other complete.
func TestCurrentStepNeedsAStep(t *testing.T) {
	var starts []int
	for _, c := range instep.Cases {
		_, line := placeOf(c)
		starts = append(starts, line)
	}
	for i, c := range instep.Cases {
		file, line := placeOf(c)
		t.Run(fmt.Sprintf("Cases:%d", line), func(t *testing.T) {
			var wants []*regexp.Regexp
			for at := line; at < line+12 && (at == line || !slices.Contains(starts, at)); at++ {
				wants = append(wants, wantsAt(t, file, at)...)
			}
			failure, err := failureOf(instep.Flow{Case: i})
			if err != nil {
				t.Fatal(err)
			}
			if len(wants) == 0 {
				if failure != "" {
					t.Errorf("no analyzer reports the call, but the run fails with %q", failure)
				}
				return
			}
			if !wants[0].MatchString(failure) {
				t.Errorf("the run fails with %q, not with %v", failure, wants[0])
			}
		})
	}
}

// TestAWorkflowStoresTheWholeModel changes the row of a user that a workflow and a job hold
// in a field tagged queue:"model". The job must read the new row, and the workflow what it
// was started with.
func TestAWorkflowStoresTheWholeModel(t *testing.T) {
	for _, c := range wholemodel.Cases {
		value := c.Make(wholemodel.User{ID: 1, Name: "old"})
		t.Run(fmt.Sprintf("%T", value), func(t *testing.T) {
			options := laravel.Options{Jobs: []any{value}}
			if c.Ignored {
				options = laravel.Options{Workflows: []any{value}}
			}
			ctx := tablesApp(t, options, "create table users (id integer primary key, name text not null)", "insert into users values (1, 'new')")
			wholemodel.Names = nil
			var err error
			want := []string{"new"}
			if c.Ignored {
				_, err = workflow.Start(ctx, value)
				want = []string{"old"}
			} else {
				_, err = queue.Dispatch(ctx, value)
			}
			if err != nil {
				t.Fatal(err)
			}
			if !slices.Equal(wholemodel.Names, want) {
				t.Errorf("%T reads the names %q, not %q", value, wholemodel.Names, want)
			}
		})
	}
}

// isFlow reports whether value is one of the workflows of package hidden.
func isFlow(value any) bool {
	_, ok := value.(interface{ Handle(run *workflow.Run) error })

	return ok
}

// TestAHiddenColumnIsLost runs each case of package hidden with a user whose row has a
// password and a token. One with a want must read an empty password, or leave the row
// without one of the columns, and each other must read and keep them.
func TestAHiddenColumnIsLost(t *testing.T) {
	var jobs, workflows []any
	for _, known := range hidden.All {
		if isFlow(known) {
			workflows = append(workflows, known)
			continue
		}
		jobs = append(jobs, known)
	}
	columns := regexp.MustCompile(`empties (\w+)(?: and (\w+))? in the row`)
	check := func(name string, place any, run func(ctx context.Context, u hidden.User) error) {
		file, line := placeOf(place)
		t.Run(fmt.Sprintf("%s:%d", name, line), func(t *testing.T) {
			ctx := tablesApp(t, laravel.Options{Jobs: jobs, Workflows: workflows},
				"create table users (id integer primary key, name text not null, password text not null, token text)",
				"create table posts (id integer primary key, user_id integer not null)",
				"insert into users values (1, 'ada', 'secret', 'kept')")
			user, err := model.Find[hidden.User](ctx, 1)
			if err != nil {
				t.Fatal(err)
			}
			hidden.Read = nil
			if err := run(ctx, user); err != nil {
				t.Fatal(err)
			}
			row, err := model.Find[hidden.User](ctx, 1)
			if err != nil {
				t.Fatal(err)
			}
			var emptied []string
			if row.Password == "" {
				emptied = append(emptied, "password")
			}
			if row.Token == nil {
				emptied = append(emptied, "token")
			}
			wants := wantsAt(t, file, line)
			if len(wants) == 0 {
				if len(emptied) > 0 || slices.Contains(hidden.Read, "") {
					t.Errorf("no analyzer reports the case, but it empties %q and reads %q", emptied, hidden.Read)
				}
				return
			}
			if m := columns.FindStringSubmatch(wants[0].String()); m != nil {
				if want := slices.DeleteFunc(m[1:], func(s string) bool { return s == "" }); !slices.Equal(emptied, want) {
					t.Errorf("the case empties %q, not %q", emptied, want)
				}
			} else if !slices.Equal(hidden.Read, []string{""}) {
				t.Errorf("an analyzer says that the password is empty, but the case reads %q", hidden.Read)
			}
		})
	}
	for _, c := range hidden.Cases {
		check("Cases", c.Place, func(ctx context.Context, u hidden.User) error {
			value := c.Make(u)
			if isFlow(value) {
				_, err := workflow.Start(ctx, value)

				return err
			}
			_, err := queue.Dispatch(ctx, value)

			return err
		})
	}
	check("Failed", hidden.Failing.Failed, func(ctx context.Context, u hidden.User) error {
		if _, err := queue.Dispatch(ctx, hidden.Failing{User: u}); !errors.Is(err, context.Canceled) {
			return fmt.Errorf("the job ends with %v", err)
		}

		return nil
	})
	check("Finally", hidden.Done.Finally, func(ctx context.Context, u hidden.User) error {
		if err := queue.CreateTables(ctx); err != nil {
			return err
		}
		_, err := queue.NewBatch(hidden.Found{UserID: 1}).Finally(hidden.Done{User: u}).Dispatch(ctx)
		hidden.Read = slices.DeleteFunc(hidden.Read, func(s string) bool { return s != "" })

		return err
	})
}
