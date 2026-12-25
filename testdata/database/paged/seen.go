package paged

import (
	"context"
	"errors"
	"time"

	"go.laravel.com/db"
	"go.laravel.com/model"
)

type key struct{}

// note is a model of another table.
type note struct {
	ID       int64
	Notified bool
}

func (note) TableName() string { return "paged_notes" }

func (p *post) mark() { p.Notified = true }

func (p post) title() string { return p.Status }

func look(post) {}

// shifted are rows that aren't in the table.
func shifted(posts []post) []post {
	var others []post
	for _, p := range posts {
		others = append(others, post{ID: p.ID + 100})
	}

	return others
}

func marked(p *post) { p.mark() }

func yes(b *bool) { *b = true }

func all(posts []post) {
	for i := range posts {
		posts[i].mark()
	}
}

func back() db.Values { return db.Values{"status": pending} }

func again(ctx context.Context, p *post) error {
	read, err := model.Find[post](ctx, p.ID)
	*p = read

	return err
}

// gone drops the error of a row that isn't there.
func gone(err error) error {
	if _, ok := errors.AsType[*db.NotFoundError](err); ok {
		return nil
	}

	return err
}

// A Loop runs a loop, and tells see each row that it reads. The other context is of
// another database with the same rows.
type Loop func(ctx, other context.Context, see func(int64)) error

