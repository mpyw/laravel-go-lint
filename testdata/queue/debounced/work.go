package debounced

import (
	"context"
	"log/slog"
	"strings"
	"time"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/queue"
)

// The jobs below have a field for one record each, and differ in what their Handle does
// with it.

// Tally counts other records to write its own.
type Tally struct{ PostID int64 }

func (j Tally) Handle(ctx context.Context) error {
	post, err := model.Query[Post]().WhereEq("id", (j.PostID)).First(ctx)
	if err != nil {
		return err
	}
	same, err := model.Query[Post]().Where("title", "=", post.Title).Count(ctx)
	if err != nil {
		return err
	}
	post.Title = strings.TrimSpace(post.Title)
	post.Runs = min(int64(same), 1)

	return model.Save(ctx, &post)
}

func (Tally) JobOptions() queue.Options {
	return queue.Options{DebounceFor: time.Minute} // want `a dispatch of Tally replaces the waiting one of any other PostID, since Tally has no DebounceID: declare DebounceID\(\) string on Tally, and return the PostID as text`
}

// Stamp writes the record without a load.
type Stamp struct{ PostID int64 }

func (j Stamp) Handle(ctx context.Context) error {
	_, err := model.Query[Post]().WhereEq("id", j.PostID).Update(ctx, db.Values{"title": date.Now(ctx).String(), "runs": 1})

	return err
}

func (Stamp) JobOptions() queue.Options {
	return queue.Options{DebounceFor: time.Minute} // want `a dispatch of Stamp replaces the waiting one of any other PostID, since Stamp has no DebounceID: declare DebounceID\(\) string on Stamp, and return the PostID as text`
}

// Retitle writes the record with the values of another table.
type Retitle struct{ PostID int64 }

func (j Retitle) Handle(ctx context.Context) error {
	_, err := model.Query[Post]().WhereEq("id", j.PostID).UpdateFrom(ctx, "posts as p", paired, db.Values{"title": date.Now(ctx).String(), "runs": 1})

	return err
}

func (Retitle) JobOptions() queue.Options {
	return queue.Options{DebounceFor: time.Minute} // want `a dispatch of Retitle replaces the waiting one of any other PostID, since Retitle has no DebounceID: declare DebounceID\(\) string on Retitle, and return the PostID as text`
}

func paired(q *db.Query) *db.Query { return q.WhereColumn("p.id", "=", "posts.id") }

// RebuildSitemap and the next rebuild everything, and the post is only the cause. One
// wait for all is right.
type RebuildSitemap struct{ PostID int64 }

func (j RebuildSitemap) Handle(ctx context.Context) error {
	slog.InfoContext(ctx, "rebuilding all", "because of", j.PostID)

	return rebuildAll(ctx)
}

func (RebuildSitemap) JobOptions() queue.Options {
	return queue.Options{DebounceFor: time.Minute}
}

func rebuildAll(ctx context.Context, _ ...any) error {
	_, err := model.Query[Post]().Increment(ctx, "runs", 1)

	return err
}

// RebuildAfter loads the cause, to log it.
type RebuildAfter struct{ PostID int64 }

func (j RebuildAfter) Handle(ctx context.Context) error {
	post, err := model.Find[Post](ctx, j.PostID)
	if err != nil {
		return err
	}
	slog.InfoContext(ctx, "rebuilding all", "because of", post.Title)

	return rebuildAll(ctx)
}

func (RebuildAfter) JobOptions() queue.Options {
	return queue.Options{DebounceFor: time.Minute}
}

// RebuildFor writes the cause too, and gives it to a function that rebuilds everything.
type RebuildFor struct{ PostID int64 }

func (j RebuildFor) Handle(ctx context.Context) error {
	post, err := model.Find[Post](ctx, j.PostID)
	if err != nil {
		return err
	}
	if err := rebuildAll(ctx, post); err != nil {
		return err
	}

	return model.Update(ctx, &post, db.Values{"title": "done"})
}

func (RebuildFor) JobOptions() queue.Options {
	return queue.Options{DebounceFor: time.Minute}
}

// RebuildEach loads many rows, which may be the work.
type RebuildEach struct{ PostID int64 }

func (j RebuildEach) Handle(ctx context.Context) error {
	post, err := model.Find[Post](ctx, j.PostID)
	if err != nil {
		return err
	}
	posts, err := model.Query[Post]().Get(ctx)
	if err != nil {
		return err
	}
	runs := int64(0)
	for _, other := range posts {
		runs += other.Runs
	}

	return model.Update(ctx, &post, db.Values{"runs": runs})
}

func (RebuildEach) JobOptions() queue.Options {
	return queue.Options{DebounceFor: time.Minute}
}

// RebuildInside rebuilds everything for a value of the write.
type RebuildInside struct{ PostID int64 }

func (j RebuildInside) Handle(ctx context.Context) error {
	post, err := model.Find[Post](ctx, j.PostID)
	if err != nil {
		return err
	}
	return model.Update(ctx, &post, db.Values{"title": rebuilt(ctx)})
}

func (RebuildInside) JobOptions() queue.Options {
	return queue.Options{DebounceFor: time.Minute}
}

func rebuilt(ctx context.Context) string { return "done" }

// RebuildLater has a function of its own.
type RebuildLater struct{ PostID int64 }

func (j RebuildLater) Handle(ctx context.Context) error {
	post, err := model.Find[Post](ctx, j.PostID)
	if err != nil {
		return err
	}
	later := func() { post.Title = "done" }
	later()

	return model.Save(ctx, &post)
}

