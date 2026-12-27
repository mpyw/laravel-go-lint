// Package held holds the cases of model.Update that are given a value which the model
// already holds. The framework leaves such a column as it is in the database, and says
// nothing. So the wants are in the analyzer's own words, and the oracle compares each
// case's row with its model after the call.
package held

import (
	"context"
	"database/sql"
	"database/sql/driver"
	"fmt"
	"strings"
	"time"

	"go.laravel.com/crypt"
	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/validation"
)

type (
	Status string

	// Stamp is embedded in a Post, so its field is one of the post's columns.
	Stamp struct{ Editor string }

	Post struct {
		model.Model
		Stamp

		ID          int64
		Title       string
		Slug        string
		Body        *string
		Votes       int64
		Status      Status
		Pinned      bool
		PublishedAt *time.Time
		EditedAt    time.Time
		Note        sql.NullString
		Code        Code
		Tags        db.JSON[[]string]
	}

	// A Code is an array, as an ID of 16 bytes is.
	Code [2]byte

	// A Stamped model has an updated_at, which each write sets.
	Stamped struct {
		ID        int64
		Title     string
		UpdatedAt time.Time
	}

	// Vault has a secret, which is written again when a previous key decrypted it.
	Vault struct {
		ID     int64
		Secret crypt.Encrypted[string]
		Name   validation.Sometimes[string]
	}

	// A Named model is written with a type parameter for its other fields.
	Named[T any] struct {
		ID    int64
		Title string
		Other T `db:"-"`
	}

	// A Labeled points to a value with a slice in it.
	Labeled struct {
		ID   int64
		Tags *db.JSON[[]string]
	}

	// Hooked has a hook that adds the column to the values.
	Hooked struct {
		ID    int64
		Title string
		Slug  string
	}

	Form struct {
		Title  string
		Text   string
		Slug   string
		Body   *string
		Status Status
		At     *time.Time
	}
)

func (c Code) Value() (driver.Value, error) { return string(c[:]), nil }

func (c *Code) Scan(value any) error {
	copy(c[:], fmt.Sprint(value))

	return nil
}

func (Stamped) TableName() string  { return "posts" }
func (Hooked) TableName() string   { return "posts" }
func (Named[T]) TableName() string { return "posts" }

func (h *Hooked) Updating(_ context.Context, values db.Values) error {
	values["title"] = h.Title

	return nil
}

var form = Form{Title: "new", Text: "new", Slug: "new-slug", Status: "done"}

// A Case changes a post that was read from the database.
type Case func(ctx context.Context, post *Post) error

