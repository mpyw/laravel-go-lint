package paged

import (
	"context"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"maps"
	"math/rand/v2"
	"net/http"
	"net/url"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strconv"
	"sync"
	"time"

	"go.laravel.com/db"
	"go.laravel.com/log"
	"go.laravel.com/mail"
	"go.laravel.com/model"
	"go.laravel.com/sms"

	"example.com/app/database/paged/elsewhere"
)

type key struct{}

// note is a model of another table.
type note struct {
	ID       int64
	Notified bool
}

func (note) TableName() string { return "paged_notes" }

// reposted is a note that makes a post of its ID again.
type reposted struct {
	ID int64
}

func (reposted) TableName() string { return "paged_notes" }

func (n *reposted) Creating(ctx context.Context) error { return reinsert(ctx, n.ID) }

type embedded struct{ ID int64 }

func (n *embedded) Creating(ctx context.Context) error { return reinsert(ctx, n.ID) }

type embedding struct{ embedded }

func (embedding) TableName() string { return "paged_notes" }

// watched is a note that makes a post of its ID again when it is changed or deleted.
type watched struct {
	ID       int64
	Notified bool
}

func (watched) TableName() string { return "paged_notes" }

func (n *watched) Updating(ctx context.Context, _ db.Values) error { return reinsert(ctx, n.ID) }

func (n *watched) Deleting(ctx context.Context) error { return reinsert(ctx, n.ID) }

// resetting is a note that puts each post back.
type resetting struct{ ID int64 }

func (resetting) TableName() string { return "paged_notes" }

func (*resetting) Creating(ctx context.Context) error { return reset(ctx) }

type owner struct {
	ID    int64
	Posts []owned `model:"has_many,foreign_key=votes"`
}

func (owner) TableName() string { return "paged_notes" }

// owned is a post of an owner.
type owned struct {
	ID     int64
	Status string
	Votes  int64
}

func (owned) TableName() string { return "paged_posts" }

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

func (p *post) renumber() { p.ID += 100 }

func renumber(p *post) { p.renumber() }

func renumbered(posts []post) {
	for i := range posts {
		posts[i].ID += 100
	}
}

func addID(id *int64) { *id += 100 }

func yes(b *bool) { *b = true }

func all(posts []post) {
	for i := range posts {
		posts[i].mark()
	}
}

func back() db.Values { return db.Values{"status": pending} }

// gone drops the error of a row that isn't there.
func gone(err error) error {
	if _, ok := errors.AsType[*db.NotFoundError](err); ok {
		return nil
	}

	return err
}

// slim is another model of the posts' table.
type slim struct {
	ID     int64
	Status string
}

func (slim) TableName() string { return "paged_posts" }

func pull(ctx context.Context, p *post) error {
	return model.Update(ctx, p, db.Values{"status": pending})
}

// pulled calls itself, and then a function that puts the row back.
func pulled(ctx context.Context, p *post) error {
	if p.Status == pending {
		return nil
	}
	if err := pull(ctx, p); err != nil {
		return err
	}

	return pulled(ctx, p)
}

func stored(ctx context.Context, p *post) error {
	p.Status = pending

	return save(ctx, p)
}

func save[T any](ctx context.Context, m *T) error { return model.Save(ctx, m) }

type puller struct{}

func (puller) pull(ctx context.Context, p *post) error { return pull(ctx, p) }

// reset puts each row back.
func reset(ctx context.Context) error {
	_, err := db.Table("paged_posts").Update(ctx, db.Values{"status": pending})

	return err
}

func after(ctx context.Context, err error) error { return errors.Join(err, reset(ctx)) }

// logged only reads.
func logged(ctx context.Context, id int64) int {
	n, err := model.Query[note]().WhereEq("id", id).Count(ctx)
	if err != nil {
		slog.WarnContext(ctx, "no count", "error", err)
	}

	return n
}

// next puts a post back, and gives the place of the next.
func next(ctx context.Context, i int, id int64) int {
	if err := reinsert(ctx, id); err != nil {
		panic(err)
	}

	return i + 1
}

// resets is an iterator that a loop keeps.
var resets func(func(error) bool)

func kept() func(func(error) bool) { return resets }

func column(name string) string { return name }

func reseat(p **post) { *p = &post{ID: (*p).ID + 100} }

// A Loop runs a loop, and tells see each row that it reads. The other context is of
// another database with the same rows.
type Loop func(ctx, other context.Context, see func(int64)) error