func (RebuildLater) JobOptions() queue.Options {
	return queue.Options{DebounceFor: time.Minute}
}

// LogOnly and the next write nothing.
type LogOnly struct{ PostID int64 }

func (j LogOnly) Handle(ctx context.Context) error {
	slog.InfoContext(ctx, "changed", "post", j.PostID)

	return nil
}

func (LogOnly) JobOptions() queue.Options {
	return queue.Options{DebounceFor: time.Minute}
}

type LogModel struct {
	Post *Post `queue:"model"`
}

func (j LogModel) Handle(ctx context.Context) error {
	slog.InfoContext(ctx, "changed", "post", j.Post.Title)

	return nil
}

func (LogModel) JobOptions() queue.Options {
	return queue.Options{DebounceFor: time.Minute}
}

type LoadOnly struct{ PostID int64 }

func (j LoadOnly) Handle(ctx context.Context) error {
	_, err := model.Find[Post](ctx, j.PostID)

	return err
}

func (LoadOnly) JobOptions() queue.Options {
	return queue.Options{DebounceFor: time.Minute}
}

type Unread struct{ PostID int64 }

func (Unread) Handle(ctx context.Context) error {
	return rebuildAll(ctx)
}

func (Unread) JobOptions() queue.Options {
	return queue.Options{DebounceFor: time.Minute}
}

// First and the next write another record than that of the field.
type First struct{ PostID int64 }

func (j First) Handle(ctx context.Context) error {
	slog.InfoContext(ctx, "changed", "post", j.PostID)
	first := Post{ID: 1}

	return model.Increment(ctx, &first, "runs", 1)
}

func (First) JobOptions() queue.Options {
	return queue.Options{DebounceFor: time.Minute}
}

type Titled struct{ PostID int64 }

func (j Titled) Handle(ctx context.Context) error {
	_, err := model.Query[Post]().WhereEq("runs", j.PostID).Update(ctx, db.Values{"title": "done"})

	return err
}

func (Titled) JobOptions() queue.Options {
	return queue.Options{DebounceFor: time.Minute}
}

// Others has more in its query than the analyzer reads.
type Others struct{ PostID int64 }

func (j Others) Handle(ctx context.Context) error {
	_, err := model.Query[Post]().Where("runs", ">", 0).WhereEq("id", j.PostID).Update(ctx, db.Values{"title": "done"})

	return err
}

func (Others) JobOptions() queue.Options {
	return queue.Options{DebounceFor: time.Minute}
}

type Kept struct{ PostID int64 }

func (j Kept) Handle(ctx context.Context) error {
	query := model.Query[Post]()
	_, err := query.WhereEq("id", j.PostID).Update(ctx, db.Values{"title": "done"})

	return err
}

func (Kept) JobOptions() queue.Options {
	return queue.Options{DebounceFor: time.Minute}
}

// Replaced and the next change what they write.
type Replaced struct{ PostID int64 }

func (j Replaced) Handle(ctx context.Context) error {
	post, err := model.Find[Post](ctx, j.PostID)
	if err != nil {
		return err
	}
	post = Post{ID: 1}

	return model.Save(ctx, &post)
}

func (Replaced) JobOptions() queue.Options {
	return queue.Options{DebounceFor: time.Minute}
}

type Moved struct{ PostID int64 }

func (j Moved) Handle(ctx context.Context) error {
	j.PostID = 1
	_, err := model.Query[Post]().WhereEq("id", j.PostID).Increment(ctx, "runs", 1)

	return err
}

func (Moved) JobOptions() queue.Options {
	return queue.Options{DebounceFor: time.Minute}
}

type Swapped struct{ PostID int64 }

func (j Swapped) Handle(ctx context.Context) error {
	j = Swapped{PostID: 1}
	_, err := model.Query[Post]().WhereEq("id", j.PostID).Increment(ctx, "runs", 1)

	return err
}

func (Swapped) JobOptions() queue.Options {
	return queue.Options{DebounceFor: time.Minute}
}

type Pointed struct{ PostID int64 }

func (j Pointed) Handle(ctx context.Context) error {
	post, err := model.Find[Post](ctx, j.PostID)
	if err != nil {
		return err
	}
	other := &post
	*other = Post{ID: 1}

	return model.Save(ctx, &post)
}

func (Pointed) JobOptions() queue.Options {
	return queue.Options{DebounceFor: time.Minute}
}

type PointedID struct{ PostID int64 }

func (j PointedID) Handle(ctx context.Context) error {
	id := &j.PostID
	*id = 1
	_, err := model.Query[Post]().WhereEq("id", j.PostID).Increment(ctx, "runs", 1)

	return err
}

func (PointedID) JobOptions() queue.Options {
	return queue.Options{DebounceFor: time.Minute}
}

type Emptied struct {
	Post *Post `queue:"model"`
}

func (j Emptied) Handle(ctx context.Context) error {
	*j.Post = Post{ID: 1}

	return model.Save(ctx, j.Post)
}

func (Emptied) JobOptions() queue.Options {
	return queue.Options{DebounceFor: time.Minute}
}

// Given calls a function in a variable.
type Given struct{ PostID int64 }

func (j Given) Handle(ctx context.Context) error {
	save := model.Save[Post]
	post := Post{ID: j.PostID}

	return save(ctx, &post)
}

func (Given) JobOptions() queue.Options {
	return queue.Options{DebounceFor: time.Minute}
}
