// Package debounced holds the cases of the debounced jobs that queuejob checks. The
// oracle dispatches each job of Cases for two records, and only the second may run
// when it has a want.
package debounced

import (
	"context"
	"fmt"
	"log/slog"
	"strconv"
	"time"

	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/queue"
)

// Post is a record. Each job adds to the Runs of the ones that it has run for.
type Post struct {
	ID    int64
	Title string
	Runs  int64
}

// Reindex loads its record and writes it.
type Reindex struct{ PostID int64 }

func (j Reindex) Handle(ctx context.Context) error {
	post, err := model.Find[Post](ctx, j.PostID)
	if err != nil {
		return fmt.Errorf("post %d: %w", j.PostID, err)
	}
	slog.InfoContext(ctx, "reindexing", "post", post.ID)

	return model.Update(ctx, &post, db.Values{"runs": post.Runs + 1})
}

func (Reindex) JobOptions() queue.Options {
	return queue.Options{DebounceFor: 30 * time.Second} // want `a dispatch of Reindex removes the one that still waits, also one for another PostID, since Reindex has no DebounceID: declare DebounceID\(\) string on Reindex that returns the PostID as text`
}

type Refresh struct {
	ID   string
	note string
	Skip string `json:"-"`
}

func (j *Refresh) Handle(ctx context.Context) error {
	_, err := model.Query[Post]().WhereEq("id", j.ID).Increment(ctx, "runs", 1)

	return err
}

// Note reads what JSON leaves out.
func (j *Refresh) Note() string { return j.note + j.Skip }

func (*Refresh) JobOptions() queue.Options {
	return queue.Options{Queue: "low", DebounceFor: time.Minute, MaxWait: time.Hour} // want `a dispatch of Refresh removes the one that still waits, also one for another ID, since Refresh has no DebounceID: declare DebounceID\(\) string on Refresh that returns the ID as text`
}

type Publish struct {
	Post *Post `queue:"model"`
}

func (j Publish) Handle(ctx context.Context) error { return model.Increment(ctx, j.Post, "runs", 1) }

func (Publish) JobOptions() queue.Options {
	return queue.Options{DebounceFor: time.Minute} // want `a dispatch of Publish removes the one that still waits, also one for another Post, since Publish has no DebounceID: declare DebounceID\(\) string on Publish that returns the ID of Post`
}

// Greet is about the user, whose model it holds.
type Greet struct {
	User *Post `queue:"model"`
}

func (j Greet) Handle(ctx context.Context) error { return model.Increment(ctx, j.User, "runs", 1) }

func (Greet) JobOptions() queue.Options {
	return queue.Options{DebounceFor: time.Minute} // want `a dispatch of Greet removes the one that still waits, also one for another User, since Greet has no DebounceID: declare DebounceID\(\) string on Greet that returns the ID of User`
}

// Render's field has the text of a version in a longer word.
type Render struct{ RunwayID int64 }

func (j Render) Handle(ctx context.Context) error {
	_, err := model.Query[Post]().WhereEq("id", j.RunwayID).Increment(ctx, "runs", 1)

	return err
}

func (Render) JobOptions() queue.Options {
	return queue.Options{DebounceFor: time.Minute} // want `a dispatch of Render removes the one that still waits, also one for another RunwayID, since Render has no DebounceID: declare DebounceID\(\) string on Render that returns the RunwayID as text`
}

// Summarize has a DebounceID, so each post has its own wait.
type Summarize struct{ PostID int64 }

func (j Summarize) Handle(ctx context.Context) error {
	_, err := model.Query[Post]().WhereEq("id", j.PostID).Increment(ctx, "runs", 1)

	return err
}

func (Summarize) JobOptions() queue.Options {
	return queue.Options{DebounceFor: time.Minute}
}

func (j Summarize) DebounceID() string { return strconv.FormatInt(j.PostID, 10) }

// Rebuild runs once for all, whoever asked.
type Rebuild struct {
	Kind          string
	RequestedByID int64
}

func (j Rebuild) Handle(ctx context.Context) error {
	_, err := model.Query[Post]().WhereEq("id", j.RequestedByID).Increment(ctx, "runs", 1)

	return err
}

func (Rebuild) JobOptions() queue.Options {
	return queue.Options{DebounceFor: time.Minute}
}

// Export is about a post and a format.
type Export struct {
	PostID int64
	Format string
}

func (j Export) Handle(ctx context.Context) error {
	_, err := model.Query[Post]().WhereEq("id", j.PostID).Increment(ctx, "runs", 1)

	return err
}

func (Export) JobOptions() queue.Options {
	return queue.Options{DebounceFor: time.Minute}
}

// RebuildBy and the next are about who asked, and nothing else.
type RebuildBy struct{ RequestedByID int64 }

func (j RebuildBy) Handle(ctx context.Context) error {
	_, err := model.Query[Post]().WhereEq("id", j.RequestedByID).Increment(ctx, "runs", 1)

	return err
}

func (RebuildBy) JobOptions() queue.Options {
	return queue.Options{DebounceFor: time.Minute}
}

type RebuildForActor struct{ ActorID int64 }

func (j RebuildForActor) Handle(ctx context.Context) error {
	_, err := model.Query[Post]().WhereEq("id", j.ActorID).Increment(ctx, "runs", 1)

	return err
}

func (RebuildForActor) JobOptions() queue.Options {
	return queue.Options{DebounceFor: time.Minute}
}