// Skips don't read each row.
var Skips = []Loop{
	// The file of a row goes with it: os reaches no database.
	func(ctx, other context.Context, see func(int64)) error {
		for posts, err := range model.Query[post]().Chunk(ctx, 2) {
			if err != nil {
				return err
			}
			for i := range posts {
				see(posts[i].ID)
				if err := model.Delete(ctx, &posts[i]); err != nil { // want `Chunk skips rows here, since this write takes rows out of its query, which moves the next page: range over ChunkByID`
					return err
				}
				if err := os.RemoveAll(filepath.Join(os.TempDir(), "laravel-go-lint-no-such-post", posts[i].Status)); err != nil {
					return err
				}
			}
		}

		return nil
	},
	// A function that makes a list has done its work before the loop over it.
	func(ctx, other context.Context, see func(int64)) error {
		for posts, err := range model.Query[post]().Chunk(ctx, 2) {
			if err != nil {
				return err
			}
			for _, i := range rand.Perm(len(posts)) {
				see(posts[i].ID)
				if err := model.Delete(ctx, &posts[i]); err != nil { // want `Chunk skips rows here, since this write takes rows out of its query, which moves the next page: range over ChunkByID`
					return err
				}
			}
		}

		return nil
	},
	// Nor do the other packages for files, and for texts.
	func(ctx, other context.Context, see func(int64)) error {
		file, err := os.OpenFile(os.DevNull, os.O_WRONLY, 0)
		if err != nil {
			return err
		}
		defer file.Close()
		for posts, err := range model.Query[post]().Chunk(ctx, 2) {
			if err != nil {
				return err
			}
			for i := range posts {
				see(posts[i].ID)
				if err := model.Delete(ctx, &posts[i]); err != nil { // want `Chunk skips rows here, since this write takes rows out of its query, which moves the next page: range over ChunkByID`
					return err
				}
				if _, err := url.Parse("/posts/" + posts[i].Status); err != nil {
					return err
				}
				if _, err := file.WriteString(posts[i].Status); err != nil {
					return err
				}
				if _, err := io.WriteString(file, hex.EncodeToString([]byte(posts[i].Status))); err != nil {
					return err
				}
			}
		}

		return nil
	},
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
				if err := model.Update(ctx, &posts[i], db.Values{"notified": true}); err != nil { // want `Chunk skips rows here, since this write takes rows out of its query, which moves the next page: range over ChunkByID`
					return err
				}
			}
		}

		return nil
	},
	// Each branch takes the row out. The last one has the report, since a write comes after the first.
	func(ctx, other context.Context, see func(int64)) error {
		for posts, err := range model.Query[post]().WhereEq("status", pending).Chunk(ctx, 2) {
			if err != nil {
				return err
			}
			for i := range posts {
				see(posts[i].ID)
				if posts[i].ID%2 == 0 {
					if err := model.Update(ctx, &posts[i], db.Values{"status": "done"}); err != nil {
						return err
					}
				} else {
					if err := model.Update(ctx, &posts[i], db.Values{"status": "failed"}); err != nil { // want `Chunk skips rows here, since this write takes rows out of its query, which moves the next page: range over ChunkByID`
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
				if err := model.Update(ctx, &posts[i], db.Values{"notified": true}); err != nil { // want `Chunk skips rows here, since this write takes rows out of its query, which moves the next page: range over ChunkByID`
					return err
				}
				posts[i].mark()
				posts[i].Votes++
				func() { println(int64(posts[i].Votes)) }()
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
				if err := model.Refresh(ctx, &posts[i]); err != nil {
					return err
				}
				if err := model.Delete(ctx, &posts[i]); err != nil { // want `Chunk skips rows here, since this write takes rows out of its query, which moves the next page: range over ChunkByID`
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
				if err := model.Delete(ctx, &posts[i]); err != nil { // want `Chunk skips rows here, since this write takes rows out of its query, which moves the next page: range over ChunkByID`
					return err
				}
			}
		}

		return nil
	},
	// A later delete has the report of the update before it.
	func(ctx, other context.Context, see func(int64)) error {
		for posts, err := range model.Query[post]().WhereEq("notified", false).Chunk(ctx, 2) {
			if err != nil {
				return err
			}
			for i := range posts {
				see(posts[i].ID)
				if err := model.Update(ctx, &posts[i], db.Values{"notified": true}); err != nil {
					return err
				}
				if posts[i].ID == 1 {
					if err := model.Delete(ctx, &posts[i]); err != nil { // want `Chunk skips rows here, since this write takes rows out of its query, which moves the next page: range over ChunkByID`
						return err
					}
				}
			}
		}

		return nil
	},
	// A log, a list, a read, and a function of the package that does no more don't put it back.
	func(ctx, other context.Context, see func(int64)) error {
		var sent []int64
		for posts, err := range model.Query[post]().WhereEq("status", pending).Chunk(ctx, 2) {
			if err != nil {
				return err
			}
			for i := range posts {
				see(posts[i].ID)
				if err := model.Update(ctx, &posts[i], db.Values{"status": "sending"}); err != nil { // want `Chunk skips rows here, since this write takes rows out of its query, which moves the next page: range over ChunkByID`
					return err
				}
				slog.InfoContext(log.With(ctx, "job", 1), "sending", "post", posts[i].ID)
				sent = append(sent, posts[i].ID)
				if n, err := model.Query[post]().Count(ctx); err != nil {
					return errors.New(err.Error())
				} else if n > 5 {
					println(fmt.Sprint(n, posts[i].Votes), logged(ctx, posts[i].ID))
				}
			}
		}

		return nil
	},
	// A variable that is only a row of the page is that row.
	func(ctx, other context.Context, see func(int64)) error {
		for posts, err := range model.Query[post]().WhereEq("status", pending).Chunk(ctx, 2) {
			if err != nil {
				return err
			}
			for i := range posts {
				see(posts[i].ID)
				p := &posts[i]
				println(p.Votes, p.title(), (*p).Votes)
				look(*p)
				if err := model.Update(ctx, p, db.Values{"status": "sending"}); err != nil { // want `Chunk skips rows here, since this write takes rows out of its query, which moves the next page: range over ChunkByID`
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
				p := posts[i]
				q := &p
				r := q
				if err := model.Delete(ctx, r); err != nil { // want `Chunk skips rows here, since this write takes rows out of its query, which moves the next page: range over ChunkByID`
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
				p := &posts[i]
				if _, err := model.Query[post]().WhereEq("id", p.ID).Delete(ctx); err != nil { // want `Chunk skips rows here, since this write takes rows out of its query, which moves the next page: range over ChunkByID`
					return err
				}
			}
		}

		return nil
	},
	// Nor does an email or a text.
	func(ctx, other context.Context, see func(int64)) error {
		mailer, err := mail.New(mail.Options{Transports: map[string]mail.Transport{"log": mail.LogTransport{}}})
		if err != nil {
			return err
		}
		texter, err := sms.New(sms.Options{})
		if err != nil {
			return err
		}
		for posts, err := range model.Query[post]().Chunk(ctx, 2) {
			if err != nil {
				return err
			}
			for i := range posts {
				see(posts[i].ID)
				if err := model.Delete(ctx, &posts[i]); err != nil { // want `Chunk skips rows here, since this write takes rows out of its query, which moves the next page: range over ChunkByID`
					return err
				}
				if err := mailer.To(mail.Addr("ada@example.com")).Send(ctx, mail.Message{From: mail.Addr("app@example.com"), Subject: "Gone", Text: posts[i].Status}); err != nil {
					return err
				}
				if err := texter.To("+15555550123").Send(ctx, "Your post is gone"); err != nil {
					return err
				}
			}
		}

		return nil
	},
	// Nor does a number in a map, or an error with a text.
	func(ctx, other context.Context, see func(int64)) error {
		counts := map[string]int{}
		for posts, err := range model.Query[post]().Chunk(ctx, 2) {
			if err != nil {
				return err
			}
			for i := range posts {
				see(posts[i].ID)
				if err := model.Delete(ctx, &posts[i]); err != nil { // want `Chunk skips rows here, since this write takes rows out of its query, which moves the next page: range over ChunkByID`
					return fmt.Errorf("delete post %d: %w", posts[i].ID, err)
				}
				counts[posts[i].Status]++
				statuses := slices.Collect(maps.Keys(counts))
				println(slices.IndexFunc(statuses, func(status string) bool { return status == pending }))
			}
		}

		return nil
	},
	// A loop that counts does no more.
	func(ctx, other context.Context, see func(int64)) error {
		for posts, err := range model.Query[post]().Chunk(ctx, 2) {
			if err != nil {
				return err
			}
			for i := range posts {
				see(posts[i].ID)
				if err := model.Delete(ctx, &posts[i]); err != nil { // want `Chunk skips rows here, since this write takes rows out of its query, which moves the next page: range over ChunkByID`
					return err
				}
				for n := 0; n < 2; n++ {
					println(n)
				}
			}
		}

		return nil
	},
	// What sets a field first changes nothing of what model.Update writes.
	func(ctx, other context.Context, see func(int64)) error {
		for posts, err := range model.Query[post]().WhereEq("notified", false).Chunk(ctx, 2) {
			if err != nil {
				return err
			}
			for i := range posts {
				see(posts[i].ID)
				yes(&posts[i].Notified)
				if err := model.Update(ctx, &posts[i], db.Values{"notified": true}); err != nil { // want `^Chunk skips rows here, since this write takes rows out of its query, which moves the next page: range over ChunkByID$`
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
				if err := model.Update(ctx, &posts[i], db.Values{"notified": true}); err != nil { // want `^Chunk skips rows here, since this write takes rows out of its query, which moves the next page: range over ChunkByID$`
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
				if err := model.Update(ctx, &posts[i], db.Values{"notified": true}); err != nil { // want `^Chunk skips rows here, since this write takes rows out of its query, which moves the next page: range over ChunkByID$`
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
				if err := model.Update(ctx, &posts[i], db.Values{"notified": true}); err != nil { // want `^Chunk skips rows here, since this write takes rows out of its query, which moves the next page: range over ChunkByID$`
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
				if err := model.Update(ctx, &posts[i], db.Values{"votes": 2}); err != nil { // want `^Chunk skips rows here, since this write takes rows out of its query, which moves the next page: range over ChunkByID$`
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
				p := &posts[i]
				p.Notified = true
				if err := model.Update(ctx, p, db.Values{"notified": true}); err != nil { // want `^Chunk skips rows here, since this write takes rows out of its query, which moves the next page: range over ChunkByID$`
					return err
				}
			}
		}

		return nil
	},
}

// Reads read each row.
var Reads = []Loop{
	// The page is given other rows after the write, which then takes one of those.
	func(ctx, other context.Context, see func(int64)) error {
		for posts, err := range model.Query[post]().Chunk(ctx, 2) {
			if err != nil {
				return err
			}
			for i := range posts {
				see(posts[i].ID)
			}
			for i := range 2 {
				if i == 1 {
					if err := gone(model.Delete(ctx, &posts[0])); err != nil {
						return err
					}
				}
				posts = shifted(posts)
			}
		}

		return nil
	},
	// A request may reach a program that creates the row again.
	func(ctx, other context.Context, see func(int64)) error {
		again.ctx = ctx
		for posts, err := range model.Query[post]().Chunk(ctx, 2) {
			if err != nil {
				return err
			}
			for i := range posts {
				see(posts[i].ID)
				if err := model.Delete(ctx, &posts[i]); err != nil {
					return err
				}
				res, err := http.Get(fmt.Sprintf("posts://again/%d", posts[i].ID))
				if err != nil {
					return err
				}
				if err := res.Body.Close(); err != nil {
					return err
				}
			}
		}

		return nil
	},
	// So may a writer of the program's own, which a function of io is given.
	func(ctx, other context.Context, see func(int64)) error {
		out := &restorer{ctx}
		for posts, err := range model.Query[post]().Chunk(ctx, 2) {
			if err != nil {
				return err
			}
			for i := range posts {
				see(posts[i].ID)
				if err := model.Delete(ctx, &posts[i]); err != nil {
					return err
				}
				if _, err := io.WriteString(out, fmt.Sprint(posts[i].ID)); err != nil {
					return err
				}
			}
		}

		return nil
	},
	// The writer may be an interface.
	func(ctx, other context.Context, see func(int64)) error {
		var out io.Writer = &restorer{ctx}
		for posts, err := range model.Query[post]().Chunk(ctx, 2) {
			if err != nil {
				return err
			}
			for i := range posts {
				see(posts[i].ID)
				if err := model.Delete(ctx, &posts[i]); err != nil {
					return err
				}
				if _, err := out.Write([]byte(fmt.Sprint(posts[i].ID))); err != nil {
					return err
				}
			}
		}

		return nil
	},
	// A helper creates the row again.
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
				if err := remake(ctx, &posts[i]); err != nil {
					return err
				}
			}
		}

		return nil
	},
	// So does the helper of a helper.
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
				if err := remade(ctx, &posts[i]); err != nil {
					return err
				}
			}
		}

		return nil
	},
	// So does one that inserts it.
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
				if err := reinsert(ctx, posts[i].ID); err != nil {
					return err
				}
			}
		}

		return nil
	},
	// So may one that calls a function in a variable.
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
				if err := handled(ctx, posts[i].ID); err != nil {
					return err
				}
			}
		}

		return nil
	},
	// So does one of another package.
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
				if err := elsewhere.Reinsert(ctx, posts[i].ID); err != nil {
					return err
				}
			}
		}

		return nil
	},
	// So does one of an interface.
	func(ctx, other context.Context, see func(int64)) error {
		var store elsewhere.Store = elsewhere.Posts{}
		for posts, err := range model.Query[post]().Chunk(ctx, 2) {
			if err != nil {
				return err
			}
			for i := range posts {
				see(posts[i].ID)
				if err := model.Delete(ctx, &posts[i]); err != nil {
					return err
				}
				if err := store.Put(ctx, posts[i].ID); err != nil {
					return err
				}
			}
		}

		return nil
	},
	// So does the function that a channel gives the row to.
	func(ctx, other context.Context, see func(int64)) error {
		ids, done := make(chan int64), make(chan error)
		go func() {
			for id := range ids {
				done <- reinsert(ctx, id)
			}
		}()
		defer close(ids)
		for posts, err := range model.Query[post]().Chunk(ctx, 2) {
			if err != nil {
				return err
			}
			for i := range posts {
				see(posts[i].ID)
				if err := model.Delete(ctx, &posts[i]); err != nil {
					return err
				}
				ids <- posts[i].ID
				if err := <-done; err != nil {
					return err
				}
			}
		}

		return nil
	},
	// So does an insert here.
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
				if err := db.Table("paged_posts").Insert(ctx, db.Values{"id": posts[i].ID, "status": "pending", "notified": false, "votes": 1}); err != nil {
					return err
				}
			}
		}

		return nil
	},
	// The hook of the note puts the row back.
	func(ctx, other context.Context, see func(int64)) error {
		for posts, err := range db.Table("paged_posts").OrderBy("id").Chunk[row](ctx, 2) {
			if err != nil {
				return err
			}
			for _, p := range posts {
				see(p.ID)
				if _, err := db.Table("paged_posts").WhereEq("id", p.ID).Delete(ctx); err != nil {
					return err
				}
				if err := model.Create(ctx, &reposted{ID: p.ID}); err != nil {
					return err
				}
			}
		}

		return nil
	},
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
	// So it is when another name of its address may have changed it.
	func(ctx, other context.Context, see func(int64)) error {
		for posts, err := range model.Query[post]().Chunk(ctx, 2) {
			if err != nil {
				return err
			}
			for i := range posts {
				see(posts[i].ID)
				kept := new(*post)
				*kept = &posts[i]
				p := *kept
				*p = post{ID: p.ID + 100}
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
				renumber(&posts[i])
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
				renumbered(posts)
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
				posts[i].renumber()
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
				addID(&posts[i].ID)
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
	// A later call that is given the context may put the row back.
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
				if err := pull(ctx, &posts[i]); err != nil {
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
				if err := new(puller).pull(ctx, &posts[i]); err != nil {
					return err
				}
			}
		}

		return nil
	},
	func(ctx, other context.Context, see func(int64)) error {
		var worker interface {
			pull(context.Context, *post) error
		} = puller{}
		for posts, err := range model.Query[post]().WhereEq("status", pending).Chunk(ctx, 2) {
			if err != nil {
				return err
			}
			for i := range posts {
				see(posts[i].ID)
				if err := model.Update(ctx, &posts[i], db.Values{"status": "sending"}); err != nil {
					return err
				}
				if err := worker.pull(ctx, &posts[i]); err != nil {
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
			}
			if err := reset(ctx); err != nil {
				return err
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
			}
			if _, err := db.Exec(ctx, "update paged_posts set status = ?", pending); err != nil {
				return err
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
				if err := pulled(ctx, &posts[i]); err != nil {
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
				if err := stored(ctx, &posts[i]); err != nil {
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
				if err := elsewhere.Reset(ctx, posts[i].ID); err != nil {
					return err
				}
			}
		}

		return nil
	},
	func(ctx, other context.Context, see func(int64)) error {
		writer := elsewhere.Writer{Ctx: ctx}
		for posts, err := range model.Query[post]().WhereEq("status", pending).Chunk(ctx, 2) {
			if err != nil {
				return err
			}
			for i := range posts {
				see(posts[i].ID)
				if err := model.Update(ctx, &posts[i], db.Values{"status": "sending"}); err != nil {
					return err
				}
				println(writer.Reset(posts[i].ID))
			}
		}

		return nil
	},
	// It runs after the write that it is given.
	func(ctx, other context.Context, see func(int64)) error {
		for posts, err := range model.Query[post]().WhereEq("status", pending).Chunk(ctx, 2) {
			if err != nil {
				return err
			}
			for i := range posts {
				see(posts[i].ID)
				if err := after(ctx, model.Update(ctx, &posts[i], db.Values{"status": "sending"})); err != nil {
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
				if err := db.Transaction(ctx, reset); err != nil {
					return err
				}
			}
		}

		return nil
	},
	func(ctx, other context.Context, see func(int64)) error {
		resets := func(yield func(error) bool) { yield(reset(ctx)) }
		for posts, err := range model.Query[post]().WhereEq("status", pending).Chunk(ctx, 2) {
			if err != nil {
				return err
			}
			for i := range posts {
				see(posts[i].ID)
				if err := model.Update(ctx, &posts[i], db.Values{"status": "sending"}); err != nil {
					return err
				}
				for err := range resets {
					if err != nil {
						return err
					}
				}
			}
		}

		return nil
	},
	// A function of the package may give one that was kept.
	func(ctx, other context.Context, see func(int64)) error {
		resets = func(yield func(error) bool) { yield(reset(ctx)) }
		for posts, err := range model.Query[post]().WhereEq("status", pending).Chunk(ctx, 2) {
			if err != nil {
				return err
			}
			for i := range posts {
				see(posts[i].ID)
				if err := model.Update(ctx, &posts[i], db.Values{"status": "sending"}); err != nil {
					return err
				}
				for err := range kept() {
					if err != nil {
						return err
					}
				}
			}
		}

		return nil
	},
	func(ctx, other context.Context, see func(int64)) error {
		ids, done := make(chan int64), make(chan error)
		defer close(ids)
		go func() {
			for range ids {
				done <- reset(ctx)
			}
		}()
		for posts, err := range model.Query[post]().WhereEq("status", pending).Chunk(ctx, 2) {
			if err != nil {
				return err
			}
			for i := range posts {
				see(posts[i].ID)
				if err := model.Update(ctx, &posts[i], db.Values{"status": "sending"}); err != nil {
					return err
				}
				ids <- posts[i].ID
				<-done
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
				if err := model.Update(ctx, &posts[i], db.Values{"votes": 2}); err != nil {
					return err
				}
				if err := model.Decrement(ctx, &posts[i], "votes", 1); err != nil {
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
				if err := model.Update(ctx, &posts[i], db.Values{"votes": 2}); err != nil {
					return err
				}
				if _, err := db.Table("paged_posts").WhereEq("id", posts[i].ID).Decrement(ctx, column("votes"), 1); err != nil {
					return err
				}
			}
		}

		return nil
	},
	// Another model of the same table writes the same row.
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
				if err := model.Update(ctx, &slim{ID: posts[i].ID}, db.Values{"status": pending}); err != nil {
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
				p := &posts[i]
				p = &post{ID: p.ID + 100}
				if err := gone(model.Delete(ctx, p)); err != nil {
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
				p := &posts[i]
				reseat(&p)
				if err := gone(model.Delete(ctx, p)); err != nil {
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
				p := &posts[i]
				*p = post{ID: p.ID + 100}
				if err := gone(model.Delete(ctx, &posts[i])); err != nil {
					return err
				}
			}
		}

		return nil
	},
	// A model may have its hook from a struct in it.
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
				if err := model.Create(ctx, &embedding{embedded{posts[i].ID}}); err != nil {
					return err
				}
			}
		}

		return nil
	},
	// CreateMany runs the hook of each note.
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
				if err := model.CreateMany(ctx, []reposted{{ID: posts[i].ID}}); err != nil {
					return err
				}
			}
		}

		return nil
	},
	// FirstOrCreate runs it too.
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
				if _, _, err := model.FirstOrCreate[reposted](ctx, db.Values{"id": posts[i].ID}, nil); err != nil {
					return err
				}
			}
		}

		return nil
	},
	// CreateRelated creates the last of its models.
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
				if err := model.CreateRelated(ctx, &owner{ID: 1}, &owned{ID: posts[i].ID, Status: pending}); err != nil {
					return err
				}
			}
		}

		return nil
	},
	// InsertMany creates rows without a hook.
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
				if err := model.InsertMany(ctx, []post{{ID: posts[i].ID, Status: pending}}); err != nil {
					return err
				}
			}
		}

		return nil
	},
	// SQL may create any row.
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
				if _, err := db.Exec(ctx, "insert into paged_posts values (?, 'pending', 0, null, 1)", posts[i].ID); err != nil {
					return err
				}
			}
		}

		return nil
	},
	// The other hooks may create a row as well.
	func(ctx, other context.Context, see func(int64)) error {
		for posts, err := range model.Query[post]().Chunk(ctx, 2) {
			if err != nil {
				return err
			}
			for i := range posts {
				see(posts[i].ID)
				if err := db.Table("paged_notes").Insert(ctx, db.Values{"id": posts[i].ID, "notified": false}); err != nil {
					return err
				}
				if err := model.Delete(ctx, &posts[i]); err != nil {
					return err
				}
				if err := model.Delete(ctx, &watched{ID: posts[i].ID}); err != nil {
					return err
				}
			}
		}

		return nil
	},
	// Update runs one.
	func(ctx, other context.Context, see func(int64)) error {
		for posts, err := range model.Query[post]().Chunk(ctx, 2) {
			if err != nil {
				return err
			}
			for i := range posts {
				see(posts[i].ID)
				if err := db.Table("paged_notes").Insert(ctx, db.Values{"id": posts[i].ID, "notified": false}); err != nil {
					return err
				}
				if err := model.Delete(ctx, &posts[i]); err != nil {
					return err
				}
				if err := model.Update(ctx, &watched{ID: posts[i].ID}, db.Values{"notified": true}); err != nil {
					return err
				}
			}
		}

		return nil
	},
	// So does Save.
	func(ctx, other context.Context, see func(int64)) error {
		for posts, err := range model.Query[post]().Chunk(ctx, 2) {
			if err != nil {
				return err
			}
			for i := range posts {
				see(posts[i].ID)
				if err := db.Table("paged_notes").Insert(ctx, db.Values{"id": posts[i].ID, "notified": false}); err != nil {
					return err
				}
				if err := model.Delete(ctx, &posts[i]); err != nil {
					return err
				}
				if err := model.Save(ctx, &watched{ID: posts[i].ID, Notified: true}); err != nil {
					return err
				}
			}
		}

		return nil
	},
	// A hook may put back the row that an update took out.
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
				if err := model.Create(ctx, &resetting{ID: posts[i].ID}); err != nil {
					return err
				}
			}
		}

		return nil
	},
	// A function of another package may hold a context.
	func(ctx, other context.Context, see func(int64)) error {
		elsewhere.Shared = ctx
		for posts, err := range model.Query[post]().Chunk(ctx, 2) {
			if err != nil {
				return err
			}
			for i := range posts {
				see(posts[i].ID)
				if err := model.Delete(ctx, &posts[i]); err != nil {
					return err
				}
				println(elsewhere.Restore(posts[i].ID))
			}
		}

		return nil
	},
	// An iterator of another package may write after each turn.
	func(ctx, other context.Context, see func(int64)) error {
		for posts, err := range model.Query[post]().Chunk(ctx, 2) {
			if err != nil {
				return err
			}
			for i := range posts {
				see(posts[i].ID)
				for range elsewhere.Undone(ctx, posts[i].ID) {
					if err := model.Delete(ctx, &posts[i]); err != nil {
						return err
					}
				}
			}
		}

		return nil
	},
	// fmt writes to what it is given.
	func(ctx, other context.Context, see func(int64)) error {
		out := &restorer{ctx}
		for posts, err := range model.Query[post]().Chunk(ctx, 2) {
			if err != nil {
				return err
			}
			for i := range posts {
				see(posts[i].ID)
				if err := model.Delete(ctx, &posts[i]); err != nil {
					return err
				}
				if _, err := fmt.Fprint(out, posts[i].ID); err != nil {
					return err
				}
			}
		}

		return nil
	},
	// A function that waits to send puts it back once the loop receives.
	func(ctx, other context.Context, see func(int64)) error {
		turn := make(chan error)
		go func() {
			for id := range int64(5) {
				turn <- nil
				turn <- reinsert(ctx, id+1)
			}
		}()
		for posts, err := range model.Query[post]().Chunk(ctx, 2) {
			if err != nil {
				return err
			}
			for i := range posts {
				see(posts[i].ID)
				if err := model.Delete(ctx, &posts[i]); err != nil {
					return err
				}
				<-turn
				if err := <-turn; err != nil {
					return err
				}
			}
		}

		return nil
	},
	// So does one that waits for a lock.
	func(ctx, other context.Context, see func(int64)) error {
		var deleted sync.Mutex
		var restored sync.WaitGroup
		for posts, err := range model.Query[post]().Chunk(ctx, 2) {
			if err != nil {
				return err
			}
			for i := range posts {
				see(posts[i].ID)
				deleted.Lock()
				restored.Go(func() {
					deleted.Lock()
					defer deleted.Unlock()
					if err := reinsert(ctx, posts[i].ID); err != nil {
						panic(err)
					}
				})
				if err := model.Delete(ctx, &posts[i]); err != nil {
					return err
				}
				deleted.Unlock()
				restored.Wait()
			}
		}

		return nil
	},
	// The second send waits until the row of the first is back.
	func(ctx, other context.Context, see func(int64)) error {
		ids := make(chan int64)
		defer close(ids)
		go func() {
			for id := range ids {
				if id > 0 {
					if err := reinsert(ctx, id); err != nil {
						panic(err)
					}
				}
			}
		}()
		for posts, err := range model.Query[post]().Chunk(ctx, 2) {
			if err != nil {
				return err
			}
			for i := range posts {
				see(posts[i].ID)
				if err := model.Delete(ctx, &posts[i]); err != nil {
					return err
				}
				ids <- posts[i].ID
				ids <- 0
			}
		}

		return nil
	},
	// A function of the standard library calls what it is given.
	func(ctx, other context.Context, see func(int64)) error {
		put := func(id int64) bool { return reinsert(ctx, id) == nil }
		for posts, err := range model.Query[post]().Chunk(ctx, 2) {
			if err != nil {
				return err
			}
			for i := range posts {
				see(posts[i].ID)
				if err := model.Delete(ctx, &posts[i]); err != nil {
					return err
				}
				println(slices.ContainsFunc([]int64{posts[i].ID}, put))
			}
		}

		return nil
	},
	// The step of a loop runs after its body.
	func(ctx, other context.Context, see func(int64)) error {
		for posts, err := range model.Query[post]().Chunk(ctx, 2) {
			if err != nil {
				return err
			}
			for i := 0; i < len(posts); i = next(ctx, i, posts[i].ID) {
				see(posts[i].ID)
				if err := model.Delete(ctx, &posts[i]); err != nil {
					return err
				}
			}
		}

		return nil
	},
}

