// Package requested holds the cases of a request that is read into a model, which a function
// of the model package then writes. The framework says nothing when the request has an
// ID, so the wants are in the analyzer's own words. The oracle sends one with an ID.
package requested

import (
	"context"
	"encoding/json"

	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"example.com/app/model/requested/models"
)

type (
	Post struct {
		model.Model

		ID       int64  `json:"id"`
		Title    string `json:"title"`
		ThreadID int64  `json:"-"`
	}

	Thread struct {
		ID    int64
		Posts []Post `model:"has_many"`
	}

	// Plain has the name of its field in JSON.
	Plain struct {
		ID    int64
		Title string `json:"title"`
	}

	// Based has the ID of another struct.
	Based struct {
		Base
		Title string `json:"title"`
	}

	Base struct {
		ID int64 `json:"id"`
	}

	// Hidden has an ID that no request can set.
	Hidden struct {
		ID    int64  `json:"-"`
		Title string `json:"title"`
	}

	// Keyed is a post whose clients choose the ID on purpose, as they can with a UUID.
	Keyed struct {
		ID    string `json:"id"`
		Title string `json:"title"`
	}

	// Numbered sets its ID itself.
	Numbered struct {
		ID    int64  `json:"id"`
		Title string `json:"title"`
	}

	// Locked has a check of its own field, which a new struct wouldn't have.
	Locked struct {
		ID    int64  `json:"id"`
		Title string `json:"title"`
		Shut  bool   `db:"-" json:"-"`
	}

	// Decoded reads itself, and no ID.
	Decoded struct {
		ID    int64
		Title string
	}

	StorePost struct {
		Title string `json:"title"`
	}
)

func (Hidden) TableName() string   { return "posts" }
func (Locked) TableName() string   { return "posts" }
func (Decoded) TableName() string  { return "posts" }
func (Plain) TableName() string    { return "posts" }
func (Numbered) TableName() string { return "posts" }

func (n *Numbered) Creating(context.Context) error {
	n.ID = 0

	return nil
}

func (l *Locked) Authorize(*web.Request) error {
	if l.Shut {
		return context.Canceled
	}

	return nil
}

func (d *Decoded) UnmarshalJSON(text []byte) error {
	var in struct {
		Title string `json:"title"`
	}
	err := json.Unmarshal(text, &in)
	d.Title = in.Title

	return err
}

// A Case handles a request whose input is {"id": 7, "ID": 7, "title": "sent"}.
type Case func(r *web.Request) error

