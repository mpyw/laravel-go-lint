// Package absent writes the fields that a request may omit.
package absent

import (
	"context"

	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"example.com/app/model/absent/other"
)

// Post is a row.
type Post struct {
	ID    int64
	Title string
	Votes int
}

// Changes are what a request may change.
type Changes struct {
	Title validation.Sometimes[string] `json:"title"`
	Votes validation.Sometimes[int]    `json:"votes"`
}

// Nested holds the changes, and embeds more.
type Nested struct {
	Post Changes `json:"post"`
	Embedded
}

// Embedded is embedded.
type Embedded struct {
	Author validation.Sometimes[string] `json:"author"`
}

func stored(ctx context.Context) *Post {
	post, _ := model.Find[Post](ctx, 1)
	return &post
}

// Cases write a zero value for a request that sends nothing.
var Cases = []func(r *web.Request) error{
	func(r *web.Request) error {
		form, err := r.Validate[Changes]()
		if err != nil {
			return err
		}
		return model.Update(r, stored(r), db.Values{"title": form.Title.Value}) // want `^form\.Title\.Value writes a zero value for a request that omits it, since model\.Update leaves out a Sometimes, not its Value: give form\.Title$`
	},
	func(r *web.Request) error {
		var form Changes
		if err := r.ValidateInto(&form); err != nil {
			return err
		}
		if err := model.Update(r, stored(r), db.Values{"votes": (form.Votes).Value}); err != nil { // want `^\(form\.Votes\)\.Value writes a zero value`
			return err
		}
		return nil
	},
	func(r *web.Request) error {
		form, err := r.Bind[Nested]()
		if err != nil {
			return err
		}
		_, err = db.Table("posts").Where("id", "=", 1).Update(r, db.Values{"title": form.Post.Title.Value}) // want `^form\.Post\.Title\.Value writes a zero value for a request that omits it, since Query\.Update leaves out a Sometimes, not its Value: give form\.Post\.Title$`
		return err
	},
	func(r *web.Request) error {
		form, err := r.Validate[Nested]()
		if err != nil {
			return err
		}
		return db.Transaction(r, func(ctx context.Context) error {
			_, err := model.Query[Post]().Where("id", "=", 1).Update(ctx, db.Values{"title": form.Author.Value, "votes": 1}) // want `^form\.Author\.Value writes a zero value for a request that omits it, since Builder\.Update leaves out a Sometimes, not its Value: give form\.Author$`
			return err
		})
	},
	// A method of the form names another field.
	func(r *web.Request) error {
		form, err := r.Validate[Limited]()
		if err != nil {
			return err
		}
		return model.Update(r, stored(r), db.Values{"title": form.Title.Value}) // want `^form\.Title\.Value writes a zero value`
	},
}

// Asked reads the presence of its field in a method.
type Asked struct {
	Title validation.Sometimes[string] `json:"title"`
}

// Clear sets the title, with a pointer receiver.
func (a *Asked) Clear() {}

// Sent reports whether the request had the title.
func (a Asked) Sent() bool { return a.Title.Present }

// Plain has a field with a Value of its own.
type Plain struct {
	Price struct{ Value int } `json:"price"`
}

// Limited has rules for one of its two fields.
type Limited struct {
	Title validation.Sometimes[string] `json:"title"`
	Votes validation.Sometimes[int]    `json:"votes"`
}

// Rules names the votes.
func (l *Limited) Rules() validation.Rules {
	return validation.For(l, rule.Field(&l.Votes, rule.Min(1)))
}

// Published has a flag that a checkbox sends.
type Published struct {
	Public validation.Sometimes[bool] `json:"public"`
}

var last validation.Sometimes[string]

// Editing embeds a form of another package whose method asks.
type Editing struct {
	other.Asked
	Note string `json:"note"`
}

func bag() (string, *Changes) { return "changes", &Changes{} }

func current() Changes { return Changes{} }

func check(Changes) error { return nil }

func note(validation.Sometimes[string]) {}

