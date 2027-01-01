package oracle_test

import (
	"context"
	"errors"
	"fmt"
	"slices"
	"strconv"
	"testing"

	"go.laravel.com"
	"go.laravel.com/ai"
	"go.laravel.com/aitest"
	"go.laravel.com/auth"
	"go.laravel.com/db"
	"go.laravel.com/db/sqlite"
	"go.laravel.com/laraveltest"
	"go.laravel.com/model"
	"go.laravel.com/queue"

	"example.com/app/queue/debounced"
	"example.com/app/queue/userless"
)

// The cases below are queuejob's, which reports them in words of ours, since the
// framework says nothing.

// TestADebouncedJobWithoutItsIDRemovesAnother dispatches each job of package debounced
// for two records, and runs the queue. When its JobOptions has a want, only the second
// record may have a run, and both when it has none: each has its own, or one run is for all.
func TestADebouncedJobWithoutItsIDRemovesAnother(t *testing.T) {
	config := appConfig()
	config.Queue.Default = "database"
	app, err := laravel.New(laravel.Options{
		Config:  config,
		Drivers: []db.Driver{sqlite.Driver},
		Jobs:    []any{debounced.Reindex{}, &debounced.Refresh{}, debounced.Publish{}, debounced.Greet{}, debounced.Render{}, debounced.Tally{}, debounced.Stamp{}, debounced.Retitle{}, debounced.Summarize{}, debounced.RebuildSitemap{}},
	})
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = app.Close() }()
	ctx := app.Context(context.Background())
	conn := db.From(ctx)
	if err := queue.CreateTables(ctx); err != nil {
		t.Fatal(err)
	}
	for _, statement := range []string{
		"create table posts (id integer primary key, title text, runs integer not null default 0)",
		"insert into posts (id, title) values (1, 'a'), (2, 'b')",
	} {
		if _, err := conn.Exec(ctx, statement); err != nil {
			t.Fatal(err)
		}
	}
	worker, err := queue.From(ctx).Worker("database")
	if err != nil {
		t.Fatal(err)
	}
	for _, c := range []struct {
		name    string
		options any
		job     func(id int64) queue.Job
	}{
		{"Reindex", debounced.Reindex.JobOptions, func(id int64) queue.Job { return debounced.Reindex{PostID: id} }},
		{"Refresh", (*debounced.Refresh).JobOptions, func(id int64) queue.Job { return &debounced.Refresh{ID: fmt.Sprint(id)} }},
		{"Publish", debounced.Publish.JobOptions, func(id int64) queue.Job { return debounced.Publish{Post: &debounced.Post{ID: id}} }},
		{"Greet", debounced.Greet.JobOptions, func(id int64) queue.Job { return debounced.Greet{User: &debounced.Post{ID: id}} }},
		{"Render", debounced.Render.JobOptions, func(id int64) queue.Job { return debounced.Render{RunwayID: id} }},
		{"Tally", debounced.Tally.JobOptions, func(id int64) queue.Job { return debounced.Tally{PostID: id} }},
		{"Stamp", debounced.Stamp.JobOptions, func(id int64) queue.Job { return debounced.Stamp{PostID: id} }},
		{"Retitle", debounced.Retitle.JobOptions, func(id int64) queue.Job { return debounced.Retitle{PostID: id} }},
		{"Summarize", debounced.Summarize.JobOptions, func(id int64) queue.Job { return debounced.Summarize{PostID: id} }},
		{"RebuildSitemap", debounced.RebuildSitemap.JobOptions, func(id int64) queue.Job { return debounced.RebuildSitemap{PostID: id} }},
	} {
		t.Run(c.name, func(t *testing.T) {
			file, line := placeOf(c.options)
			want := []int64{1, 2}
			if len(wantsWithin(t, file, line)) > 0 {
				want = []int64{2}
			}
			if _, err := conn.Exec(ctx, "update posts set runs = 0"); err != nil {
				t.Fatal(err)
			}
			for _, id := range []int64{1, 2} {
				if _, err := queue.Dispatch(ctx, c.job(id)); err != nil {
					t.Fatal(err)
				}
			}
			// The waits are over.
			if _, err := conn.Exec(ctx, "update jobs set available_at = '2000-01-01 00:00:00'"); err != nil {
				t.Fatal(err)
			}
			for {
				job, err := worker.Reserve(ctx, []string{"default", "low"})
				if err != nil {
					t.Fatal(err)
				}
				if job == nil {
					break
				}
				processed, err := worker.Process(ctx, job)
				if err != nil || processed.Err != nil {
					t.Fatal(err, processed.Err)
				}
			}
			ran, err := model.Query[debounced.Post]().Where("runs", "=", 1).Oldest("id").Get(ctx)
			if err != nil {
				t.Fatal(err)
			}
			var ids []int64
			for _, post := range ran {
				ids = append(ids, post.ID)
			}
			if !slices.Equal(ids, want) {
				t.Errorf("the job runs for %d, not %d", ids, want)
			}
		})
	}
}