// Created are the cases that store a new model.
var Created = []Case{
	func(r *web.Request) error {
		post, err := r.Validate[Post]() // want `^a request can choose the ID of the new requested\.Post, since Validate reads "id" into it: read the request into a struct with only the fields that it may set, and copy them$`
		if err != nil {
			return err
		}

		return model.Create(r, &post)
	},
	func(r *web.Request) error {
		post, err := r.Bind[Post]() // want `a request can choose the ID of the new requested\.Post, since Bind reads "id" into it: read the request into a struct with only the fields that it may set, and copy them`
		if err != nil {
			return err
		}
		post.Title += "!"
		if err := model.Create(r, &post); err != nil {
			return err
		}
		_ = post.ID

		return nil
	},
	func(r *web.Request) error {
		post, err := r.JSON[Post]() // want `since JSON reads "id"`
		if err != nil {
			return err
		}

		return db.Transaction(r, func(ctx context.Context) error { return model.Create(ctx, &post) })
	},
	func(r *web.Request) error {
		var post Post
		if err := r.ValidateInto(&post, rule.Field(&post.Title, rule.Required)); err != nil { // want `since ValidateInto reads "id"`
			return err
		}

		return model.Create(r, &post)
	},
	func(r *web.Request) error {
		post := Post{Title: "default"}
		if err := r.BindInto(&post); err != nil { // want `since BindInto reads "id"`
			return err
		}

		return model.Create(r, &post)
	},
	func(r *web.Request) error {
		post := new(Post)
		if err := r.JSONInto(post); err != nil { // want `a request can choose the ID of the new requested\.Post, since JSONInto reads "id" into it: read the request into a struct with only the fields that it may set, filled from the requested\.Post first, and copy them back$`
			return err
		}

		return model.Create(r, post)
	},
	func(r *web.Request) error {
		var post Post
		if err := r.BindInto(&post); err != nil { // want `since BindInto reads "id"`
			return err
		}
		_ = web.JSON(&post)
		err := model.Create(r, &post)
		post, _ = model.Find[Post](r, 1)

		return err
	},
	func(r *web.Request) error {
		post := &Post{}
		if err := r.BindInto(post); err != nil { // want `since BindInto reads "id"`
			return err
		}

		return model.Create(r, post)
	},
	func(r *web.Request) error {
		var post Post
		if err := (*web.Request).ValidateIntoBag(r, "post", &post, rule.Field(&post.Title, rule.Required)); err != nil { // want `since ValidateIntoBag reads "id"`
			return err
		}

		return model.Create(r, &post)
	},
	func(r *web.Request) error {
		thread, err := model.Find[Thread](r, 1)
		if err != nil {
			return err
		}
		post, err := r.Bind[Post]() // want `a request can choose the ID of the new requested\.Post, since Bind reads "id" into it: read the request into a struct with only the fields that it may set, and copy them`
		if err != nil {
			return err
		}

		return model.CreateRelated(r, &thread, &post)
	},
	func(r *web.Request) error {
		post, err := r.Bind[Plain]() // want `a request can choose the ID of the new requested\.Plain, since Bind reads "ID" into it: read the request into a struct with only the fields that it may set, and copy them`
		if err != nil {
			return err
		}

		return model.Create(r, &post)
	},
	func(r *web.Request) error {
		memo, err := r.Validate[models.Memo]() // want `it may set, with the Rules method of models\.Memo, and copy them`
		if err != nil {
			return err
		}

		return model.Create(r, &memo)
	},
	// Bind calls no method of the model, so its rule keeps no ID out.
	func(r *web.Request) error {
		note, err := r.Bind[models.Note]() // want `a request can choose the ID of the new models\.Note, since Bind reads "id" into it: read the request into a struct with only the fields that it may set, and copy them$`
		if err != nil {
			return err
		}

		return model.Create(r, &note)
	},
	// The rules have to move with the fields, and so does who may send them.
	func(r *web.Request) error {
		page, err := r.ValidateIn[models.Page]("page") // want `a request can choose the ID of the new models\.Page, since ValidateIn reads "id" into it: read the request into a struct with only the fields that it may set, with the Authorize and Rules methods of models\.Page, and copy them$`
		if err != nil {
			return err
		}

		return model.Create(r, &page)
	},
}

// Loaded are the cases that change a model from the database.
var Loaded = []Case{
	func(r *web.Request) error {
		post, err := model.Find[Post](r, 1)
		if err != nil {
			return err
		}
		if err := r.ValidateInto(&post, rule.Field(&post.Title, rule.Required)); err != nil { // want `^a request can overwrite any requested\.Post, since ValidateInto reads "id" into the one that model\.Save writes: read the request into a struct with only the fields that it may set, and copy them$`
			return err
		}

		return model.Save(r, &post)
	},
	func(r *web.Request) error {
		post, err := model.Query[Post]().WhereEq("id", 1).First(r)
		if err != nil {
			return err
		}
		if err := r.BindInto(&post); err != nil { // want `a request can overwrite any requested\.Post, since BindInto reads "id" into the one that model\.Update writes: read the request into a struct with only the fields that it may set, and copy them`
			return err
		}

		return model.Update(r, &post, db.Values{"title": "sent"[:3]})
	},
	func(r *web.Request) error {
		post, err := model.Find[Post](r, 1)
		if err != nil {
			return err
		}
		if err := r.JSONInto(&post); err != nil { // want `a request can delete any requested\.Post, since JSONInto reads "id" into the one that model\.Delete deletes: read the request into a struct with only the fields that it may set, filled from the requested\.Post first, and copy them back`
			return err
		}

		return model.Delete(r, &post)
	},
}