// Skips don't read each row.
var Skips = []Loop{
	// A copy of the row changes nothing.
	func(ctx, other context.Context, see func(int64)) error {
		for posts, err := range model.Query[post]().WhereEq("notified", false).Chunk(ctx, 2) {
			if err != nil {
				return err
			}
			for i := range posts {
				see(posts[i].ID)
				look(posts[i])
				println(len(posts), posts[i].title())
				if err := model.Update(ctx, &posts[i], db.Values{"notified": true}); err != nil { // want `the next page of Chunk skips rows, since this write takes a row out of what the query matches, and Chunk pages with an offset: range over ChunkByID instead`
					return err
				}
			}
		}

		return nil
	},
	// Each branch takes the row out.
	func(ctx, other context.Context, see func(int64)) error {
		for posts, err := range model.Query[post]().WhereEq("status", pending).Chunk(ctx, 2) {
			if err != nil {
				return err
			}
			for i := range posts {
				see(posts[i].ID)
				if posts[i].ID%2 == 0 {
					if err := model.Update(ctx, &posts[i], db.Values{"status": "done"}); err != nil { // want `the next page of Chunk skips rows, since this write takes a row out of what the query matches, and Chunk pages with an offset: range over ChunkByID instead`
						return err
					}
				} else {
					if err := model.Update(ctx, &posts[i], db.Values{"status": "failed"}); err != nil { // want `the next page of Chunk skips rows, since this write takes a row out of what the query matches, and Chunk pages with an offset: range over ChunkByID instead`
						return err
					}
				}
			}
		}

		return nil
	},
	// What the loop does with the row later comes too late.
	func(ctx, other context.Context, see func(int64)) error {
		for posts, err := range model.Query[post]().WhereEq("notified", false).Chunk(ctx, 2) {
			if err != nil {
				return err
			}
			for i := range posts {
				see(posts[i].ID)
				if err := model.Update(ctx, &posts[i], db.Values{"notified": true}); err != nil { // want `the next page of Chunk skips rows, since this write takes a row out of what the query matches, and Chunk pages with an offset: range over ChunkByID instead`
					return err
				}
				posts[i].mark()
				posts[i].Votes++
				func() { println(int64(posts[i].Votes)) }()
			}
		}

		return nil
	},
	// Another column, another model, and a log don't put it back.
	func(ctx, other context.Context, see func(int64)) error {
		for posts, err := range model.Query[post]().WhereEq("notified", false).Chunk(ctx, 2) {
			if err != nil {
				return err
			}
			for i := range posts {
				see(posts[i].ID)
				if err := model.Update(ctx, &posts[i], db.Values{"notified": true}); err != nil { // want `the next page of Chunk skips rows, since this write takes a row out of what the query matches, and Chunk pages with an offset: range over ChunkByID instead`
					return err
				}
				if err := model.Update(ctx, &posts[i], db.Values{"votes": 2}); err != nil {
					return err
				}
				if err := gone(model.Update(ctx, &note{ID: 1, Notified: true}, db.Values{"notified": false})); err != nil {
					return err
				}
				if _, err := model.Query[note]().Update(ctx, db.Values{"notified": false}); err != nil {
					return err
				}
			}
		}

		return nil
	},
	// A row that was read again is the same row.
	func(ctx, other context.Context, see func(int64)) error {
		for posts, err := range model.Query[post]().Chunk(ctx, 2) {
			if err != nil {
				return err
			}
			for i := range posts {
				see(posts[i].ID)
				if err := again(ctx, &posts[i]); err != nil {
					return err
				}
				if err := model.Delete(ctx, &posts[i]); err != nil { // want `the next page of Chunk skips rows, since this write takes a row out of what the query matches, and Chunk pages with an offset: range over ChunkByID instead`
					return err
				}
			}
		}

		return nil
	},
	// The variable is given its context before the loop.
	func(ctx, other context.Context, see func(int64)) error {
		ctx = context.WithValue(ctx, key{}, 1)
		for posts, err := range model.Query[post]().Chunk(ctx, 2) {
			if err != nil {
				return err
			}
			for i := range posts {
				see(posts[i].ID)
				if err := model.Delete(ctx, &posts[i]); err != nil { // want `the next page of Chunk skips rows, since this write takes a row out of what the query matches, and Chunk pages with an offset: range over ChunkByID instead`
					return err
				}
			}
		}

		return nil
	},
	// A delete after it doesn't put it back.
	func(ctx, other context.Context, see func(int64)) error {
		for posts, err := range model.Query[post]().WhereEq("notified", false).Chunk(ctx, 2) {
			if err != nil {
				return err
			}
			for i := range posts {
				see(posts[i].ID)
				if err := model.Update(ctx, &posts[i], db.Values{"notified": true}); err != nil { // want `the next page of Chunk skips rows, since this write takes a row out of what the query matches, and Chunk pages with an offset: range over ChunkByID instead`
					return err
				}
				if posts[i].ID == 1 {
					if err := model.Delete(ctx, &posts[i]); err != nil { // want `the next page of Chunk skips rows, since this write takes a row out of what the query matches, and Chunk pages with an offset: range over ChunkByID instead`
						return err
					}
				}
			}
		}

		return nil
	},
	func(ctx, other context.Context, see func(int64)) error {
		for posts, err := range model.Query[post]().Chunk(ctx, 2) {
			if err != nil {
				return err
			}
			for i := range posts {
				see(posts[i].ID)
				if err := model.Delete(ctx, &posts[i]); err != nil { // want `the next page of Chunk skips rows, since this write takes a row out of what the query matches, and Chunk pages with an offset: range over ChunkByID instead`
					return err
				}
				if err := model.Create(ctx, &note{ID: posts[i].ID + 100}); err != nil {
					return err
				}
			}
		}

		return nil
	},
}

