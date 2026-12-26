// Package uploadform holds forms with an upload that is stored under the name
// that the visitor sends. The rules of those here ask nothing of the name. The
// oracle sends two uploads of one name to each case of Cases, and reads what the
// disk holds.
package uploadform

import (
	"context"
	"errors"

	"go.laravel.com/storage"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"example.com/app/infra/profileform"
)

// A Case validates a form, and stores its upload.
type Case = func(r *web.Request) error

type checked struct {
	Avatar *web.Upload `json:"avatar"`
	Cover  *web.Upload `json:"cover"`
	Title  string      `json:"title"`
}

func (c *checked) Rules(r *web.Request) (validation.Rules, error) {
	rules := validation.For(c,
		rule.Field(&c.Avatar, rule.Required, rule.When(c.Title == "", rule.File.Message("no file")), rule.Message(rule.Max(1000), "too large")).Label("avatar"),
		rule.Field(&c.Cover, rule.Func(free)),
		(rule.Field(&c.Title, rule.Func(short))),
	)

	return rules, nil
}

// Authorize runs before the form has its input, so it sees no name.
func (c *checked) Authorize(r *web.Request) error {
	if taken(r, c.Avatar) {
		return errors.New("taken")
	}

	return nil
}

// Listing is a form with several uploads.
type Listing struct {
	Files []*web.Upload `json:"files"`
}

func (l *Listing) Rules() validation.Rules {
	return (validation.For(l, rule.Field(&l.Files, rule.Each(rule.File))))
}

type embedding struct {
	profileform.Open
	Titled
}

// Titled is a form that others embed.
type Titled struct {
	Title string `json:"title"`
}

func (t *Titled) Rules() validation.Rules {
	return validation.For(t, rule.Field(&t.Title, rule.Func(short)))
}

type topped struct {
	Titled
	Avatar *web.Upload `json:"avatar"`
}

type bare struct {
	Avatar *web.Upload `json:"avatar"`
}

// Cases are the cases that the oracle runs.
var Cases = []Case{
	func(r *web.Request) error {
		form, err := r.Validate[checked]()
		if err != nil {
			return err
		}
		_, err = form.Avatar.StoreAs(r, storage.Use("public"), "avatars", form.Avatar.Name) // want `another upload with the same name overwrites this file, since the visitor chooses the name: call Upload\.Store, which makes a random name, and keep the path that it returns`

		return err
	},
	func(r *web.Request) error {
		form, err := r.Validate[profileform.Open]()
		if err != nil {
			return err
		}
		_, err = form.Avatar.StoreAs(r, storage.Use("public"), "avatars", form.Avatar.Name) // want `another upload with the same name overwrites this file`

		return err
	},
	func(r *web.Request) error {
		form, err := r.Validate[embedding]()
		if err != nil {
			return err
		}
		pointer := &form
		avatar := (*pointer).Avatar
		name := avatar.Name
		_, err = avatar.StoreAs(r, storage.Use("public"), "avatars", name) // want `another upload with the same name overwrites this file`

		return err
	},
	func(r *web.Request) error {
		form, err := r.Validate[topped]()
		if err != nil {
			return err
		}
		_, err = form.Avatar.StoreAs(r, storage.Use("public"), "avatars", form.Avatar.Name) // want `another upload with the same name overwrites this file`

		return err
	},
	func(r *web.Request) error {
		var form bare
		if err := r.ValidateInto(&form, rule.Field(&form.Avatar, rule.Required)); err != nil {
			return err
		}
		_, err := form.Avatar.StoreAs(r, storage.Use("public"), "avatars", form.Avatar.Name) // want `another upload with the same name overwrites this file`

		return err
	},
}

// Handle stores the first upload of a request.
func Handle(r *web.Request) error {
	form, err := r.Bind[struct {
		Avatar *web.Upload `json:"avatar"`
	}]()
	if err != nil {
		return err
	}
	_, err = firstOf(r, &Listing{Files: []*web.Upload{form.Avatar}})

	return err
}

// firstOf stores the first upload of a form.
func firstOf(ctx context.Context, form *Listing) (string, error) {
	return form.Files[0].StoreAs(ctx, storage.Use("public"), "avatars", form.Files[0].Name) // want `another upload with the same name overwrites this file`
}