// Guarded has a report without a fix: Authorize reads what the loaded model holds, which a
// new struct doesn't.
var Guarded = []Case{
	func(r *web.Request) error {
		post, err := model.Find[Locked](r, 1)
		if err != nil {
			return err
		}
		if err := r.ValidateInto(&post); err != nil { // want `^a request can overwrite any requested\.Locked, since ValidateInto reads "id" into the one that model\.Save writes$`
			return err
		}

		return model.Save(r, &post)
	},
	// The two are in one branch, and the other one returns.
	func(r *web.Request) error {
		post, err := model.Find[Post](r, 1)
		if err != nil {
			return err
		}
		switch r.Method {
		case "GET":
			return nil
		default:
			if err := r.BindInto(&post); err != nil { // want `a request can overwrite any requested\.Post, since BindInto reads "id" into the one that model\.Save writes: read the request into a struct with only the fields that it may set, and copy them`
				return err
			}

			return model.Save(r, &post)
		}
	},
}

// Partial are the cases of a request without a title, which has to stay as it is.
var Partial = []Case{
	// The fix of the last case of Loaded, but for the delete.
	func(r *web.Request) error {
		post, err := model.Find[Post](r, 1)
		if err != nil {
			return err
		}
		form := StorePost{Title: post.Title}
		if err := r.JSONInto(&form); err != nil {
			return err
		}
		post.Title = form.Title

		return model.Save(r, &post)
	},
}

// Reloaded reads a model into a variable that was declared before.
var Reloaded = []Case{
	func(r *web.Request) error {
		var post Post
		var err error
		if post, err = model.Find[Post](r, 1); err != nil {
			return err
		}
		if err := r.BindInto(&post); err != nil { // want `a request can overwrite any requested\.Post, since BindInto reads "id" into the one that model\.Save writes: read the request into a struct with only the fields that it may set, and copy them`
			return err
		}

		return model.Save(r, &post)
	},
}

// Safe are the cases that don't take the ID of the request.
var Safe = []Case{
	// The fix of the first case of Created.
	func(r *web.Request) error {
		form, err := r.Validate[StorePost]()
		if err != nil {
			return err
		}
		post := Post{Title: form.Title}

		return model.Create(r, &post)
	},
	// The fix of the first case of Loaded.
	func(r *web.Request) error {
		post, err := model.Find[Post](r, 1)
		if err != nil {
			return err
		}
		form, err := r.Validate[StorePost]()
		if err != nil {
			return err
		}
		post.Title = form.Title

		return model.Save(r, &post)
	},
	func(r *web.Request) error {
		post, err := r.Validate[Post]()
		if err != nil {
			return err
		}
		post.ID = 0

		return model.Create(r, &post)
	},
	func(r *web.Request) error {
		post, err := r.Validate[Hidden]()
		if err != nil {
			return err
		}

		return model.Create(r, &post)
	},
	func(r *web.Request) error {
		post, err := r.Validate[Numbered]()
		if err != nil {
			return err
		}

		return model.Create(r, &post)
	},
	func(r *web.Request) error {
		post, err := r.JSON[Decoded]()
		if err != nil {
			return err
		}

		return model.Create(r, &post)
	},
	// It compares the IDs.
	func(r *web.Request) error {
		post, err := model.Find[Post](r, 1)
		if err != nil {
			return err
		}
		loaded := post
		if err := r.BindInto(&post); err != nil {
			return err
		}
		if !model.Is(&post, &loaded) {
			return context.Canceled
		}

		return model.Save(r, &post)
	},
	func(r *web.Request) error {
		note, err := r.Validate[models.Note]()
		if err != nil {
			return err
		}

		return model.Create(r, &note)
	},
	func(r *web.Request) error {
		post, err := r.Validate[Post]()
		if err != nil {
			return err
		}
		clean(&post)

		return model.Create(r, &post)
	},
	func(r *web.Request) error {
		post, err := r.Validate[Post]()
		if err != nil {
			return err
		}
		post = Post{Title: post.Title}

		return model.Create(r, &post)
	},
	func(r *web.Request) error {
		post, err := r.Validate[Post]()
		if err != nil {
			return err
		}
		post.clean()

		return model.Create(r, &post)
	},
	// Another model is stored.
	func(r *web.Request) error {
		sent, err := r.Validate[Post]()
		if err != nil {
			return err
		}
		post := Post{Title: sent.Title}

		return model.Create(r, &post)
	},
}