// Reads read each row.
var Reads = []Loop{
	// The rows are of another database.
	func(ctx, other context.Context, see func(int64)) error {
		for posts, err := range model.Query[post]().Chunk(other, 2) {
			if err != nil {
				return err
			}
			for i := range posts {
				see(posts[i].ID)
				if err := model.Delete(ctx, &posts[i]); err != nil {
					return err
				}
			}
		}

		return nil
	},
	func(ctx, other context.Context, see func(int64)) error {
		for posts, err := range model.Query[post]().WhereEq("notified", false).Chunk(other, 2) {
			if err != nil {
				return err
			}
			for i := range posts {
				see(posts[i].ID)
				if err := model.Update(ctx, &posts[i], db.Values{"notified": true}); err != nil {
					return err
				}
			}
		}

		return nil
	},
	func(ctx, other context.Context, see func(int64)) error {
		for posts, err := range model.Query[post]().Chunk(other, 2) {
			if err != nil {
				return err
			}
			for i := range posts {
				see(posts[i].ID)
				if _, err := model.Query[post]().WhereEq("id", posts[i].ID).Delete(ctx); err != nil {
					return err
				}
			}
		}

		return nil
	},
	func(ctx, other context.Context, see func(int64)) error {
		for posts, err := range model.Query[post]().Chunk(ctx, 2) {
			if err != nil {
				return err
			}
			for i := range posts {
				see(posts[i].ID)
				if err := model.Delete(context.WithValue(other, key{}, 1), &posts[i]); err != nil {
					return err
				}
			}
		}

		return nil
	},
	func(ctx, other context.Context, see func(int64)) error {
		for posts, err := range model.Query[post]().Chunk(ctx, 2) {
			if err != nil {
				return err
			}
			for i := range posts {
				see(posts[i].ID)
				ctx := other
				if err := model.Delete(ctx, &posts[i]); err != nil {
					return err
				}
			}
		}

		return nil
	},
	func(ctx, other context.Context, see func(int64)) error {
		here := ctx
		ctx = other
		for posts, err := range model.Query[post]().Chunk(ctx, 2) {
			if err != nil {
				return err
			}
			for i := range posts {
				see(posts[i].ID)
				ctx = here
				if err := model.Delete(ctx, &posts[i]); err != nil {
					return err
				}
				ctx = other
			}
		}

		return nil
	},
	func(ctx, other context.Context, see func(int64)) error {
		here := ctx
		ctx = other
		live := func() { ctx = here }
		for posts, err := range model.Query[post]().Chunk(ctx, 2) {
			if err != nil {
				return err
			}
			for i := range posts {
				see(posts[i].ID)
				live()
				if err := model.Delete(ctx, &posts[i]); err != nil {
					return err
				}
			}
		}

		return nil
	},
	// The page is given other rows.
	func(ctx, other context.Context, see func(int64)) error {
		for posts, err := range model.Query[post]().Chunk(ctx, 2) {
			if err != nil {
				return err
			}
			posts = shifted(posts)
			for i := range posts {
				see(posts[i].ID)
				if err := gone(model.Delete(ctx, &posts[i])); err != nil {
					return err
				}
			}
		}

		return nil
	},
	// The transaction is rolled back, so each row stays.
	func(ctx, other context.Context, see func(int64)) error {
		for posts, err := range model.Query[post]().Chunk(ctx, 2) {
			if err != nil {
				return err
			}
			for i := range posts {
				see(posts[i].ID)
				tx, err := db.From(ctx).Begin(ctx)
				if err != nil {
					return err
				}
				if err := model.Delete(tx.Context(ctx), &posts[i]); err != nil {
					return err
				}
				if err := tx.Rollback(ctx); err != nil {
					return err
				}
			}
		}

		return nil
	},
	// The row holds the value already, so Update writes nothing.
	func(ctx, other context.Context, see func(int64)) error {
		for posts, err := range model.Query[post]().WhereEq("notified", false).Chunk(ctx, 2) {
			if err != nil {
				return err
			}
			for i := range posts {
				see(posts[i].ID)
				posts[i].mark()
				if err := model.Update(ctx, &posts[i], db.Values{"notified": true}); err != nil {
					return err
				}
			}
		}

		return nil
	},
	func(ctx, other context.Context, see func(int64)) error {
		for posts, err := range model.Query[post]().WhereEq("notified", false).Chunk(ctx, 2) {
			if err != nil {
				return err
			}
			for i := range posts {
				see(posts[i].ID)
				marked(&posts[i])
				if err := model.Update(ctx, &posts[i], db.Values{"notified": true}); err != nil {
					return err
				}
			}
		}

		return nil
	},
	func(ctx, other context.Context, see func(int64)) error {
		for posts, err := range model.Query[post]().WhereEq("notified", false).Chunk(ctx, 2) {
			if err != nil {
				return err
			}
			for i := range posts {
				see(posts[i].ID)
				mark := posts[i].mark
				mark()
				if err := model.Update(ctx, &posts[i], db.Values{"notified": true}); err != nil {
					return err
				}
			}
		}

		return nil
	},
	func(ctx, other context.Context, see func(int64)) error {
		for posts, err := range model.Query[post]().WhereEq("notified", false).Chunk(ctx, 2) {
			if err != nil {
				return err
			}
			for i := range posts {
				see(posts[i].ID)
				yes(&posts[i].Notified)
				if err := model.Update(ctx, &posts[i], db.Values{"notified": true}); err != nil {
					return err
				}
			}
		}

		return nil
	},
	func(ctx, other context.Context, see func(int64)) error {
		for posts, err := range model.Query[post]().WhereEq("notified", false).Chunk(ctx, 2) {
			if err != nil {
				return err
			}
			for i := range posts {
				see(posts[i].ID)
				func() { posts[i].Notified = true }()
				if err := model.Update(ctx, &posts[i], db.Values{"notified": true}); err != nil {
					return err
				}
			}
		}

		return nil
	},
	func(ctx, other context.Context, see func(int64)) error {
		for posts, err := range model.Query[post]().WhereEq("notified", false).Chunk(ctx, 2) {
			if err != nil {
				return err
			}
			for i := range posts {
				see(posts[i].ID)
				for _, posts[i].Notified = range []bool{true} {
				}
				if err := model.Update(ctx, &posts[i], db.Values{"notified": true}); err != nil {
					return err
				}
			}
		}

		return nil
	},
	func(ctx, other context.Context, see func(int64)) error {
		for posts, err := range model.Query[post]().WhereEq("notified", false).Chunk(ctx, 2) {
			if err != nil {
				return err
			}
			for i := range posts {
				see(posts[i].ID)
				(*(&posts[i])).Notified = true
				if err := model.Update(ctx, &posts[i], db.Values{"notified": true}); err != nil {
					return err
				}
			}
		}

		return nil
	},
	func(ctx, other context.Context, see func(int64)) error {
		for posts, err := range model.Query[post]().WhereEq("votes", 1).Chunk(ctx, 2) {
			if err != nil {
				return err
			}
			for i := range posts {
				see(posts[i].ID)
				posts[i].Votes++
				if err := model.Update(ctx, &posts[i], db.Values{"votes": 2}); err != nil {
					return err
				}
			}
		}

		return nil
	},
	func(ctx, other context.Context, see func(int64)) error {
		for posts, err := range model.Query[post]().WhereEq("notified", false).Chunk(ctx, 2) {
			if err != nil {
				return err
			}
			for i := range posts {
				see(posts[i].ID)
				all(posts)
				if err := model.Update(ctx, &posts[i], db.Values{"notified": true}); err != nil {
					return err
				}
			}
		}

		return nil
	},
	func(ctx, other context.Context, see func(int64)) error {
		for posts, err := range model.Query[post]().WhereEq("notified", false).Chunk(ctx, 2) {
			if err != nil {
				return err
			}
			for _, p := range posts {
				see(p.ID)
				p.mark()
				if err := model.Update(ctx, &p, db.Values{"notified": true}); err != nil {
					return err
				}
			}
		}

		return nil
	},
	// The row is another one, whose delete takes none of the page.
	func(ctx, other context.Context, see func(int64)) error {
		for posts, err := range model.Query[post]().Chunk(ctx, 2) {
			if err != nil {
				return err
			}
			for i := range posts {
				see(posts[i].ID)
				posts[i] = post{ID: 100 + posts[i].ID}
				if err := gone(model.Delete(ctx, &posts[i])); err != nil {
					return err
				}
			}
		}

		return nil
	},
	func(ctx, other context.Context, see func(int64)) error {
		for posts, err := range model.Query[post]().Chunk(ctx, 2) {
			if err != nil {
				return err
			}
			for i := range posts {
				see(posts[i].ID)
				posts[i].ID += 100
				if err := gone(model.Delete(ctx, &posts[i])); err != nil {
					return err
				}
			}
		}

		return nil
	},
	// A later write puts the row back.
	func(ctx, other context.Context, see func(int64)) error {
		for posts, err := range model.Query[post]().WhereEq("status", pending).Chunk(ctx, 2) {
			if err != nil {
				return err
			}
			for i := range posts {
				see(posts[i].ID)
				if err := model.Update(ctx, &posts[i], db.Values{"status": "sending"}); err != nil {
					return err
				}
				if err := model.Update(ctx, &posts[i], db.Values{"status": pending}); err != nil {
					return err
				}
			}
		}

		return nil
	},
	func(ctx, other context.Context, see func(int64)) error {
		for posts, err := range model.Query[post]().WhereEq("status", pending).Chunk(ctx, 2) {
			if err != nil {
				return err
			}
			for i := range posts {
				see(posts[i].ID)
				if err := model.Update(ctx, &posts[i], db.Values{"status": "sending"}); err != nil {
					return err
				}
				if _, err := db.Table("paged_posts").WhereEq("id", posts[i].ID).Update(ctx, db.Values{"status": pending}); err != nil {
					return err
				}
			}
		}

		return nil
	},
	func(ctx, other context.Context, see func(int64)) error {
		for posts, err := range model.Query[post]().WhereEq("status", pending).Chunk(ctx, 2) {
			if err != nil {
				return err
			}
			for i := range posts {
				see(posts[i].ID)
				if err := model.Update(ctx, &posts[i], db.Values{"status": "sending"}); err != nil {
					return err
				}
				if _, err := model.Query[post]().WhereEq("id", posts[i].ID).Update(ctx, back()); err != nil {
					return err
				}
			}
		}

		return nil
	},
	func(ctx, other context.Context, see func(int64)) error {
		for posts, err := range model.Query[post]().WhereEq("status", pending).Chunk(ctx, 2) {
			if err != nil {
				return err
			}
			for i := range posts {
				see(posts[i].ID)
				if err := model.Update(ctx, &posts[i], db.Values{"status": "sending"}); err != nil {
					return err
				}
				if err := db.Table("paged_posts").UpdateOrInsert(ctx, db.Values{"id": posts[i].ID}, db.Values{"status": pending}); err != nil {
					return err
				}
			}
		}

		return nil
	},
	func(ctx, other context.Context, see func(int64)) error {
		for posts, err := range model.Query[post]().WhereEq("status", pending).Chunk(ctx, 2) {
			if err != nil {
				return err
			}
			for i := range posts {
				see(posts[i].ID)
				if err := model.Update(ctx, &posts[i], db.Values{"status": "sending"}); err != nil {
					return err
				}
				posts[i].Status = pending
				if err := model.Save(ctx, &posts[i]); err != nil {
					return err
				}
			}
		}

		return nil
	},
	func(ctx, other context.Context, see func(int64)) error {
		for posts, err := range model.Query[post]().WhereEq("status", pending).Chunk(ctx, 2) {
			if err != nil {
				return err
			}
			for i := range posts {
				see(posts[i].ID)
				write := db.Table("paged_posts").UpdateOrInsert
				if err := model.Update(ctx, &posts[i], db.Values{"status": "sending"}); err != nil {
					return err
				}
				if err := write(ctx, db.Values{"id": posts[i].ID}, db.Values{"status": pending}); err != nil {
					return err
				}
			}
		}

		return nil
	},
	func(ctx, other context.Context, see func(int64)) error {
		for posts, err := range model.Query[post]().Chunk(ctx, 2) {
			if err != nil {
				return err
			}
			for i := range posts {
				see(posts[i].ID)
				create := model.Create[post]
				if err := model.Delete(ctx, &posts[i]); err != nil {
					return err
				}
				if err := create(ctx, &posts[i]); err != nil {
					return err
				}
			}
		}

		return nil
	},
	func(ctx, other context.Context, see func(int64)) error {
		for posts, err := range model.Query[post]().WhereNull("seen_at").Chunk(ctx, 2) {
			if err != nil {
				return err
			}
			for i := range posts {
				see(posts[i].ID)
				if err := model.Update(ctx, &posts[i], db.Values{"seen_at": time.Now()}); err != nil {
					return err
				}
				if err := model.Update(ctx, &posts[i], db.Values{"seen_at": nil}); err != nil {
					return err
				}
			}
		}

		return nil
	},
	func(ctx, other context.Context, see func(int64)) error {
		for posts, err := range model.Query[post]().Chunk(ctx, 2) {
			if err != nil {
				return err
			}
			for i := range posts {
				see(posts[i].ID)
				if err := model.Delete(ctx, &posts[i]); err != nil {
					return err
				}
				if err := model.Create(ctx, &posts[i]); err != nil {
					return err
				}
			}
		}

		return nil
	},
	func(ctx, other context.Context, see func(int64)) error {
		for posts, err := range model.Query[post]().WhereEq("status", pending).Chunk(ctx, 2) {
			if err != nil {
				return err
			}
			for i := range posts {
				see(posts[i].ID)
				if err := model.Update(ctx, &posts[i], db.Values{"status": "sending"}); err != nil {
					return err
				}
				posts[i].Status = pending
				if err := model.Save(ctx, pointer(&posts[i])); err != nil {
					return err
				}
			}
		}

		return nil
	},
	func(ctx, other context.Context, see func(int64)) error {
		for posts, err := range model.Query[post]().WhereEq("status", pending).Chunk(ctx, 2) {
			if err != nil {
				return err
			}
			for i := range posts {
				see(posts[i].ID)
				column := "status"
				if err := model.Update(ctx, &posts[i], db.Values{"status": "sending"}); err != nil {
					return err
				}
				if err := model.Update(ctx, &posts[i], db.Values{column: pending}); err != nil {
					return err
				}
			}
		}

		return nil
	},
	// A row without the column holds false, so Update writes nothing.
	func(ctx, other context.Context, see func(int64)) error {
		for posts, err := range model.Query[post]().WhereEq("votes", 1).Select("id").OrderBy("id").Chunk[post](ctx, 2) {
			if err != nil {
				return err
			}
			for i := range posts {
				see(posts[i].ID)
				if err := model.Update(ctx, &posts[i], db.Values{"votes": 0}); err != nil {
					return err
				}
			}
		}

		return nil
	},
}

