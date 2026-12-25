// Package paged holds loops over Chunk that write what their queries match.
package paged

import (
	"context"
	"errors"
	"time"

	"go.laravel.com/db"
	"go.laravel.com/model"
)

type post struct {
	ID       int64
	Status   string
	Notified bool
	SeenAt   *time.Time
	Votes    int64
}

func (post) TableName() string { return "paged_posts" }

// hooked has an Updating hook, which may change what an update writes.
type hooked struct {
	ID       int64
	Notified bool
}

func (hooked) TableName() string { return "paged_posts" }

func (*hooked) Updating(_ context.Context, values db.Values) error {
	delete(values, "notified")

	return nil
}

type row struct{ ID int64 }

const pending = "pending"

func pages() *model.Builder[post] { return model.Query[post]() }

// A Case runs a loop, and names what it leaves undone.
type Case struct {
	Run func(context.Context) error
	// Left counts the rows that the loop was to change.
	Left string
}

const (
	unnotified = "select count(*) from paged_posts where notified = 0"
	remaining  = "select count(*) from paged_posts"
	waiting    = "select count(*) from paged_posts where status = 'pending'"
	unseen     = "select count(*) from paged_posts where seen_at is null"
	seen       = "select count(*) from paged_posts where seen_at is not null"
)

// Cases skip rows.
var Cases = []Case{
	{Left: unnotified, Run: func(ctx context.Context) error {
		for posts, err := range model.Query[post]().WhereEq("notified", false).Chunk(ctx, 2) {
			if err != nil {
				return err
			}
			for i := range posts {
				if err := model.Update(ctx, &posts[i], db.Values{"notified": true}); err != nil { // want `the next page of Chunk skips rows, since this write takes a row out of what the query matches, and Chunk pages with an offset: range over ChunkByID instead`
					return err
				}
			}
		}

		return nil
	}},
	{Left: waiting, Run: func(ctx context.Context) error {
		for posts, err := range model.Query[post]().Where("status", "=", pending).Chunk(ctx, 2) {
			if err != nil {
				return err
			}
			for i := range posts {
				if err := model.Update(ctx, &posts[i], db.Values{"status": "done"}); err != nil { // want `the next page of Chunk skips rows, since this write takes a row out of what the query matches, and Chunk pages with an offset: range over ChunkByID instead`
					return err
				}
			}
		}

		return nil
	}},
	{Left: unseen, Run: func(ctx context.Context) error {
		for posts, err := range model.Query[post]().WhereNull("seen_at").Chunk(ctx, 2) {
			if err != nil {
				return err
			}
			for i := range posts {
				if err := model.Update(ctx, &posts[i], db.Values{"seen_at": time.Now()}); err != nil { // want `the next page of Chunk skips rows, since this write takes a row out of what the query matches, and Chunk pages with an offset: range over ChunkByID instead`
					return err
				}
			}
		}

		return nil
	}},
	{Left: seen, Run: func(ctx context.Context) error {
		for posts, err := range model.Query[post]().WhereNotNull("seen_at").Chunk(ctx, 2) {
			if err != nil {
				return err
			}
			for i := range posts {
				if err := model.Update(ctx, &posts[i], db.Values{"seen_at": nil}); err != nil { // want `the next page of Chunk skips rows, since this write takes a row out of what the query matches, and Chunk pages with an offset: range over ChunkByID instead`
					return err
				}
			}
		}

		return nil
	}},
	{Left: remaining, Run: func(ctx context.Context) error {
		for posts, err := range model.Query[post]().OrderBy("id").Chunk(ctx, 2) {
			if err != nil {
				return err
			}
			for i := range posts {
				if err := model.Delete(ctx, &posts[i]); err != nil { // want `the next page of Chunk skips rows, since this write takes a row out of what the query matches, and Chunk pages with an offset: range over ChunkByID instead`
					return err
				}
			}
		}

		return nil
	}},
	{Left: remaining, Run: func(ctx context.Context) error {
		for posts, err := range model.Query[post]().Chunk(ctx, 2) {
			if err != nil {
				return err
			}
			for _, p := range posts {
				if err := model.Delete(ctx, &p); err != nil { // want `the next page of Chunk skips rows, since this write takes a row out of what the query matches, and Chunk pages with an offset: range over ChunkByID instead`
					return err
				}
			}
		}

		return nil
	}},
	{Left: remaining, Run: func(ctx context.Context) error {
		for posts, err := range model.Query[post]().WhereGt("votes", -1).OrderByDesc("votes").Chunk(ctx, 2) {
			if err != nil {
				return err
			}
			for i := range posts {
				if err := model.Delete(ctx, &posts[i]); err != nil { // want `the next page of Chunk skips rows, since this write takes a row out of what the query matches, and Chunk pages with an offset$`
					return err
				}
			}
		}

		return nil
	}},
	{Left: remaining, Run: func(ctx context.Context) error {
		for posts, err := range model.Query[post]().Latest("id").Chunk(ctx, 2) {
			if err != nil {
				return err
			}
			for i := range posts {
				if err := model.Delete(ctx, &posts[i]); err != nil { // want `the next page of Chunk skips rows, since this write takes a row out of what the query matches, and Chunk pages with an offset$`
					return err
				}
			}
		}

		return nil
	}},
	{Left: remaining, Run: func(ctx context.Context) error {
		for posts, err := range model.Query[post]().OrderBy("status").Chunk(ctx, 2) {
			if err != nil {
				return err
			}
			for i := range posts {
				if err := model.Delete(ctx, &posts[i]); err != nil { // want `the next page of Chunk skips rows, since this write takes a row out of what the query matches, and Chunk pages with an offset$`
					return err
				}
			}
		}

		return nil
	}},
	{Left: unnotified, Run: func(ctx context.Context) error {
		for posts, err := range model.Query[post]().WhereEq("notified", false).Chunk(ctx, 2) {
			if err != nil {
				return err
			}
			for _, p := range posts {
				if _, err := model.Query[post]().WhereEq("id", p.ID).Update(ctx, db.Values{"notified": true}); err != nil { // want `the next page of Chunk skips rows, since this write takes a row out of what the query matches, and Chunk pages with an offset: range over ChunkByID instead`
					return err
				}
			}
		}

		return nil
	}},
	{Left: unnotified, Run: func(ctx context.Context) error {
		for posts, err := range model.Query[post]().WhereEq("notified", false).Chunk(ctx, 2) {
			if err != nil {
				return err
			}
			for _, p := range posts {
				if p.Votes >= 0 {
					if _, err := model.Query[post]().Where("id", "=", p.ID).Delete(ctx); err != nil { // want `the next page of Chunk skips rows, since this write takes a row out of what the query matches, and Chunk pages with an offset: range over ChunkByID instead`
						return err
					}
				}
			}
		}

		return nil
	}},
	{Left: unnotified, Run: func(ctx context.Context) error {
		for posts, err := range db.Table("paged_posts").WhereEq("notified", false).OrderBy("id").Chunk[row](ctx, 2) {
			if err != nil {
				return err
			}
			for _, p := range posts {
				if _, err := db.Table("paged_posts").WhereEq("id", p.ID).Update(ctx, db.Values{"notified": true}); err != nil { // want `the next page of Chunk skips rows, since this write takes a row out of what the query matches, and Chunk pages with an offset: range over ChunkByID instead`
					return err
				}
			}
		}

		return nil
	}},
	{Left: unnotified, Run: func(ctx context.Context) error {
		query := model.Query[post]().WhereEq("notified", false)
		for posts, err := range query.Chunk(ctx, 2) {
			if err != nil {
				return err
			}
			for i := range posts {
				if err := model.Update(ctx, &posts[i], db.Values{"notified": true}); err != nil { // want `the next page of Chunk skips rows, since this write takes a row out of what the query matches, and Chunk pages with an offset: range over ChunkByID instead`
					return err
				}
			}
		}

		return nil
	}},
	{Left: unseen, Run: func(ctx context.Context) error {
		now := time.Now()
		for posts, err := range model.Query[post]().WhereNull("seen_at").Chunk(ctx, 2) {
			if err != nil {
				return err
			}
			for i := range posts {
				if err := model.Update(ctx, &posts[i], db.Values{"seen_at": &now}); err != nil { // want `the next page of Chunk skips rows, since this write takes a row out of what the query matches, and Chunk pages with an offset: range over ChunkByID instead`
					return err
				}
			}
		}

		return nil
	}},
}