// Same are the cases that give a field of the model for its own column.
var Same = []Case{
	func(ctx context.Context, post *Post) error {
		post.Title = form.Title

		return model.Update(ctx, post, db.Values{"title": post.Title}) // want `^model\.Update doesn't write title, since post\.Title already holds the new value: pass the new value to it, and remove the assignment to post\.Title$`
	},
	func(ctx context.Context, post *Post) error {
		post.Votes++
		if err := model.Update(ctx, post, db.Values{"votes": post.Votes}); err != nil { // want `model\.Update doesn't write votes, since post\.Votes already holds the new value: pass the new value to it, and remove the assignment to post\.Votes`
			return err
		}

		return nil
	},
	func(ctx context.Context, post *Post) error {
		post.Votes += 2
		err := model.Update(ctx, post, db.Values{
			"votes": (post.Votes), // want `model\.Update doesn't write votes, since post\.Votes already holds the new value: pass the new value to it, and remove the assignment to post\.Votes`
			"slug":  "other",
		})

		return err
	},
	func(ctx context.Context, given *Post) error {
		post := *given
		if form.Title != "" {
			post.Title = strings.ToUpper(form.Title)
		}
		err := model.Update(ctx, &post, map[string]any{"title": post.Title}) // want `model\.Update doesn't write title, since post\.Title already holds the new value: pass the new value to it, and remove the assignment to post\.Title`
		*given = post

		return err
	},
	func(ctx context.Context, given *Post) error {
		posts := []Post{*given}
		i := 0
		posts[i].Title = form.Title
		err := model.Update(ctx, &posts[i], db.Values{"title": posts[i].Title}) // want `model\.Update doesn't write title, since posts\[i\]\.Title already holds the new value: pass the new value to it, and remove the assignment to posts\[i\]\.Title`
		*given = posts[i]

		return err
	},
	func(ctx context.Context, post *Post) error {
		post.Editor = "Ada"

		return model.Update(ctx, post, db.Values{"editor": post.Editor}) // want `model\.Update doesn't write editor, since post\.Editor already holds the new value: pass the new value to it, and remove the assignment to post\.Editor`
	},
	func(ctx context.Context, post *Post) error {
		post.Title = strings.ToUpper(post.Title)

		return model.Update(ctx, post, db.Values{"title": post.Title}) // want `model\.Update doesn't write title, since post\.Title already holds the new value: pass the new value to it, and remove the assignment to post\.Title`
	},
	func(ctx context.Context, post *Post) error {
		post.Title = "none"
		if form.Title != "" {
			post.Title = form.Title
		}

		return model.Update(ctx, post, db.Values{"title": post.Title}) // want `model\.Update doesn't write title, since post\.Title already holds the new value: pass the new value to it, and remove the assignments to post\.Title`
	},
	// The second assignment reads the field, and so does the slug.
	func(ctx context.Context, post *Post) error {
		post.Votes = 1
		post.Votes++

		return model.Update(ctx, post, db.Values{"votes": post.Votes}) // want `model\.Update doesn't write votes, since post\.Votes already holds the new value$`
	},
	func(ctx context.Context, post *Post) error {
		post.Title = form.Title

		return model.Update(ctx, post, db.Values{
			"slug":  post.Title,
			"title": post.Title, // want `model\.Update doesn't write title, since post\.Title already holds the new value$`
		})
	},
	func(ctx context.Context, post *Post) error {
		post.EditedAt = time.Now()

		return model.Update(ctx, post, db.Values{"edited_at": post.EditedAt}) // want `model\.Update doesn't write edited_at, since post\.EditedAt already holds the new value: pass the new value to it, and remove the assignment to post\.EditedAt`
	},
	func(ctx context.Context, post *Post) error {
		post.Note = sql.NullString{String: "new", Valid: true}

		return model.Update(ctx, post, db.Values{"note": post.Note}) // want `model\.Update doesn't write note, since post\.Note already holds the new value: pass the new value to it, and remove the assignment to post\.Note`
	},
	func(ctx context.Context, post *Post) error {
		post.Code = Code{'b', 'b'}

		return model.Update(ctx, post, db.Values{"code": post.Code}) // want `model\.Update doesn't write code, since post\.Code already holds the new value: pass the new value to it, and remove the assignment to post\.Code`
	},
	// Two nil pointers share nothing.
	func(ctx context.Context, post *Post) error {
		post.Body = nil

		return model.Update(ctx, post, db.Values{"body": post.Body}) // want `model\.Update doesn't write body, since post\.Body already holds the new value: pass the new value to it, and remove the assignment to post\.Body`
	},
	// A change of the assignment alone would give the slug of the old title.
	func(ctx context.Context, post *Post) error {
		post.Title = form.Title
		post.Slug = strings.ToLower(post.Title)

		return model.Update(ctx, post, db.Values{"title": post.Title}) // want `^model\.Update doesn't write title, since post\.Title already holds the new value$`
	},
	// The function may read the title.
	func(ctx context.Context, post *Post) error {
		post.Title = form.Title
		if err := check(post); err != nil {
			return err
		}

		return model.Update(ctx, post, db.Values{"title": post.Title}) // want `model\.Update doesn't write title, since post\.Title already holds the new value$`
	},
	// The title was changed elsewhere.
	func(ctx context.Context, post *Post) error {
		rename(post)

		return model.Update(ctx, post, db.Values{"title": post.Title}) // want `model\.Update doesn't write title, since post\.Title is the value that the model already has$`
	},
	func(ctx context.Context, post *Post) error {
		*post = Post{Model: post.Model, ID: post.ID, Title: form.Title}

		return model.Update(ctx, post, db.Values{"title": post.Title}) // want `model\.Update doesn't write title, since post\.Title is the value that the model already has$`
	},
}

func check(*Post) error { return nil }

func change(post *Post) error {
	post.Title = "changed"

	return nil
}

func write(ctx context.Context, post *Post, values db.Values) error {
	_, err := model.Query[Post]().WhereEq("id", post.ID).Update(ctx, values)

	return err
}

var count int

// next gives another text each time.
func next() string {
	count++

	return strings.Repeat("n", count)
}

func rename(post *Post) { post.Title = "renamed" }