var (
	shared  context.Context
	moving  context.Context
	Visible context.Context
)

func move(ctx context.Context) { moving = ctx }

func given(ctx context.Context) (context.Context, int) { return ctx, 2 }

// Contexts are of the package.
func Contexts(ctx context.Context) {
	for posts := range pagesOf(model.Query[post]().Chunk(shared, 2)) {
		_ = model.Delete(shared, &posts[0])
	}
	for posts, err := range model.Query[post]().Chunk(shared, 2) {
		if err != nil {
			return
		}
		_ = model.Delete(shared, &posts[0]) // want `the next page of Chunk skips rows, since this write takes a row out of what the query matches, and Chunk pages with an offset: range over ChunkByID instead`
	}
	for posts, err := range model.Query[post]().Chunk(moving, 2) {
		if err != nil {
			return
		}
		move(ctx)
		_ = model.Delete(moving, &posts[0])
	}
	for posts, err := range model.Query[post]().Chunk(Visible, 2) {
		if err != nil {
			return
		}
		_ = model.Delete(Visible, &posts[0])
	}
	for posts, err := range model.Query[post]().Chunk(nil, 2) {
		if err != nil {
			return
		}
		_ = model.Delete(nil, &posts[0])
	}
	for posts, err := range model.Query[post]().Chunk(given(ctx)) {
		if err != nil {
			return
		}
		_ = model.Delete(ctx, &posts[0])
	}
	for posts, err := range model.Query[post]().WhereEq("notified", false).Chunk(ctx, 2) {
		if err != nil {
			return
		}
		_ = model.Update(ctx, &posts[0], db.Values{"notified": true})
		_ = model.Update(changes(ctx))
		_ = model.Save(saved(ctx))
	}
	for posts, err := range db.Table("paged_posts").WhereEq("notified", false).OrderBy("id").Chunk[row](ctx, 2) {
		if err != nil {
			return
		}
		_, _ = db.Table("paged_posts").WhereEq("id", posts[0].ID).Update(ctx, db.Values{"notified": true})
		_ = model.Update(ctx, pointer(&post{}), db.Values{"notified": false})
	}
}

func pagesOf(pages func(func([]post, error) bool)) func(func([]post) bool) { return each(pages) }

func changes(ctx context.Context) (context.Context, *post, db.Values) { return ctx, &post{}, back() }

func saved(ctx context.Context) (context.Context, *post) { return ctx, &post{} }

func pointer(p *post) *post { return p }