// Missed skip rows too, but the analyzer can't be sure, so it is silent.
var Missed = []Loop{
	// A function that has the address may make the row another one, but this one doesn't.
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
	func(ctx, other context.Context, see func(int64)) error {
		for posts, err := range model.Query[post]().WhereEq("notified", false).Chunk(ctx, 2) {
			if err != nil {
				return err
			}
			for i := range posts {
				see(posts[i].ID)
				p := &posts[i]
				marked(p)
				if err := model.Update(ctx, p, db.Values{"notified": true}); err != nil {
					return err
				}
			}
		}

		return nil
	},
	// A Select may give the ID of another table's row, but this one doesn't.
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
		_ = model.Delete(shared, &posts[0]) // want `Chunk skips rows here, since this write takes rows out of its query, which moves the next page: range over ChunkByID`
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
	for posts, err := range model.Query[post]().WhereNull("seen_at").Chunk(ctx, 2) {
		if err != nil {
			return
		}
		_ = model.Update(ctx, &posts[0], db.Values{"seen_at": time.Now()})
		_ = model.Update(ctx, &posts[0], db.Values{"paged_posts.seen_at": nil})
	}
	for posts, err := range model.Query[post]().Chunk(ctx, 2) {
		if err != nil {
			return
		}
		p := &posts[0]
		for i := range posts {
			if i > 0 {
				_ = model.Delete(ctx, p)
			}
			p = &post{}
		}
	}
	for posts, err := range model.Query[post]().WhereNull("seen_at").Chunk(ctx, 2) {
		if err != nil {
			return
		}
		now := time.Now()
		*posts[0].SeenAt = now
		_ = model.Update(ctx, &posts[0], db.Values{"seen_at": now}) // want `^Chunk skips rows here, since this write takes rows out of its query, which moves the next page: range over ChunkByID$`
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

func remake(ctx context.Context, p *post) error { return model.Create(ctx, p) }

func remade(ctx context.Context, p *post) error { return remake(ctx, p) }

func reinsert(ctx context.Context, id int64) error {
	return db.Table("paged_posts").Insert(ctx, db.Values{"id": id, "status": "pending", "notified": false, "votes": 1})
}

func handled(ctx context.Context, id int64) error {
	insert := reinsert

	return insert(ctx, id)
}

// A restorer creates each post again whose ID is written to it, or asked for.
type restorer struct{ ctx context.Context }

func (r *restorer) Write(id []byte) (int, error) {
	n, err := strconv.ParseInt(string(id), 10, 64)
	if err != nil {
		return 0, err
	}

	return len(id), reinsert(r.ctx, n)
}

func (r *restorer) RoundTrip(req *http.Request) (*http.Response, error) {
	_, err := r.Write([]byte(filepath.Base(req.URL.Path)))

	return &http.Response{StatusCode: http.StatusOK, Body: http.NoBody}, err
}

// again answers the requests for posts://.
var again = &restorer{}

func init() { http.DefaultTransport.(*http.Transport).RegisterProtocol("posts", again) }

// started runs programs that may create the row again, and may end the loop. No test runs it.
func started(ctx context.Context) error {
	for posts, err := range model.Query[post]().Chunk(ctx, 2) {
		if err != nil {
			return err
		}
		_ = model.Delete(ctx, &posts[0])
		_, _ = os.StartProcess("/usr/bin/restore", []string{"restore", posts[0].Status}, &os.ProcAttr{})
	}
	for posts, err := range model.Query[post]().Chunk(ctx, 2) {
		if err != nil {
			return err
		}
		_ = model.Delete(ctx, &posts[0])
		_ = exec.Command("restore", posts[0].Status).Run()
	}
	for posts, err := range model.Query[post]().Chunk(ctx, 2) {
		if err != nil {
			return err
		}
		_ = model.Delete(ctx, &posts[0])
		if posts[0].Status == pending {
			os.Exit(0)
		}
	}

	return nil
}
