// Package unwritten holds Updating hooks that set fields of their models, which are
// written or not.
package unwritten

import (
	"context"
	"errors"
	"maps"
	"strings"
	"time"

	"go.laravel.com/db"
)

func slug(s string) string { return strings.ToLower(s) }

// A Post is the model of most hooks.
type Post struct {
	ID        int64
	Title     string
	Slug      string
	Views     int64
	UpdatedAt time.Time
	scratch   string
}

// Posted is embedded in Embedded.
type Posted struct{ PostedBy string }

// Embedded sets a column of a struct that it embeds.
type Embedded struct {
	ID    int64
	Title string
	Posted
}

func (e *Embedded) Updating(context.Context, db.Values) error {
	e.PostedBy = "someone" // want `this posted_by is never written, since an update writes the db\.Values that the hook is given, not the model: set "posted_by" in them`

	return nil
}

type Plain Post

func (p *Plain) Updating(_ context.Context, values db.Values) error {
	p.Slug = slug(p.Title) // want `this slug is never written, since an update writes what is in values, not the model: set values\["slug"\]`

	return nil
}

// Short has another name for the values.
type Short Post

func (p *Short) Updating(_ context.Context, v db.Values) error {
	p.Slug = slug(p.Title) // want `this slug is never written, since an update writes what is in v, not the model: set v\["slug"\]`

	return nil
}

// Blanked can't name the values.
type Blanked Post

func (p *Blanked) Updating(_ context.Context, _ db.Values) error {
	p.Slug = "x" // want `this slug is never written, since an update writes the db\.Values that the hook is given, not the model: set "slug" in them`

	return nil
}

// Hidden has a variable with the name of the values where it sets the first field.
type Hidden Post

func (p *Hidden) Updating(_ context.Context, values db.Values) error {
	for _, values := range []string{"x"} {
		p.Slug = values // want `this slug is never written, since an update writes the db\.Values that the hook is given, not the model: set "slug" in them`
	}
	p.Title = "x" // want `this title is never written, since an update writes what is in values, not the model: set values\["title"\]`

	return nil
}

type ByValue Post

func (p ByValue) Updating(context.Context, db.Values) error {
	p.Slug = "x" // want `this slug is never written, since an update writes the db\.Values that the hook is given, not the model: set "slug" in them`

	return nil
}

type Counted Post

func (p *Counted) Updating(context.Context, db.Values) error {
	p.Views++ // want `this views is never written, since an update writes the db\.Values that the hook is given, not the model: set "views" in them`

	return nil
}

type Added Post

func (p *Added) Updating(context.Context, db.Values) error {
	p.Views += 1 // want `this views is never written, since an update writes the db\.Values that the hook is given, not the model: set "views" in them`

	return nil
}

type Itself Post

func (p *Itself) Updating(context.Context, db.Values) error {
	p.Slug = slug(p.Slug) // want `this slug is never written, since an update writes the db\.Values that the hook is given, not the model: set "slug" in them`

	return nil
}

// Stamped sets the column that the framework stamps itself.
type Stamped Post

func (p *Stamped) Updating(context.Context, db.Values) error {
	p.UpdatedAt = time.Date(1999, 1, 1, 0, 0, 0, 0, time.UTC)

	return nil
}

type Ignored Post

// The values have no name, so nothing of them is set.
func (p *Ignored) Updating(context.Context, db.Values) error {
	p.Slug = "x" // want `this slug is never written, since an update writes the db\.Values that the hook is given, not the model: set "slug" in them`
	p.scratch = "x"

	return errors.New("locked")
}

type Read Post

func (p *Read) Updating(_ context.Context, values db.Values) error {
	p.Slug, p.Title = slug(p.Title), "x" // want `this slug is never written, since an update writes what is in values, not the model: set values\["slug"\]` `this title is never written, since an update writes what is in values, not the model: set values\["title"\]`
	if len(values) > 0 {
		delete(values, "views")
	}
	p.Views = 1

	return nil
}

// Right write their fields, or may.

type Written Post

func (p *Written) Updating(_ context.Context, values db.Values) error {
	p.Slug = slug(p.Title)
	values["slug"] = p.Slug

	return nil
}

