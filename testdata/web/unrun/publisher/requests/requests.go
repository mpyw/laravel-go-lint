// Package requests has the forms of the program publisher.
package requests

import (
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
)

// StorePost is saved as a draft without its rules, and validated when it is published.
type StorePost struct {
	Title string `json:"title"`
}

// Rules asks for a title.
func (f *StorePost) Rules() validation.Rules {
	return validation.For(f, rule.Field(&f.Title, rule.Required))
}

// StoreNote is validated nowhere.
type StoreNote struct {
	Text string `json:"text"`
}

// Rules asks for a text.
func (f *StoreNote) Rules() validation.Rules {
	return validation.For(f, rule.Field(&f.Text, rule.Required))
}