// TestAJobHasNoUser dispatches the jobs of package userless that read the user, as one
// who is logged in, on the sync connection and with DispatchSync. Each read with a want
// must give none. Note fails, so that its Failed runs too.
func TestAJobHasNoUser(t *testing.T) {
	for _, c := range []struct {
		job   queue.Job
		reads []any
		fails bool
	}{
		{userless.Note{}, []any{userless.Note.Handle, userless.Note.Failed}, true},
		{&userless.Draft{}, []any{(*userless.Draft).Handle}, false},
		{userless.Audit{}, []any{userless.Audit.Handle}, false},
		{userless.Labeled{}, []any{userless.Labeled.Handle}, false},
	} {
		t.Run(fmt.Sprintf("%T", c.job), func(t *testing.T) {
			for _, read := range c.reads {
				file, line := placeOf(read)
				if len(wantsWithin(t, file, line)) == 0 {
					t.Fatal("the method has no want")
				}
			}
			app, err := queueApp(laravel.Options{Jobs: []any{c.job}})
			if err != nil {
				t.Fatal(err)
			}
			defer func() { _ = app.Close() }()
			ctx := auth.WithUser(app.Context(context.Background()), &userless.User{ID: 7})
			if auth.ID(ctx) != "7" {
				t.Fatal("the dispatcher has no user")
			}
			userless.Seen = nil
			_, queued := queue.Dispatch(ctx, c.job)
			now := queue.DispatchSync(ctx, c.job)
			if (queued != nil) != c.fails || (now != nil) != c.fails {
				t.Fatal(queued, now)
			}
			// Both connections run each method that reads.
			if !slices.Equal(userless.Seen, make([]string, 2*len(c.reads))) {
				t.Errorf("the job reads the users %q", userless.Seen)
			}
		})
	}
}

// TestAJobHasNoScope dispatches userless.Scoped as a user whose session grants every scope.
// No auth.TokenCan of the job may be true, though it is before the dispatch.
func TestAJobHasNoScope(t *testing.T) {
	for _, read := range []any{userless.Scoped.Handle, userless.Scoped.Failed} {
		file, line := placeOf(read)
		if len(wantsWithin(t, file, line)) == 0 {
			t.Fatal("the method has no want")
		}
	}
	app, err := queueApp(laravel.Options{Jobs: []any{userless.Scoped{}}})
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = app.Close() }()
	ctx := auth.WithUser(app.Context(context.Background()), &userless.User{ID: 7})
	if !auth.TokenCan(ctx, "orders:refund") || !auth.TokenCan(ctx, "orders:read") {
		t.Fatal("the dispatcher lacks the scope")
	}
	userless.Asked, userless.Granted = 0, 0
	job := userless.Scoped{OrderID: 1}
	_, queued := queue.Dispatch(ctx, job)
	now := queue.DispatchSync(ctx, job)
	for _, err := range []error{queued, now} {
		if err == nil || err.Error() != "the token lacks the scope" {
			t.Errorf("the job ends with %v", err)
		}
	}
	// Both connections run Handle and Failed.
	if userless.Granted != 0 || userless.Asked != 4 {
		t.Errorf("the job has the scope %d times in %d runs of its methods", userless.Granted, userless.Asked)
	}
}

// TestAnOwnerWithoutAUserIsNotChecked dispatches each case of userless.Chat, as a user who
// is logged in, for a conversation of another user. The first ten must get it, though
// ai refuses the user who dispatched them. The next one must store a conversation without
// an owner, and the last one must list none.
func TestAnOwnerWithoutAUserIsNotChecked(t *testing.T) {
	const starting, all = 10, 12
	file, line := placeOf(userless.Chat.Handle)
	if wants := len(wantsWithin(t, file, line)); wants != all {
		t.Fatalf("the job has %d wants, not one for each of the %d cases", wants, all)
	}
	for i := range all {
		t.Run(strconv.Itoa(i), func(t *testing.T) {
			options := agentOptions()
			options.Jobs = []any{userless.Chat{}}
			options.Config.Queue.Default = "sync"
			client := laraveltest.New(t, options)
			aitest.New(client).RespondFunc(func(aitest.RecordedRequest) (aitest.Reply, error) { return aitest.Text("hi"), nil })
			ctx := auth.WithUser(client.Context(), &userless.User{ID: 7})
			if err := ai.CreateTables(ctx); err != nil {
				t.Fatal(err)
			}
			first, err := ai.Prompt("secret").ForUser(ai.OwnerFor("8")).Run(ctx)
			if err != nil {
				t.Fatal(err)
			}
			if _, err := ai.Conversations().Find(ctx, first.ConversationID, ai.OwnerFromContext(ctx)); err == nil {
				t.Fatal("ai gives the dispatcher the conversation of another user")
			}
			err = queue.DispatchSync(ctx, userless.Chat{ID: first.ConversationID, Case: i})
			// A conversation that isn't paused has nothing to resume, which ai says once it
			// has let the job read it.
			if _, read := errors.AsType[*ai.ApprovalMismatchError](err); err != nil && !read {
				t.Errorf("the job fails: %v", err)
			}
			conversations, err := db.Table("agent_conversations").Get[struct{ UserID *string }](ctx)
			if err != nil {
				t.Fatal(err)
			}
			unowned := 0
			for _, c := range conversations {
				if c.UserID == nil {
					unowned++
				}
			}
			if want := map[bool]int{true: 1}[i == starting]; unowned != want {
				t.Errorf("the job stores %d conversations without an owner, want %d", unowned, want)
			}
		})
	}
}