// Before are the cases that give a value which the statements before put into the field.
var Before = []Case{
	// The field points to the value.
	func(ctx context.Context, post *Post) error {
		post.Body = &form.Text

		return model.Update(ctx, post, db.Values{"body": form.Text}) // want `^model\.Update doesn't write body, since post\.Body already holds the new value: remove the assignment to post\.Body$`
	},
	func(ctx context.Context, post *Post) error {
		now := time.Now()
		post.PublishedAt, post.Slug = (&now), "x"

		return model.Update(ctx, post, db.Values{"published_at": now}) // want `^model\.Update doesn't write published_at, since post\.PublishedAt already holds the new value: remove the assignment to post\.PublishedAt$`
	},
	func(ctx context.Context, post *Post) error {
		post.Title = form.Title

		return model.Update(ctx, post, db.Values{"title": form.Title}) // want `^model\.Update doesn't write title, since post\.Title already holds the new value: remove the assignment to post\.Title$`
	},
	func(ctx context.Context, post *Post) error {
		post.Title = form.Title
		post.Status = "done"
		if err := model.Update(ctx, post, db.Values{
			"title":  form.Title, // want `model\.Update doesn't write title, since post\.Title already holds the new value: remove the assignment to post\.Title`
			"status": "done",     // want `model\.Update doesn't write status, since post\.Status already holds the new value: remove the assignment to post\.Status`
		}); err != nil {
			return err
		}

		return nil
	},
	func(ctx context.Context, post *Post) error {
		now := time.Now()
		post.Title, post.PublishedAt = "x", &now
		err := model.Update(ctx, post, db.Values{"title": "x"}) // want `model\.Update doesn't write title, since post\.Title already holds the new value: remove the assignment to post\.Title`

		return err
	},
	func(ctx context.Context, post *Post) error {
		post.Title = form.Title
		post.Slug = post.Title
		_ = model.Update(ctx, post, db.Values{"title": form.Title}) // want `model\.Update doesn't write title, since post\.Title already holds the new value$`

		return nil
	},
	func(ctx context.Context, post *Post) error {
		post.PublishedAt = nil

		return model.Update(ctx, post, db.Values{"published_at": nil}) // want `model\.Update doesn't write published_at, since post\.PublishedAt already holds the new value: remove the assignment to post\.PublishedAt`
	},
	func(ctx context.Context, post *Post) error {
		post.PublishedAt = nil

		return model.Update(ctx, post, db.Values{"published_at": post.PublishedAt}) // want `model\.Update doesn't write published_at, since post\.PublishedAt already holds the new value: pass the new value to it, and remove the assignment to post\.PublishedAt`
	},
	func(ctx context.Context, post *Post) error {
		post.PublishedAt = nil

		return model.Update(ctx, post, db.Values{"title": form.Title, "published_at": post.PublishedAt}) // want `model\.Update doesn't write published_at, since post\.PublishedAt already holds the new value: pass the new value to it, and remove the assignment to post\.PublishedAt`
	},
	func(ctx context.Context, post *Post) error {
		post.Body = nil

		return model.Update(ctx, post, db.Values{"body": nil}) // want `model\.Update doesn't write body, since post\.Body already holds the new value: remove the assignment to post\.Body`
	},
	func(ctx context.Context, post *Post) error {
		post.Title = "first"
		post.Title = form.Title

		return model.Update(ctx, post, db.Values{"title": form.Title}) // want `model\.Update doesn't write title, since post\.Title already holds the new value$`
	},
	func(ctx context.Context, post *Post) error {
		post.Title = form.Title
		if model.Update(ctx, post, db.Values{"title": form.Title}) != nil { // want `model\.Update doesn't write title, since post\.Title already holds the new value: remove the assignment to post\.Title`
			return nil
		}

		return nil
	},
	func(ctx context.Context, post *Post) error {
		switch {
		case form.Title != "":
			post.Title = form.Title

			return model.Update(ctx, post, db.Values{"title": form.Title}) // want `model\.Update doesn't write title, since post\.Title already holds the new value: remove the assignment to post\.Title`
		}

		return nil
	},
}