func clean(post *Post) { post.ID = 0 }

func (p *Post) clean() { p.ID = 0 }

// Unsure are the cases without a report in which the request may choose the ID on
// purpose, or in which the analyzer doesn't know where the model comes from.
var Unsure = []Case{
	func(r *web.Request) error {
		post, err := r.Validate[Keyed]()
		if err != nil {
			return err
		}

		return model.Create(r, &post)
	},
	// The ID of the request says which row to save.
	func(r *web.Request) error {
		post, err := r.Validate[Post]()
		if err != nil {
			return err
		}

		return model.Save(r, &post)
	},
	func(r *web.Request) error {
		return save(r, &Post{ID: 1})
	},
	func(r *web.Request) error {
		post, err := r.Validate[Based]()
		if err != nil {
			return err
		}

		return model.Create(r, &post)
	},
	func(r *web.Request) error {
		sent := Post{}
		post := Post(sent)
		if err := r.BindInto(&post); err != nil {
			return err
		}

		return model.Create(r, &post)
	},
	func(r *web.Request) error {
		sent := Post{}
		post := sent
		if err := r.BindInto(&post); err != nil {
			return err
		}

		return model.Create(r, &post)
	},
	func(r *web.Request) error {
		values, err := r.Bind[map[string]any]()
		if err != nil {
			return err
		}
		_, err = model.Query[Post]().Update(r, values)

		return err
	},
	func(r *web.Request) error {
		_, err := r.Bind[Post]()
		if err != nil {
			return err
		}
		if err := r.BindInto(blank()); err != nil {
			return err
		}
		if err := r.ValidateIntoBag(page()); err != nil {
			return err
		}
		post, err := first(r.Bind[Post]())
		if err != nil {
			return err
		}

		return model.Create(r, &post)
	},
	func(r *web.Request) error {
		post, err := model.Find[Based](r, 1)
		if err != nil {
			return err
		}
		if err := r.BindInto(&post); err != nil {
			return err
		}

		return model.Save(r, &post)
	},
	func(r *web.Request) error {
		post := blank()
		if err := r.BindInto(post); err != nil {
			return err
		}

		return model.Save(r, post)
	},
	// The two never run together.
	func(r *web.Request) error {
		post, err := model.Find[Post](r, 1)
		if err != nil {
			return err
		}
		switch r.Method {
		case "PUT":
			err = r.BindInto(&post)
		default:
			err = model.Delete(r, &post)
		}

		return err
	},
	func(r *web.Request) error {
		post, err := model.Find[Post](r, 1)
		if err != nil {
			return err
		}
		if r.Method == "PUT" {
			err = r.BindInto(&post)
		} else {
			err = model.Delete(r, &post)
		}

		return err
	},
	func(r *web.Request) error {
		post, err := model.Find[Post](r, 1)
		if err != nil {
			return err
		}
		if r.Method == "PUT" {
			err = r.BindInto(&post)

			return err
		}

		return model.Delete(r, &post)
	},
	func(r *web.Request) error {
		post, err := model.Find[Post](r, 1)
		if err != nil {
			return err
		}
		select {
		case <-r.Done():
			err = r.BindInto(&post)
		default:
			err = model.Delete(r, &post)
		}

		return err
	},
	// The parent of what is stored was read.
	func(r *web.Request) error {
		thread, err := r.Bind[Thread]()
		if err != nil {
			return err
		}
		post := Post{}

		return model.CreateRelated(r, &thread, &post)
	},
	// It was stored before.
	func(r *web.Request) error {
		post := Post{}
		if err := model.Create(r, &post); err != nil {
			return err
		}

		return r.BindInto(&post)
	},
	// The ID was looked at.
	func(r *web.Request) error {
		post, err := r.Bind[Post]()
		if err != nil || post.ID != 0 {
			return err
		}

		return model.Create(r, &post)
	},
}

func blank() *Post { return &Post{} }

func page() (string, any) { return "page", &models.Page{} }

func first(post Post, err error) (Post, error) { return post, err }

func save(r *web.Request, post *Post) error {
	if err := r.BindInto(post); err != nil {
		return err
	}

	return model.Save(r, post)
}