type Before Post

func (p *Before) Updating(_ context.Context, values db.Values) error {
	values["slug"] = slug(p.Title)
	p.Slug = slug(p.Title)

	return nil
}

type Synced Post

func (p *Synced) Updating(_ context.Context, values db.Values) error {
	if title, ok := values["title"].(string); ok {
		p.Title = title
	}

	return nil
}

type Deleted Post

func (p *Deleted) Updating(_ context.Context, values db.Values) error {
	delete(values, "slug")
	p.Slug = "x"

	return nil
}

type Used Post

func (p *Used) Updating(_ context.Context, values db.Values) error {
	p.Slug = slug(p.Title)
	values["title"] = p.Slug

	return nil
}

type Compared Post

func (p *Compared) Updating(context.Context, db.Values) error {
	if p.Slug == "" {
		p.Slug = slug(p.Title)
	}

	return nil
}

type Pointed Post

func set(to *string) { *to = "x" }

func (p *Pointed) Updating(context.Context, db.Values) error {
	p.Slug = ""
	set(&p.Slug)

	return nil
}

type Helped Post

func (p *Helped) fill(values db.Values) { values["slug"] = p.Slug }

func (p *Helped) Updating(_ context.Context, values db.Values) error {
	p.Slug = "x"
	p.fill(values)

	return nil
}

type Given Post

func give(any) {}

func (p *Given) Updating(context.Context, db.Values) error {
	p.Slug = "x"
	give(p)

	return nil
}

type Passed Post

func (p *Passed) Updating(_ context.Context, values db.Values) error {
	p.Slug = "x"
	maps.Copy(values, db.Values{"slug": "x"})

	return nil
}

type Keyed Post

func (p *Keyed) Updating(_ context.Context, values db.Values) error {
	p.Slug = "x"
	column := "slug"
	values[column] = "x"

	return nil
}

type Removed Post

func (p *Removed) Updating(_ context.Context, values db.Values) error {
	p.Slug = "x"
	column := "slug"
	delete(values, column)

	return nil
}

type Aliased Post

func (p *Aliased) Updating(_ context.Context, values db.Values) error {
	p.Slug = "x"
	other := values
	other["slug"] = "x"

	return nil
}

type Keep Post

// The key finds the row.
func (p *Keep) Updating(context.Context, db.Values) error {
	p.ID = 2

	return nil
}

type Scratch Post

func (p *Scratch) Updating(context.Context, db.Values) error {
	p.scratch = "x"

	return nil
}

type Called Post

func (p *Called) Updating(context.Context, db.Values) error {
	p.Slug = "x"

	return nil
}

// Called is called for its fields.
func Caller(ctx context.Context, p *Called) error { return p.Updating(ctx, nil) }

type Other Post

func (p *Other) Updating(context.Context) error {
	p.Slug = "x"

	return nil
}

type NoID struct{ Slug string }

func (p *NoID) Updating(context.Context, db.Values) error {
	p.Slug = "x"

	return nil
}

type Names []string

func (n *Names) Updating(context.Context, db.Values) error {
	*n = nil

	return nil
}

type Unnamed Post

func (*Unnamed) Updating(context.Context, db.Values) error { return nil }

type Blank Post

func (_ *Blank) Updating(context.Context, db.Values) error { return nil }

type Deep struct {
	ID   int64
	Meta struct{ Name string }
}

func (d *Deep) Updating(context.Context, db.Values) error {
	d.Meta.Name = "x"

	return nil
}

type Local Post

func (p *Local) Updating(context.Context, db.Values) error {
	var m Post
	m.Slug = "x"
	func() { println(m.Slug) }()

	return nil
}

func Updating(_ context.Context, values db.Values) error { return nil }

// Base is embedded in Outer, whose own hook writes what Base's sets.
type Base[T any] struct {
	ID   int64
	Slug string
}

func (b *Base[T]) Updating(context.Context, db.Values) error {
	b.Slug = "x"

	return nil
}

type Outer struct{ Base[int] }

func (o *Outer) Updating(ctx context.Context, values db.Values) error {
	err := o.Base.Updating(ctx, values)
	values["slug"] = o.Slug

	return err
}
