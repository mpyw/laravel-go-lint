// Package absent writes the fields that a request may omit.
package absent

import (
	"context"
	"time"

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
		return model.Update(r, stored(r), db.Values{"title": form.Title.Value}) // want `^model\.Update sets title to a zero value for a request without one, since form\.Title\.Value is a zero value then: pass form\.Title$`
	},
	func(r *web.Request) error {
		var form Changes
		if err := r.ValidateInto(&form); err != nil {
			return err
		}
		if err := model.Update(r, stored(r), db.Values{"votes": (form.Votes).Value}); err != nil { // want `^model\.Update sets votes to a zero value for a request without one, since \(form\.Votes\)\.Value is a zero value then: pass \(form\.Votes\)`
			return err
		}
		return nil
	},
	func(r *web.Request) error {
		form, err := r.Bind[Nested]()
		if err != nil {
			return err
		}
		_, err = db.Table("posts").Where("id", "=", 1).Update(r, db.Values{"title": form.Post.Title.Value}) // want `^Query\.Update sets title to a zero value for a request without one, since form\.Post\.Title\.Value is a zero value then: pass form\.Post\.Title$`
		return err
	},
	func(r *web.Request) error {
		form, err := r.Validate[Nested]()
		if err != nil {
			return err
		}
		return db.Transaction(r, func(ctx context.Context) error {
			_, err := model.Query[Post]().Where("id", "=", 1).Update(ctx, db.Values{"title": form.Author.Value, "votes": 1}) // want `^Builder\.Update sets title to a zero value for a request without one, since form\.Author\.Value is a zero value then: pass form\.Author$`
			return err
		})
	},
	func(r *web.Request) error {
		form, err := r.Validate[Changes]()
		if err != nil {
			return err
		}
		_, err = db.Table("posts").UpdateFrom(r, "posts as p", paired, db.Values{"title": form.Title.Value}) // want `^Query\.UpdateFrom sets title to a zero value for a request without one, since form\.Title\.Value is a zero value then: pass form\.Title$`
		return err
	},
	func(r *web.Request) error {
		form, err := r.Validate[Changes]()
		if err != nil {
			return err
		}
		_, err = model.Query[Post]().UpdateFrom(r, "posts as p", paired, db.Values{"title": form.Title.Value}) // want `^Builder\.UpdateFrom sets title to a zero value for a request without one, since form\.Title\.Value is a zero value then: pass form\.Title$`
		return err
	},
	// A method of the form names another field.
	func(r *web.Request) error {
		form, err := r.Validate[Limited]()
		if err != nil {
			return err
		}
		return model.Update(r, stored(r), db.Values{"title": form.Title.Value}) // want `^model\.Update sets title to a zero value for a request without one, since form\.Title\.Value is a zero value then: pass form\.Title`
	},
	// The Rules method gives the field to rule.Field, and an omitted one runs no rule.
	func(r *web.Request) error {
		form, err := r.Validate[Limited]()
		if err != nil {
			return err
		}
		return model.Update(r, stored(r), db.Values{"votes": form.Votes.Value}) // want `^model\.Update sets votes to a zero value for a request without one, since form\.Votes\.Value is a zero value then: pass form\.Votes`
	},
}

