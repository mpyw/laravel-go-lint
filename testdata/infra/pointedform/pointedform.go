// Package pointedform gives a rule to a pointer that doesn't show its field, so
// that the rule may be of any upload here.
package pointedform

import (
	"context"

	"go.laravel.com/storage"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"
)

// Form is validated by the rules of its call.
type Form struct {
	Avatar *web.Upload `json:"avatar"`
}

func rules(form *Form, free func(context.Context, validation.Field) error) []validation.FieldRules {
	avatar := &form.Avatar

	return []validation.FieldRules{rule.Field(avatar, rule.Required, rule.Func(free))}
}

// store stores what the rules of its call let through.
func store(r *web.Request, form *Form) error {
	_, err := form.Avatar.StoreAs(r, storage.Use("public"), "avatars", form.Avatar.Name)

	return err
}