// Silent are the right programs.
var Silent = []func(r *web.Request) error{
	// The presence of the field is asked.
	func(r *web.Request) error {
		form, err := r.Validate[Changes]()
		if err != nil || !form.Title.Present {
			return err
		}
		return model.Update(r, stored(r), db.Values{"title": form.Title.Value})
	},
	func(r *web.Request) error {
		form, err := r.Validate[Changes]()
		if _, ok := form.Title.Get(); !ok {
			return err
		}
		return model.Update(r, stored(r), db.Values{"title": form.Title.Value})
	},
	// The update may not run.
	func(r *web.Request) error {
		form, err := r.Validate[Changes]()
		if err != nil {
			return err
		}
		if r.PathValue("title") != "" {
			return model.Update(r, stored(r), db.Values{"title": form.Title.Value})
		}
		for range 1 {
			return model.Update(r, stored(r), db.Values{"title": form.Title.Value})
		}
		switch {
		default:
			return model.Update(r, stored(r), db.Values{"title": form.Title.Value})
		}
	},
	// The field is given, or the form is, or its value is set.
	func(r *web.Request) error {
		form, err := r.Validate[Changes]()
		note(form.Title)
		if err != nil {
			return err
		}
		return model.Update(r, stored(r), db.Values{"title": form.Title.Value})
	},
	func(r *web.Request) error {
		form, err := r.Validate[Changes]()
		if err != nil {
			return check(form)
		}
		return model.Update(r, stored(r), db.Values{"title": form.Title.Value})
	},
	func(r *web.Request) error {
		form, err := r.Validate[Changes]()
		form.Title.Value = "untitled"
		if err != nil {
			return err
		}
		return model.Update(r, stored(r), db.Values{"title": form.Title.Value})
	},
	func(r *web.Request) error {
		form, err := r.Validate[Nested]()
		inner := &form.Post
		_ = inner
		if err != nil {
			return err
		}
		return model.Update(r, stored(r), db.Values{"title": form.Post.Title.Value})
	},
	func(r *web.Request) error {
		form, err := r.Validate[Changes]()
		if err != nil {
			form = Changes{}
		}
		return model.Update(r, stored(r), db.Values{"title": form.Title.Value})
	},
	// The form holds a default before the request is read into it.
	func(r *web.Request) error {
		form := Changes{Title: validation.Sometimes[string]{Value: "untitled"}}
		if err := r.ValidateInto(&form); err != nil {
			return err
		}
		return model.Update(r, stored(r), db.Values{"title": form.Title.Value})
	},
	// The form isn't read from a request here.
	func(r *web.Request) error {
		var form Changes
		return model.Update(r, stored(r), db.Values{"title": form.Title.Value})
	},
	func(r *web.Request) error {
		return write(r, Changes{})
	},
	func(r *web.Request) error {
		return model.Update(r, stored(r), db.Values{"title": last.Value})
	},
	// A method of the form asks for the presence.
	func(r *web.Request) error {
		form, err := r.Validate[Asked]()
		if err != nil {
			return err
		}
		return model.Update(r, stored(r), db.Values{"title": form.Title.Value})
	},
	func(r *web.Request) error {
		form, err := r.Validate[Limited]()
		if err != nil {
			return err
		}
		return model.Update(r, stored(r), db.Values{"votes": form.Votes.Value})
	},
	// So does one of a form of another package, of what it embeds or holds, or of a generic
	// one.
	func(r *web.Request) error {
		form, err := r.Validate[other.Asked]()
		if err != nil {
			return err
		}
		return model.Update(r, stored(r), db.Values{"title": form.Title.Value})
	},
	func(r *web.Request) error {
		form, err := r.Validate[other.Defaulted]()
		if err != nil {
			return err
		}
		return model.Update(r, stored(r), db.Values{"title": form.Title.Value})
	},
	func(r *web.Request) error {
		form, err := r.Validate[Editing]()
		if err != nil {
			return err
		}
		return model.Update(r, stored(r), db.Values{"title": form.Title.Value})
	},
	func(r *web.Request) error {
		form, err := r.Validate[other.Page[int]]()
		if err != nil {
			return err
		}
		return model.Update(r, stored(r), db.Values{"votes": form.Item.Value})
	},
	func(r *web.Request) error {
		form, err := r.Validate[other.Outer]()
		if err != nil {
			return err
		}
		return model.Update(r, stored(r), db.Values{"title": form.Inner.Title.Value})
	},
	func(r *web.Request) error {
		form, err := r.Validate[other.Helped]()
		if err != nil {
			return err
		}
		return model.Update(r, stored(r), db.Values{"title": form.Title.Value})
	},
	// A browser sends nothing for a checkbox that isn't checked.
	func(r *web.Request) error {
		form, err := r.Validate[Published]()
		if err != nil {
			return err
		}
		_, err = db.Table("posts").Where("id", "=", 1).Update(r, db.Values{"public": form.Public.Value})
		return err
	},
	// The value is no Sometimes, or not in a literal of an update.
	func(r *web.Request) error {
		form, err := r.Validate[Plain]()
		if err != nil {
			return err
		}
		return model.Update(r, stored(r), db.Values{"votes": form.Price.Value})
	},
	func(r *web.Request) error {
		form, err := r.Validate[Changes]()
		if err != nil {
			return err
		}
		values := db.Values{"title": form.Title.Value}
		return model.Update(r, stored(r), values)
	},
	func(r *web.Request) error {
		form, err := r.Validate[Changes]()
		if err != nil {
			return err
		}
		return model.Update(r, stored(r), db.Values{"title": form.Title, "votes": form.Votes})
	},
	// The value isn't one of a form that the function holds.
	func(r *web.Request) error {
		if err := model.Update(r, stored(r), db.Values{"title": other.Last.Value}); err != nil {
			return err
		}
		return model.Update(r, stored(r), db.Values{"title": current().Title.Value})
	},
	// One call gives all the arguments, and another update has the value.
	func(r *web.Request) error {
		if err := r.ValidateIntoBag(bag()); err != nil {
			return err
		}
		return model.Update(r, stored(r), db.Values{"title": current().Title.Value})
	},
	// Create takes the zero value.
	func(r *web.Request) error {
		form, err := r.Validate[Changes]()
		if err != nil {
			return err
		}
		return model.Create(r, &Post{Title: form.Title.Value})
	},
}

func write(r *web.Request, form Changes) error {
	return model.Update(r, stored(r), db.Values{"title": form.Title.Value})
}