// Right are right, or read what the check doesn't.
var Right = []Case{
	{Left: "", Run: func(ctx context.Context) error {
		for posts, err := range model.Query[post]().WhereEq("notified", false).Chunk(ctx, 2) {
			if err != nil {
				return err
			}
			for i := range posts {
				if err := model.Update(ctx, &posts[i], db.Values{"votes": 1}); err != nil {
					return err
				}
			}
		}

		return nil
	}},
	{Left: "", Run: func(ctx context.Context) error {
		for posts, err := range model.Query[post]().WhereEq("status", "Pending ").Chunk(ctx, 2) {
			if err != nil {
				return err
			}
			for i := range posts {
				if err := model.Update(ctx, &posts[i], db.Values{"status": "pending"}); err != nil {
					return err
				}
			}
		}

		return nil
	}},
	{Left: "", Run: func(ctx context.Context) error {
		for posts, err := range model.Query[post]().WhereEq("votes", 1).Chunk(ctx, 2) {
			if err != nil {
				return err
			}
			for i := range posts {
				if err := model.Update(ctx, &posts[i], db.Values{"votes": 1.0}); err != nil {
					return err
				}
			}
		}

		return nil
	}},
	{Left: "", Run: func(ctx context.Context) error {
		for posts, err := range model.Query[post]().WhereNotNull("seen_at").Chunk(ctx, 2) {
			if err != nil {
				return err
			}
			for i := range posts {
				if err := model.Update(ctx, &posts[i], db.Values{"seen_at": time.Now()}); err != nil {
					return err
				}
			}
		}

		return nil
	}},
	{Left: "", Run: func(ctx context.Context) error {
		for posts, err := range model.Query[post]().WhereNull("seen_at").Chunk(ctx, 2) {
			if err != nil {
				return err
			}
			for i := range posts {
				if err := model.Update(ctx, &posts[i], db.Values{"seen_at": nil}); err != nil {
					return err
				}
			}
		}

		return nil
	}},
	{Left: "", Run: func(ctx context.Context) error {
		for posts, err := range model.Query[post]().WhereEq("notified", false).Chunk(ctx, 2) {
			if err != nil {
				return err
			}
			for _, p := range posts {
				if _, err := db.Table("others").WhereEq("id", p.ID).Delete(ctx); err != nil {
					return err
				}
			}
		}

		return nil
	}},
	{Left: "", Run: func(ctx context.Context) error {
		for posts, err := range model.Query[post]().WhereEq("notified", false).Chunk(ctx, 2) {
			if err != nil {
				return err
			}
			for _, p := range posts {
				if _, err := model.Query[post]().WhereEq("id", p.Votes).Delete(ctx); err != nil {
					return err
				}
			}
		}

		return nil
	}},
	{Left: "", Run: func(ctx context.Context) error {
		for posts, err := range model.Query[post]().WhereEq("notified", false).Chunk(ctx, 2) {
			if err != nil {
				return err
			}
			for _, p := range posts {
				if _, err := model.Query[post]().WhereEq("votes", p.ID).Delete(ctx); err != nil {
					return err
				}
			}
		}

		return nil
	}},
	{Left: "", Run: func(ctx context.Context) error {
		for posts, err := range model.Query[post]().WhereEq("notified", false).Chunk(ctx, 2) {
			if err != nil {
				return err
			}
			for _, p := range posts {
				if _, err := model.Query[post]().WhereEq("id", p.ID).WhereEq("votes", 1).Delete(ctx); err != nil {
					return err
				}
			}
		}

		return nil
	}},
	{Left: "", Run: func(ctx context.Context) error {
		for posts, err := range model.Query[post]().WhereEq("notified", false).Chunk(ctx, 2) {
			if err != nil {
				return err
			}
			for range posts {
				if _, err := model.Query[post]().WhereEq("id", 1).Delete(ctx); err != nil {
					return err
				}
			}
		}

		return nil
	}},
	{Left: "", Run: func(ctx context.Context) error {
		for posts, err := range model.Query[post]().WhereEq("notified", false).Chunk(ctx, 2) {
			if err != nil {
				return err
			}
			other := post{ID: int64(len(posts)) + 100}
			if err := model.Delete(ctx, &other); err != nil {
				return err
			}
		}

		return nil
	}},
	{Left: "", Run: func(ctx context.Context) error {
		for posts, err := range model.Query[post]().WhereEq("notified", false).Chunk(ctx, 2) {
			if err != nil {
				return err
			}
			for _, p := range posts {
				p = post{ID: p.ID + 100}
				if err := model.Delete(ctx, &p); err != nil {
					return err
				}
			}
		}

		return nil
	}},
	{Left: "", Run: func(ctx context.Context) error {
		for posts, err := range model.Query[hooked]().WhereEq("notified", false).Chunk(ctx, 2) {
			if err != nil {
				return err
			}
			for i := range posts {
				if err := model.Update(ctx, &posts[i], db.Values{"notified": true}); err != nil {
					return err
				}
			}
		}

		return nil
	}},
	{Left: "", Run: func(ctx context.Context) error {
		for posts, err := range model.Query[post]().WhereEq("notified", false).OrWhereEq("votes", 1).Chunk(ctx, 2) {
			if err != nil {
				return err
			}
			for i := range posts {
				if err := model.Update(ctx, &posts[i], db.Values{"notified": true}); err != nil {
					return err
				}
			}
		}

		return nil
	}},
	{Left: "", Run: func(ctx context.Context) error {
		for posts, err := range model.Query[post]().WhereEq("notified", false).WhereRaw("votes > 0 or id > 0").Chunk(ctx, 2) {
			if err != nil {
				return err
			}
			for i := range posts {
				if err := model.Update(ctx, &posts[i], db.Values{"notified": true}); err != nil {
					return err
				}
			}
		}

		return nil
	}},
	{Left: "", Run: func(ctx context.Context) error {
		for posts, err := range model.Query[post]().WhereEq("status", pending).Chunk(ctx, 2) {
			if err != nil {
				return err
			}
			for i := range posts {
				if err := model.Update(ctx, &posts[i], db.Values{"status": posts[i].Status}); err != nil {
					return err
				}
			}
		}

		return nil
	}},
	{Left: "", Run: func(ctx context.Context) error {
		for posts, err := range model.Query[post]().WhereEq("notified", false).Limit(2).Chunk(ctx, 2) {
			if err != nil {
				return err
			}
			for i := range posts {
				if err := model.Update(ctx, &posts[i], db.Values{"notified": true}); err != nil {
					return err
				}
			}
		}

		return nil
	}},
	{Left: "", Run: func(ctx context.Context) error {
		for posts, err := range model.Query[post]().WhereEq("notified", false).When(true, func(q *model.Builder[post]) *model.Builder[post] { return q }).Chunk(ctx, 2) {
			if err != nil {
				return err
			}
			for i := range posts {
				if err := model.Update(ctx, &posts[i], db.Values{"notified": true}); err != nil {
					return err
				}
			}
		}

		return nil
	}},
	{Left: "", Run: func(ctx context.Context) error {
		for posts, err := range model.Query[post]().WhereEq("notified", false).Chunk(ctx, 2) {
			if err != nil {
				return err
			}
			for i := range posts {
				if err := model.Update(ctx, &posts[i], db.Values{"notified": true}); err != nil {
					return err
				}
			}
			break
		}

		return nil
	}},
	{Left: "", Run: func(ctx context.Context) error {
		for posts, err := range model.Query[post]().WhereEq("notified", false).Chunk(ctx, 2) {
			if err != nil {
				return err
			}
			for i := range posts {
				if err := model.Update(ctx, &posts[i], db.Values{"notified": true}); err != nil {
					return err
				}
			}
			return nil
		}

		return nil
	}},
	{Left: "", Run: func(ctx context.Context) error {
		for posts, err := range model.Query[post]().WhereEq("notified", false).Chunk(ctx, 2) {
			if err != nil {
				return err
			}
			posts = posts[:1]
			for i := range posts {
				if err := model.Update(ctx, &posts[i], db.Values{"notified": true}); err != nil {
					return err
				}
			}
		}

		return nil
	}},
	{Left: "", Run: func(ctx context.Context) error {
		for posts, err := range model.Query[post]().WhereEq("notified", false).Chunk(ctx, 2) {
			if err != nil {
				return err
			}
			later := func() error { return model.Delete(ctx, &posts[0]) }
			_ = later
			defer func() { _ = model.Delete(ctx, &posts[0]) }()
		}

		return nil
	}},
	{Left: unnotified, Run: func(ctx context.Context) error {
		for done := false; !done; {
			done = true
			for posts, err := range model.Query[post]().WhereEq("notified", false).Chunk(ctx, 2) {
				if err != nil {
					return err
				}
				done = false
				for i := range posts {
					if err := model.Update(ctx, &posts[i], db.Values{"notified": true}); err != nil {
						return err
					}
				}
			}
		}

		return nil
	}},
	{Left: unnotified, Run: func(ctx context.Context) error {
		for posts, err := range model.Query[post]().WhereEq("notified", false).ChunkByID(ctx, 2) {
			if err != nil {
				return err
			}
			for i := range posts {
				if err := model.Update(ctx, &posts[i], db.Values{"notified": true}); err != nil {
					return err
				}
			}
		}

		return nil
	}},
	{Left: "", Run: func(ctx context.Context) error {
		for posts, err := range db.Table("paged_posts").OrderBy("id").Chunk[row](ctx, 2) {
			if err != nil {
				return err
			}
			for _, p := range posts {
				if _, err := db.Table("others").WhereEq("id", p.ID).Delete(ctx); err != nil {
					return err
				}
			}
		}

		return nil
	}},
	{Left: "", Run: func(ctx context.Context) error {
		for posts, err := range model.Query[post]().Chunk(ctx, 2) {
			if err != nil {
				return err
			}
			other := row{ID: int64(len(posts)) + 100}
			if _, err := model.Query[post]().WhereEq("id", other.ID).Delete(ctx); err != nil {
				return err
			}
		}

		return nil
	}},
	{Left: "", Run: func(ctx context.Context) error {
		for posts, err := range model.Query[post]().WhereNull("seen_at").WhereGt("votes", 0).Where("votes", ">", 0).Chunk(ctx, 2) {
			if err != nil {
				return err
			}
			for i := range posts {
				if err := model.Update(ctx, &posts[i], db.Values{"votes": 2}); err != nil {
					return err
				}
			}
		}

		return nil
	}},
}

