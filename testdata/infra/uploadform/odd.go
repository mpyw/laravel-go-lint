package uploadform

import (
	"errors"

	"go.laravel.com/storage"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"example.com/app/infra/profileform"
)

// The forms here have rules that the code doesn't show, or shows elsewhere, so
// that their uploads may be looked up.

type common struct {
	Avatar *web.Upload `json:"avatar"`
}

func (*common) Rules() validation.Rules { return profileform.Common }

var kept = validation.For(new(common))

type keeping struct {
	Avatar *web.Upload `json:"avatar"`
}

func (*keeping) Rules() validation.Rules { return kept }

type kind struct {
	Avatar *web.Upload `json:"avatar"`
}

func (k *kind) Rules() validation.Rules {
	avatar := rule.Field(&k.Avatar, rule.Required)
	return validation.For(k, avatar)
}

type made struct {
	Avatar *web.Upload `json:"avatar"`
}

func (m *made) Rules() validation.Rules {
	return validation.For(m, required(&m.Avatar))
}

func required(avatar **web.Upload) rule.FieldRules { return rule.Field(avatar) }

type several struct {
	Files []*web.Upload          `json:"files"`
	Keyed map[string]*web.Upload `json:"keyed"`
	Pair  [2]*web.Upload         `json:"pair"`
	Inner struct {
		File  *web.Upload `json:"file"`
		Title string      `json:"title"`
	} `json:"inner"`
	Next  *several  `json:"next"`
	Email string    `json:"email"`
	Loop  recursive `json:"-"`
}

type recursive *recursive

func (s *several) Rules() validation.Rules {
	form := s

	return validation.For(form, rule.Field(&form.Email, rule.Email))
}

type wrapped struct {
	Avatar *web.Upload `json:"avatar"`
}

var must = rule.Required

func (w *wrapped) Rules() validation.Rules {
	return validation.For(w, rule.Field(&w.Avatar, must))
}

type worded struct {
	Avatar *web.Upload `json:"avatar"`
}

func (w *worded) Rules() validation.Rules {
	return validation.For(w, rule.Field(&w.Avatar, size().Message("large")))
}

func size() rule.Check { return rule.Max(1) }

type reading struct {
	Avatar *web.Upload `json:"avatar"`
}

func (d *reading) Rules(r *web.Request) (validation.Rules, error) {
	if taken(r, d.Avatar) {
		return validation.Rules{}, errors.New("taken")
	}

	return validation.For(d, rule.Field(&d.Avatar, rule.Required)), nil
}

type spread struct {
	Avatar *web.Upload `json:"avatar"`
}

func (s *spread) Rules() validation.Rules {
	list := []validation.Rule{rule.Func(free)}

	return validation.For(s, rule.Field(&s.Avatar, rule.When(true, list...)))
}

// stored stores the uploads of each.
func stored(r *web.Request) {
	a, _ := r.Validate[common]()
	b, _ := r.Validate[keeping]()
	c, _ := r.Validate[kind]()
	d, _ := r.Validate[made]()
	e, _ := r.Validate[several]()
	f, _ := r.Validate[wrapped]()
	g, _ := r.Validate[worded]()
	h, _ := r.Validate[reading]()
	i, _ := r.Validate[spread]()
	public := storage.Use("public")
	a.Avatar.StoreAs(r, public, "avatars", a.Avatar.Name)
	b.Avatar.StoreAs(r, public, "avatars", b.Avatar.Name)
	c.Avatar.StoreAs(r, public, "avatars", c.Avatar.Name)
	d.Avatar.StoreAs(r, public, "avatars", d.Avatar.Name)
	e.Files[0].StoreAs(r, public, "avatars", e.Files[0].Name)
	e.Keyed["a"].StoreAs(r, public, "avatars", e.Keyed["a"].Name)
	e.Pair[1].StoreAs(r, public, "avatars", e.Pair[1].Name)
	e.Inner.File.StoreAs(r, public, "avatars", e.Inner.File.Name)
	e.Next.Inner.File.StoreAs(r, public, "avatars", e.Next.Inner.File.Name)
	f.Avatar.StoreAs(r, public, "avatars", f.Avatar.Name)
	g.Avatar.StoreAs(r, public, "avatars", g.Avatar.Name)
	h.Avatar.StoreAs(r, public, "avatars", h.Avatar.Name)
	i.Avatar.StoreAs(r, public, "avatars", i.Avatar.Name)
}