// Times write zero values that no checkbox sends.
var Times = []func(r *web.Request) error{
	func(r *web.Request) error {
		form, err := r.Validate[Timed]()
		if err != nil {
			return err
		}
		return model.Update(r, stored(r), db.Values{"title": form.At.Value}) // want `^model\.Update sets title to a zero value for a request without one, since form\.At\.Value is a zero value then: pass form\.At`
	},
	func(r *web.Request) error {
		form, err := r.Validate[Timed]()
		if err != nil {
			return err
		}
		return model.Update(r, stored(r), db.Values{"title": form.Named.Value}) // want `^model\.Update sets title to a zero value for a request without one, since form\.Named\.Value is a zero value then: pass form\.Named`
	},
	func(r *web.Request) error {
		form, err := r.Validate[Timed]()
		if err != nil {
			return err
		}
		return model.Update(r, stored(r), db.Values{"title": form.Key.Value}) // want `^model\.Update sets title to a zero value for a request without one, since form\.Key\.Value is a zero value then: pass form\.Key`
	},
	func(r *web.Request) error {
		form, err := r.Validate[Timed]()
		if err != nil {
			return err
		}
		return model.Update(r, stored(r), db.Values{"title": form.Any.Value}) // want `^model\.Update sets title to a zero value for a request without one, since form\.Any\.Value is a zero value then: pass form\.Any`
	},
	func(r *web.Request) error {
		form, err := r.Validate[Timed]()
		if err != nil {
			return err
		}
		return model.Update(r, stored(r), db.Values{"title": form.None.Value}) // want `^model\.Update sets title to a zero value for a request without one, since form\.None\.Value is a zero value then: pass form\.None`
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

// Conditional asks in its Rules method whether the request had the title.
type Conditional struct {
	Title validation.Sometimes[string] `json:"title"`
	Votes int                          `json:"votes"`
}

// Rules reads the presence.
func (c *Conditional) Rules() validation.Rules {
	if c.Title.Present {
		return validation.For(c, rule.Field(&c.Votes, rule.Min(1)))
	}
	return validation.For(c)
}

// Compared gives the address of its votes to the rules of another field.
type Compared struct {
	Votes validation.Sometimes[int] `json:"votes"`
	Limit int                       `json:"limit"`
}

// Rules compares the limit with the votes.
func (c *Compared) Rules() validation.Rules {
	return validation.For(c, rule.Field(&c.Limit, rule.GT(&c.Votes)))
}

// Inner gives rule.Field the Value of its title.
type Inner struct {
	Title validation.Sometimes[string] `json:"title"`
}

// Rules names the Value.
func (i *Inner) Rules() validation.Rules {
	return validation.For(i, rule.Field(&i.Title.Value, rule.Min(1)))
}

// Custom gives itself to a rule of its own.
type Custom struct {
	Title validation.Sometimes[string] `json:"title"`
}

func checked(*Custom) validation.Rule { return rule.Min(1) }

// Rules gives the form away.
func (c *Custom) Rules() validation.Rules {
	return validation.For(c, rule.Field(&c.Title, checked(c)))
}

// Helper builds the rules of its title in another method.
type Helper struct {
	Title validation.Sometimes[string] `json:"title"`
}

func (h *Helper) title() validation.FieldRules { return rule.Field(&h.Title, rule.Min(1)) }

// Rules calls the method.
func (h *Helper) Rules() validation.Rules {
	return validation.For(h, h.title())
}

// Stored keeps the address of its title before it gives it to rule.Field.
type Stored struct {
	Title validation.Sometimes[string] `json:"title"`
}

// Rules holds the address.
func (s *Stored) Rules() validation.Rules {
	title := &s.Title
	return validation.For(s, rule.Field(title, rule.Min(1)))
}

// Chosen has the fields that checkboxes send.
type Chosen struct {
	Tags   validation.Sometimes[[]string]  `json:"tags"`
	Public validation.Sometimes[*bool]     `json:"public"`
	Labels validation.Sometimes[*[]string] `json:"labels"`
}

// Grouped has the other fields that groups of checkboxes send.
type Grouped struct {
	Notify  validation.Sometimes[map[string]bool]   `json:"notify"`
	Days    validation.Sometimes[[7]bool]           `json:"days"`
	Allowed validation.Sometimes[*Flags]            `json:"allowed"`
	Nested  validation.Sometimes[struct{ A Flags }] `json:"nested"`
}

// Flags are a struct of checkboxes.
type Flags struct {
	Email bool  `json:"email"`
	SMS   *bool `json:"sms"`
}

// Timed has values that are no groups of checkboxes, such as a struct with a text, one
// without a field that a request names, and an array of bytes.
type Timed struct {
	At    validation.Sometimes[time.Time] `json:"at"`
	Named validation.Sometimes[struct {
		A bool
		B string
	}] `json:"named"`
	Key  validation.Sometimes[UUID]     `json:"key"`
	Any  validation.Sometimes[any]      `json:"any"`
	None validation.Sometimes[struct{}] `json:"none"`
}

// UUID is an array, as that of github.com/google/uuid is.
type UUID [16]byte

// UnmarshalText reads a UUID.
func (u *UUID) UnmarshalText(text []byte) error {
	copy(u[:], text)

	return nil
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
	// A Rules method that reads the field in another way asks about it, and so does another
	// method that gives it to rule.Field.
	func(r *web.Request) error {
		form, err := r.Validate[Conditional]()
		if err != nil {
			return err
		}
		return model.Update(r, stored(r), db.Values{"title": form.Title.Value})
	},
	func(r *web.Request) error {
		form, err := r.Validate[Compared]()
		if err != nil {
			return err
		}
		return model.Update(r, stored(r), db.Values{"votes": form.Votes.Value})
	},
	func(r *web.Request) error {
		form, err := r.Validate[Inner]()
		if err != nil {
			return err
		}
		return model.Update(r, stored(r), db.Values{"title": form.Title.Value})
	},
	func(r *web.Request) error {
		form, err := r.Validate[Custom]()
		if err != nil {
			return err
		}
		return model.Update(r, stored(r), db.Values{"title": form.Title.Value})
	},
	func(r *web.Request) error {
		form, err := r.Validate[Helper]()
		if err != nil {
			return err
		}
		return model.Update(r, stored(r), db.Values{"title": form.Title.Value})
	},
	func(r *web.Request) error {
		form, err := r.Validate[Stored]()
		if err != nil {
			return err
		}
		return model.Update(r, stored(r), db.Values{"title": form.Title.Value})
	},
	// A browser sends nothing for a group of checkboxes without a checked one.
	func(r *web.Request) error {
		form, err := r.Validate[Chosen]()
		if err != nil {
			return err
		}
		return model.Update(r, stored(r), db.Values{"tags": db.In(form.Tags.Value), "public": form.Public.Value, "labels": form.Labels.Value})
	},
	func(r *web.Request) error {
		form, err := r.Validate[Grouped]()
		if err != nil {
			return err
		}
		return model.Update(r, stored(r), db.Values{"notify": form.Notify.Value, "days": form.Days.Value, "allowed": form.Allowed.Value, "nested": form.Nested.Value})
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

func paired(q *db.Query) *db.Query { return q.WhereColumn("p.id", "=", "posts.id") }
