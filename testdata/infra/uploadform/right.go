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

func short(context.Context, validation.Field) error { return nil }

// free refuses an upload whose name is taken.
func free(ctx context.Context, field validation.Field) error {
	return profileform.FreeName{}.Validate(ctx, field)
}

func taken(ctx context.Context, file *web.Upload) bool {
	if file == nil {
		return false
	}
	there, _ := storage.Use("public").Exists(ctx, "avatars/"+file.Name)

	return there
}

// store stores the avatar that a handler gives it.
func store(r *web.Request, avatar *web.Upload) error {
	_, err := avatar.StoreAs(r, storage.Use("public"), "avatars", avatar.Name)

	return err
}

// Right are handlers whose forms refuse a name that is taken, so that the first
// file stays. The oracle runs each.
var Right = map[string]Case{
	"a function": func(r *web.Request) error {
		form, err := r.Validate[functional]()
		if err != nil {
			return err
		}
		_, err = form.Avatar.StoreAs(r, storage.Use("public"), "avatars", form.Avatar.Name)

		return err
	},
	"a rule of its own": func(r *web.Request) error {
		form, err := r.Validate[ruling]()
		if err != nil {
			return err
		}
		_, err = form.Avatar.StoreAs(r, storage.Use("public"), "avatars", form.Avatar.Name)

		return err
	},
	"a form of another package": func(r *web.Request) error {
		form, err := r.Validate[profileform.Free]()
		if err != nil {
			return err
		}
		_, err = form.Avatar.StoreAs(r, storage.Use("public"), "avatars", form.Avatar.Name)

		return err
	},
	"an embedded form": func(r *web.Request) error {
		form, err := r.Validate[embeddingFree]()
		if err != nil {
			return err
		}
		_, err = form.Avatar.StoreAs(r, storage.Use("public"), "avatars", form.Avatar.Name)

		return err
	},
	"a rule of the embedding form": func(r *web.Request) error {
		form, err := r.Validate[embeddingOpen]()
		if err != nil {
			return err
		}
		_, err = form.Avatar.StoreAs(r, storage.Use("public"), "avatars", form.Avatar.Name)

		return err
	},
	"rules in the call": func(r *web.Request) error {
		var form called
		if err := r.ValidateInto(&form, rule.Field(&form.Avatar, rule.Required, rule.Func(free))); err != nil {
			return err
		}

		_, err := form.Avatar.StoreAs(r, storage.Use("public"), "avatars", form.Avatar.Name)

		return err
	},

	"a condition": func(r *web.Request) error {
		form, err := r.Validate[conditional]()
		if err != nil {
			return err
		}
		_, err = form.Avatar.StoreAs(r, storage.Use("public"), "avatars", form.Avatar.Name)

		return err
	},
	"a method": func(r *web.Request) error {
		form, err := r.Validate[helped]()
		if err != nil {
			return err
		}
		_, err = form.Avatar.StoreAs(r, storage.Use("public"), "avatars", form.Avatar.Name)

		return err
	},
	"another field": func(r *web.Request) error {
		form, err := r.Validate[beside]()
		if err != nil {
			return err
		}
		_, err = form.Avatar.StoreAs(r, storage.Use("public"), "avatars", form.Avatar.Name)

		return err
	},
	// What these hand to other code counts as asked about, also for an entry below them.
	"a parameter of a helper": Handed,
	"listed rules in the call": func(r *web.Request) error {
		var form listed
		if err := r.ValidateInto(&form, avatarRules(&form)...); err != nil {
			return err
		}
		_, err := form.Avatar.StoreAs(r, storage.Use("public"), "avatars", form.Avatar.Name)

		return err
	}, "a parameter": func(r *web.Request) error {
		form, err := r.Validate[functional]()
		if err != nil {
			return err
		}

		return store(r, form.Avatar)
	}}

// Handed gives a helper the avatar of a form that looks its name up. Nothing else in it
// asks about a name.
func Handed(r *web.Request) error {
	form, err := r.Validate[functional]()
	if err != nil {
		return err
	}

	return handed(r, form.Avatar)
}

func handed(r *web.Request, avatar *web.Upload) error {
	_, err := avatar.StoreAs(r, storage.Use("public"), "avatars", avatar.Name)

	return err
}

type functional struct {
	Avatar *web.Upload `json:"avatar"`
}

func (f *functional) Rules(*web.Request) (validation.Rules, error) {
	return validation.For(f, rule.Field(&f.Avatar, rule.Required, rule.When(true, rule.Message(rule.Func(func(ctx context.Context, field validation.Field) error {
		return free(ctx, field)
	}), "taken")))), nil
}

type ruling struct {
	Avatar *web.Upload `json:"avatar"`
}

func (f *ruling) Rules() validation.Rules {
	return validation.For(f, rule.Field(&f.Avatar, rule.Required, profileform.FreeName{}).Label("avatar"))
}

type embeddingFree struct {
	profileform.Free
}

type embeddingOpen struct {
	profileform.Loose
}

func (f *embeddingOpen) Rules() validation.Rules {
	return validation.For(f, rule.Field(&f.Avatar, rule.Func(free)))
}

type called struct {
	Avatar *web.Upload `json:"avatar"`
}

type listed struct {
	Avatar *web.Upload `json:"avatar"`
}

func avatarRules(form *listed) []validation.FieldRules {
	return []validation.FieldRules{rule.Field(&form.Avatar, rule.Required, rule.Func(free))}
}

type conditional struct {
	Avatar *web.Upload `json:"avatar"`
	Title  string      `json:"title"`
}

func (f *conditional) Rules(r *web.Request) (validation.Rules, error) {
	return validation.For(f, rule.Field(&f.Title, rule.When(taken(r, f.Avatar), rule.Min(5)))), nil
}

type helped struct {
	Avatar *web.Upload `json:"avatar"`
}

func (f *helped) Rules(r *web.Request) (validation.Rules, error) {
	return f.rules(r)
}

func (f *helped) rules(r *web.Request) (validation.Rules, error) {
	if taken(r, f.Avatar) {
		return validation.Rules{}, errors.New("taken")
	}

	return validation.For(f), nil
}

type beside struct {
	Avatar *web.Upload `json:"avatar"`
	Title  string      `json:"title"`
}

func (f *beside) Rules(r *web.Request) (validation.Rules, error) {
	return validation.For(f, rule.Field(&f.Title, rule.Func(func(ctx context.Context, field validation.Field) error {
		if taken(ctx, f.Avatar) {
			return field.Fail("taken")
		}

		return nil
	}))), nil
}