// Written are the cases that write what they are given.
var Written = []Case{
	func(ctx context.Context, post *Post) error {
		return model.Update(ctx, post, db.Values{"body": form.Text})
	},
	// The field points to another value than the one that is given.
	func(ctx context.Context, post *Post) error {
		post.Body = &form.Slug

		return model.Update(ctx, post, db.Values{"body": form.Text})
	},
	func(ctx context.Context, post *Post) error {
		return model.Update(ctx, post, db.Values{"title": form.Title})
	},
	// The fix of the first case of Same.
	func(ctx context.Context, post *Post) error {
		title := form.Title

		return model.Update(ctx, post, db.Values{"title": title})
	},
	// Another field, or another post's.
	func(ctx context.Context, post *Post) error {
		return model.Update(ctx, post, db.Values{"slug": post.Title})
	},
	func(ctx context.Context, post *Post) error {
		other := Post{Title: "other"}

		return model.Update(ctx, post, db.Values{"title": other.Title})
	},
	func(ctx context.Context, post *Post) error {
		return model.Update(ctx, post, db.Values{"title": post.Title + "!"})
	},
	// The field holds another value than the one before.
	func(ctx context.Context, post *Post) error {
		post.Title = form.Slug

		return model.Update(ctx, post, db.Values{"title": form.Title})
	},
	func(ctx context.Context, post *Post) error {
		post.Title = form.Title
		post.Title = "last"

		return model.Update(ctx, post, db.Values{"title": form.Title})
	},
	func(ctx context.Context, post *Post) error {
		title := "a"
		post.Title = title
		title = "b"

		return model.Update(ctx, post, db.Values{"title": title})
	},
	func(ctx context.Context, post *Post) error {
		post.Title += form.Title

		return model.Update(ctx, post, db.Values{"title": form.Title})
	},
	func(ctx context.Context, post *Post) error {
		post.Title = next()

		return model.Update(ctx, post, db.Values{"title": next()})
	},
	func(ctx context.Context, post *Post) error {
		post.Title = post.Slug
		post.Slug = "x"

		return model.Update(ctx, post, db.Values{"title": post.Slug, "slug": "y"})
	},
	func(ctx context.Context, post *Post) error {
		column := "slug"

		return model.Update(ctx, post, db.Values{column: post.Title})
	},
	func(ctx context.Context, post *Post) error {
		sent := form
		post.Title = sent.Title
		sent.Title = "changed"

		return model.Update(ctx, post, db.Values{"title": sent.Title})
	},
	func(ctx context.Context, post *Post) error {
		titles := make(chan string, 2)
		titles <- "first"
		titles <- "second"
		post.Title = <-titles

		return model.Update(ctx, post, db.Values{"title": <-titles})
	},
	func(ctx context.Context, post *Post) error {
		post.Title = form.Title

		return write(ctx, post, db.Values{"title": post.Title})
	},
	// The condition changes the title after the assignment.
	func(ctx context.Context, post *Post) error {
		post.Title = form.Title
		if err := change(post); err != nil {
			return err
		} else if err := model.Update(ctx, post, db.Values{"title": form.Title}); err != nil {
			return err
		}

		return nil
	},
	func(ctx context.Context, post *Post) error {
		post.Title = form.Title
		if change(post) != nil {
			return nil
		} else if err := model.Update(ctx, post, db.Values{"title": form.Title}); err != nil {
			return err
		}

		return nil
	},
	func(ctx context.Context, post *Post) error {
		post.Title = form.Title
		if err := change(post); err != nil || model.Update(ctx, post, db.Values{"title": form.Title}) != nil {
			return err
		}

		return nil
	},
	// The values are read before the model changes.
	func(ctx context.Context, post *Post) error {
		func() {
			defer model.Update(ctx, post, db.Values{"title": post.Title + "!"})
			post.Title = "new"
		}()

		return nil
	},
	// The value shares memory with the field, so the field would hide a change of it too.
	func(ctx context.Context, post *Post) error {
		body := "new"
		post.Body = &body

		return model.Update(ctx, post, db.Values{"body": post.Body})
	},
	func(ctx context.Context, post *Post) error {
		now := time.Now()
		post.PublishedAt = &now

		return model.Update(ctx, post, db.Values{"published_at": post.PublishedAt})
	},
	func(ctx context.Context, post *Post) error {
		post.PublishedAt = new(time.Now())

		return model.Update(ctx, post, db.Values{"published_at": post.PublishedAt})
	},
	func(ctx context.Context, post *Post) error {
		body := "new"
		post.Body = &body

		return model.Update(ctx, post, db.Values{"body": &body})
	},
	func(ctx context.Context, post *Post) error {
		post.Tags = db.JSON[[]string]{V: []string{"new"}}

		return model.Update(ctx, post, db.Values{"tags": post.Tags})
	},
	// Save writes each field.
	func(ctx context.Context, post *Post) error {
		post.Title = form.Title

		return model.Save(ctx, post)
	},
	// An expression is always written.
	func(ctx context.Context, post *Post) error {
		return model.Update(ctx, post, db.Values{"votes": db.Raw("votes + 1")})
	},
	// A query has no model to compare with.
	func(ctx context.Context, post *Post) error {
		post.Title = form.Title
		_, err := model.Query[Post]().WhereEq("id", post.ID).Update(ctx, db.Values{"title": post.Title})

		return err
	},
}

