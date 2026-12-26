// Package profileform holds forms that other packages use.
package profileform

import (
	"context"

	"go.laravel.com/storage"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"
)

// Open asks nothing of the upload's name.
type Open struct {
	Avatar *web.Upload `json:"avatar"`
}

func (o *Open) Rules() validation.Rules {
	return validation.For(o, rule.Field(&o.Avatar, rule.Required, rule.Max(1000)))
}

// Free refuses a name that is taken.
type Free struct {
	Avatar *web.Upload `json:"avatar"`
}

func (f *Free) Rules() validation.Rules {
	return validation.For(f, rule.Field(&f.Avatar, rule.Required, FreeName{}))
}

// Loose has no rules of its own.
type Loose struct {
	Avatar *web.Upload `json:"avatar"`
}

// FreeName is a rule of the application.
type FreeName struct{}

func (FreeName) Validate(ctx context.Context, field validation.Field) error {
	file, ok := field.File()
	if !ok {
		return nil
	}
	taken, err := storage.Use("public").Exists(ctx, "avatars/"+file.Name())
	if err != nil {
		return err
	}
	if taken {
		return field.Fail("An avatar with this name exists.")
	}

	return nil
}

// Common are the rules of a form that another package has.
var Common = func(form Free) validation.Rules {
	return validation.For(&form, rule.Field(&form.Avatar, FreeName{}))
}(Free{})

// Current is a form that this package may have checked.
var Current Loose