type RebuildForUser struct {
	By *Post `queue:"model"`
}

func (j RebuildForUser) Handle(ctx context.Context) error {
	return model.Increment(ctx, j.By, "runs", 1)
}

func (RebuildForUser) JobOptions() queue.Options {
	return queue.Options{DebounceFor: time.Minute}
}

// Deploy and the next are of the latest dispatch, or for whoever asked, so that one
// wait for all is right.
type Deploy struct{ BuildID int64 }

func (j Deploy) Handle(ctx context.Context) error {
	_, err := model.Query[Post]().WhereEq("id", j.BuildID).Increment(ctx, "runs", 1)

	return err
}

func (Deploy) JobOptions() queue.Options {
	return queue.Options{DebounceFor: time.Minute}
}

type WarmCache struct{ TraceID string }

func (j WarmCache) Handle(ctx context.Context) error {
	_, err := model.Query[Post]().WhereEq("id", j.TraceID).Increment(ctx, "runs", 1)

	return err
}

func (WarmCache) JobOptions() queue.Options {
	return queue.Options{DebounceFor: time.Minute}
}

type WarmPages struct{ HTTPRequestID string }

func (j WarmPages) Handle(ctx context.Context) error {
	_, err := model.Query[Post]().WhereEq("id", j.HTTPRequestID).Increment(ctx, "runs", 1)

	return err
}

func (WarmPages) JobOptions() queue.Options {
	return queue.Options{DebounceFor: time.Minute}
}

type RebuildFeed struct{ UserID int64 }

func (j RebuildFeed) Handle(ctx context.Context) error {
	_, err := model.Query[Post]().WhereEq("id", j.UserID).Increment(ctx, "runs", 1)

	return err
}

func (RebuildFeed) JobOptions() queue.Options {
	return queue.Options{DebounceFor: time.Minute}
}

type DeployBuild struct {
	Build *Post `queue:"model"`
}

func (j DeployBuild) Handle(ctx context.Context) error {
	return model.Increment(ctx, j.Build, "runs", 1)
}

func (DeployBuild) JobOptions() queue.Options {
	return queue.Options{DebounceFor: time.Minute}
}

// Purge is about no record.
type Purge struct{ Tag string }

func (j Purge) Handle(ctx context.Context) error {
	_, err := model.Query[Post]().WhereEq("id", j.Tag).Increment(ctx, "runs", 1)

	return err
}

func (Purge) JobOptions() queue.Options {
	return queue.Options{DebounceFor: time.Minute}
}

// Ping has nothing to tell one dispatch from another.
type Ping struct{}

func (Ping) Handle(context.Context) error { return nil }

func (Ping) JobOptions() queue.Options {
	return queue.Options{DebounceFor: time.Minute}
}

// Index doesn't wait, or waits for a time that isn't known.
type Index struct{ PostID int64 }

func (j Index) Handle(ctx context.Context) error {
	_, err := model.Query[Post]().WhereEq("id", j.PostID).Increment(ctx, "runs", 1)

	return err
}

// window may be zero.
var window = time.Minute

func (j Index) JobOptions() queue.Options {
	if j.PostID > 0 {
		return queue.Options{DebounceFor: 0, Tries: 2}
	}
	if j.PostID < 0 {
		return queue.Options{DebounceFor: window}
	}

	return options(queue.Options{Tries: 2})
}

func options(o queue.Options) queue.Options { return o }

// Count is about no one type that has a name of its own.
type Count int

func (Count) Handle(context.Context) error { return nil }

func (Count) JobOptions() queue.Options {
	return queue.Options{DebounceFor: time.Minute}
}

// Base is embedded in Tagged, which has a DebounceID.
type Base struct{ PostID int64 }

func (j Base) Handle(ctx context.Context) error {
	_, err := model.Query[Post]().WhereEq("id", j.PostID).Increment(ctx, "runs", 1)

	return err
}

func (Base) JobOptions() queue.Options {
	return queue.Options{DebounceFor: time.Minute}
}

type Tagged struct{ *Base }

func (t Tagged) DebounceID() string { return strconv.FormatInt(t.PostID, 10) }

// trace is what a job may carry beside its record.
type trace struct{ Note string }

// Wrapped embeds a struct, whose fields it stores too.
type Wrapped struct {
	trace
	PostID int64
}

func (j Wrapped) Handle(ctx context.Context) error {
	_, err := model.Query[Post]().WhereEq("id", j.PostID).Increment(ctx, "runs", 1)

	return err
}

func (Wrapped) JobOptions() queue.Options {
	return queue.Options{DebounceFor: time.Minute}
}

// Settings isn't a job.
type Settings struct{ TeamID int64 }

func (Settings) JobOptions() queue.Options {
	return queue.Options{DebounceFor: time.Minute}
}

// Sync changes the options that JobOptions gives.
type Sync struct{ TeamID int64 }

func (j Sync) Handle(ctx context.Context) error {
	_, err := model.Query[Post]().WhereEq("id", j.TeamID).Increment(ctx, "runs", 1)

	return err
}

func (Sync) JobOptions() queue.Options {
	return queue.Options{DebounceFor: time.Minute}
}

// Quiet drops the wait that JobOptions gives.
func (j Sync) Quiet() queue.Options {
	o := j.JobOptions()
	o.DebounceFor = 0

	return o
}

var (
	_ = Count(0)
	_ = Rebuild{}
)