var slugs = map[string]string{"first": "a"}

// Unsure are the cases without a report that lose their value: the analyzer doesn't
// follow the values, or what an if or a call does before.
var Unsure = []Case{
	func(ctx context.Context, post *Post) error {
		post.Title = form.Title
		values := db.Values{"title": post.Title}

		return model.Update(ctx, post, values)
	},
	func(ctx context.Context, post *Post) error {
		post.Title = form.Title
		if form.Slug != "" {
			return model.Update(ctx, post, db.Values{"title": form.Title})
		}

		return nil
	},
	func(ctx context.Context, post *Post) error {
		post.Title = form.Title
		_ = check(nil)

		return model.Update(ctx, post, db.Values{"title": form.Title})
	},
	// The map gives both fields.
	func(ctx context.Context, post *Post) error {
		post.Slug, post.Pinned = slugs["first"]

		return model.Update(ctx, post, db.Values{"pinned": true})
	},
	func(ctx context.Context, post *Post) error {
		post.Title = form.Title
		post.Slug = next()

		return model.Update(ctx, post, db.Values{"title": form.Title})
	},
	func(ctx context.Context, post *Post) error {
		post.Title = form.Title
		for err := model.Update(ctx, post, db.Values{"title": form.Title}); err != nil; {
			return err
		}

		return nil
	},
	func(ctx context.Context, post *Post) error {
		post.Title = form.Title
		switch {
		case model.Update(ctx, post, db.Values{"title": form.Title}) == nil:
		}

		return nil
	},
	func(ctx context.Context, post *Post) error {
		post.Title = form.Title

		return model.Update(given(ctx, post))
	},
	func(ctx context.Context, post *Post) error {
		post.Title = form.Title

		return model.Update(ctx, itself(post), db.Values{"title": itself(post).Title})
	},
}

func given(ctx context.Context, post *Post) (context.Context, *Post, db.Values) {
	return ctx, post, db.Values{"title": post.Title}
}

func itself(post *Post) *Post { return post }

// Deferred reads the title before the function changes it, so the row keeps the old one.
func Deferred(ctx context.Context, post *Post) {
	defer model.Update(ctx, post, db.Values{"title": post.Title})
	go model.Update(ctx, post, db.Values{"title": post.Title})
	post.Title = "new"
}

var (
	shared = &Post{ID: 1}
	// The call isn't in a statement. It never runs, since the package is imported without an
	// application.
	never bool
	_     = never && model.Update(context.Background(), shared, db.Values{"title": form.Title}) == nil
)

func (p *Post) name() string { return p.Title }

// Method gives a method, which isn't a value that a field holds.
func Method(ctx context.Context, post *Post) error {
	return model.Update(ctx, post, db.Values{"title": post.name})
}

// Generic updates a model that isn't known.
func Generic[T any, P interface{ *Post }](ctx context.Context, m *T, post P, named *Named[T]) error {
	_ = model.Update(ctx, m, db.Values{"title": m})
	_ = model.Update(ctx, post, db.Values{"title": post})

	return model.Update(ctx, named, db.Values{"title": named.Title}) // want `model\.Update doesn't write title, since named\.Title is the value that the model already has$`
}

// Secrets writes a secret again, which moves it to the current key.
func Secrets(ctx context.Context, vault *Vault) error {
	return model.Update(ctx, vault, db.Values{"secret": vault.Secret, "name": vault.Name})
}

// Hooks updates a model whose hook writes the title.
func Hooks(ctx context.Context, h *Hooked) error {
	h.Title = "hooked"

	return model.Update(ctx, h, db.Values{"title": h.Title, "slug": "other"})
}

// Dates gives an updated_at that the model holds, which is written once another value is.
func Dates(ctx context.Context, post *Stamped, at time.Time) error {
	post.UpdatedAt = at

	return model.Update(ctx, post, db.Values{"title": "new", "updated_at": post.UpdatedAt})
}

// Date gives it alone.
func Date(ctx context.Context, post *Stamped, at time.Time) error {
	post.UpdatedAt = at

	return model.Update(ctx, post, db.Values{"updated_at": post.UpdatedAt}) // want `^model\.Update doesn't write updated_at, since post\.UpdatedAt already holds the new value: pass at to it, and remove the assignment to post\.UpdatedAt$`
}

// Labels writes the column, since the new pointer shares the slice of the old one.
func Labels(ctx context.Context, post *Labeled, tags db.JSON[[]string]) error {
	post.Tags = &tags

	return model.Update(ctx, post, db.Values{"tags": tags})
}