// Sets set a field first, which model.Update then may leave.
var Sets = []Case{
	{Left: "", Run: func(ctx context.Context) error {
		for posts, err := range model.Query[post]().WhereEq("notified", false).Chunk(ctx, 2) {
			if err != nil {
				return err
			}
			for i := range posts {
				posts[i].Notified = true
				if err := model.Update(ctx, &posts[i], db.Values{"notified": true}); err != nil {
					return err
				}
			}
		}

		return nil
	}},
}

func condition() (string, any) { return "notified", false }

func target() (context.Context, *post) { return context.Background(), &post{} }

type store struct{ posts *model.Builder[post] }

func first() *post { return &post{} }

// Unsure aren't read.
func Unsure(ctx context.Context, all []post, table string) error {
	held2 := store{model.Query[post]()}
	for posts, err := range held2.posts.Chunk(ctx, 2) {
		if err != nil {
			return err
		}
		_ = model.Delete(ctx, &posts[0])
	}
	for _, err := range model.Query[post]().Chunk(ctx, 2) {
		if err != nil {
			return err
		}
		_ = model.Delete(ctx, first())
	}
	for posts, err := range model.Query[post]().Chunk(ctx, 2) {
		if err != nil {
			return err
		}
		println(len(posts))
		_ = model.Delete(ctx, first())
	}
	for posts, err := range model.Query[post]().WhereEq(condition()).Chunk(ctx, 2) {
		if err != nil {
			return err
		}
		_ = model.Delete(target())
		_ = model.Update(ctx, &posts[0], db.Values{"notified": true})
	}
	q := model.Query[post]().WhereEq("notified", false)
	q = q.WhereEq("votes", 1)
	for posts, err := range q.Chunk(ctx, 2) {
		if err != nil {
			return err
		}
		_ = model.Delete(ctx, &posts[0])
	}
	for _, err := range model.Query[post]().Chunk(ctx, 2) {
		if err != nil {
			return err
		}
		_ = model.Delete(ctx, &all[0])
	}
	for posts, err := range db.Table(table).OrderBy("id").Chunk[row](ctx, 2) {
		if err != nil {
			return err
		}
		_, _ = db.Table("paged_posts").WhereEq("id", posts[0].ID).Delete(ctx)
	}
	for i := range 3 {
		_ = i
	}
	for _, one := range [][]post{all} {
		_ = model.Delete(ctx, &one[0])
	}
	for posts, err := range pages().Chunk(ctx, 2) {
		if err != nil {
			return err
		}
		_ = model.Delete(ctx, &posts[0])
	}
	var reused []post
	var err error
	for reused, err = range model.Query[post]().Chunk(ctx, 2) {
		if err != nil {
			return err
		}
		_ = model.Delete(ctx, &reused[0])
	}
	var held []post
	for held = range each(model.Query[post]().Chunk(ctx, 2)) {
		_ = model.Delete(ctx, &held[0])
	}
	for posts, err := range model.Query[post]().Chunk(ctx, 2) {
		if !errors.Is(err, nil) {
			return err
		}
		_ = model.Delete(ctx, &posts[0])
	}

	return nil
}

func each(pages func(func([]post, error) bool)) func(func([]post) bool) {
	return func(yield func([]post) bool) {
		for posts, err := range pages {
			if err != nil || !yield(posts) {
				return
			}
		}
	}
}
