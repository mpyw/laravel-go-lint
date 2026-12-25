// Package photoform holds a form whose rules don't look its photo up, and a
// helper that stores one.
package photoform

import (
	"context"

	"go.laravel.com/storage"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"
)

// Photo is a form.
type Photo struct {
	File *web.Upload `json:"avatar"`
}

func (p *Photo) Rules() validation.Rules {
	return validation.For(p, rule.Field(&p.File, rule.Required, rule.File))
}

// Store stores the upload of any form here, none of which looks it up.
func Store(ctx context.Context, file *web.Upload) (string, error) {
	return file.StoreAs(ctx, storage.Use("public"), "photos", file.Name) // want `another upload with the same name overwrites this file`
}
