// Package held holds the cases of model.Update that are given a value which the model
// already holds. The framework leaves such a column as it is in the database, and says
// nothing. So the wants are in the analyzer's own words, and the oracle compares each
// case's row with its model after the call.
package held

import (
	"context"
	"strings"
	"time"

	"go.laravel.com/crypt"
	"go.laravel.com/db"
	"go.laravel.com/model"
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
		PublishedAt *time.Time
	}

	// Vault has a secret, which is written again when a previous key decrypted it.
	Vault struct {
		ID     int64
		Secret crypt.Encrypted[string]
	}

	// Hooked has a hook that adds the column to the values.
	Hooked struct {
		ID    int64
		Title string
		Slug  string
	}

	Form struct {
		Title  string
		Slug   string
		Body   *string
		Status Status
	}
)

func (Hooked) TableName() string { return "posts" }

func (h *Hooked) Updating(_ context.Context, values db.Values) error {
	values["title"] = h.Title

	return nil
}

var form = Form{Title: "new", Slug: "new-slug", Status: "done"}

// A Case changes a post that was read from the database.
type Case func(ctx context.Context, post *Post) error

// Same are the cases that give a field of the model for its own column.
var Same = []Case{
	func(ctx context.Context, post *Post) error {
		post.Title = form.Title

		return model.Update(ctx, post, db.Values{"title": post.Title}) // want `^model\.Update leaves title as it is in the database, since it compares post\.Title with itself: assign the new value to a variable instead of post\.Title, and give model\.Update the variable$`
	},
	func(ctx context.Context, post *Post) error {
		post.Votes++
		if err := model.Update(ctx, post, db.Values{"votes": post.Votes}); err != nil { // want `leaves votes as it is in the database, since it compares post\.Votes with itself: assign the new value to a variable`
			return err
		}

		return nil
	},
	func(ctx context.Context, post *Post) error {
		post.Votes += 2
		err := model.Update(ctx, post, db.Values{
			"votes": (post.Votes), // want `leaves votes as it is`
			"slug":  "other",
		})

		return err
	},
	func(ctx context.Context, given *Post) error {
		post := *given
		if form.Title != "" {
			post.Title = strings.ToUpper(form.Title)
		}
		err := model.Update(ctx, &post, map[string]any{"title": post.Title}) // want `compares post\.Title with itself: assign`
		*given = post

		return err
	},
	func(ctx context.Context, given *Post) error {
		posts := []Post{*given}
		i := 0
		posts[i].Title = form.Title
		err := model.Update(ctx, &posts[i], db.Values{"title": posts[i].Title}) // want `compares posts\[i\]\.Title with itself: assign`
		*given = posts[i]

		return err
	},
	func(ctx context.Context, post *Post) error {
		post.Editor = "Ada"

		return model.Update(ctx, post, db.Values{"editor": post.Editor}) // want `leaves editor as it is in the database, since it compares post\.Editor with itself: assign`
	},
	func(ctx context.Context, post *Post) error {
		body := "new"
		post.Body = &body

		return model.Update(ctx, post, db.Values{"body": post.Body}) // want `leaves body as it is in the database, since it compares post\.Body with itself: assign`
	},
	// A change of the assignment alone would give the slug of the old title.
	func(ctx context.Context, post *Post) error {
		post.Title = form.Title
		post.Slug = strings.ToLower(post.Title)

		return model.Update(ctx, post, db.Values{"title": post.Title}) // want `^model\.Update leaves title as it is in the database, since it compares post\.Title with itself$`
	},
	// The function may read the title.
	func(ctx context.Context, post *Post) error {
		post.Title = form.Title
		if err := check(post); err != nil {
			return err
		}

		return model.Update(ctx, post, db.Values{"title": post.Title}) // want `compares post\.Title with itself$`
	},
	// The title was changed elsewhere.
	func(ctx context.Context, post *Post) error {
		rename(post)

		return model.Update(ctx, post, db.Values{"title": post.Title}) // want `compares post\.Title with itself$`
	},
	func(ctx context.Context, post *Post) error {
		*post = Post{Model: post.Model, ID: post.ID, Title: form.Title}

		return model.Update(ctx, post, db.Values{"title": post.Title}) // want `compares post\.Title with itself$`
	},
}

func check(*Post) error { return nil }

func rename(post *Post) { post.Title = "renamed" }

// Before are the cases that give a value which the statements before put into the field.
var Before = []Case{
	func(ctx context.Context, post *Post) error {
		post.Title = form.Title

		return model.Update(ctx, post, db.Values{"title": form.Title}) // want `^model\.Update leaves title as it is in the database, since post\.Title already holds this value: remove the assignment to post\.Title$`
	},
	func(ctx context.Context, post *Post) error {
		post.Title = form.Title
		post.Status = "done"
		if err := model.Update(ctx, post, db.Values{
			"title":  form.Title, // want `since post\.Title already holds this value: remove`
			"status": "done",     // want `since post\.Status already holds this value: remove`
		}); err != nil {
			return err
		}

		return nil
	},
	func(ctx context.Context, post *Post) error {
		now := time.Now()
		post.Title, post.PublishedAt = "x", &now
		err := model.Update(ctx, post, db.Values{"title": "x"}) // want `since post\.Title already holds this value: remove`

		return err
	},
	func(ctx context.Context, post *Post) error {
		post.Title = form.Title
		post.Slug = post.Title
		_ = model.Update(ctx, post, db.Values{"title": form.Title}) // want `since post\.Title already holds this value$`

		return nil
	},
}

// Written are the cases that write what they are given.
var Written = []Case{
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
}

// Secrets writes a secret again, which moves it to the current key.
func Secrets(ctx context.Context, vault *Vault) error {
	return model.Update(ctx, vault, db.Values{"secret": vault.Secret})
}

// Hooks updates a model whose hook writes the title.
func Hooks(ctx context.Context, h *Hooked) error {
	h.Title = "hooked"

	return model.Update(ctx, h, db.Values{"title": h.Title, "slug": "other"})
}
