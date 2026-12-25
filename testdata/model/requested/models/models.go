// Package models holds the models of package requested that have methods of a form.
package models

import (
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"
)

type (
	Page struct {
		ID    int64  `json:"id"`
		Title string `json:"title"`
	}

	Memo struct {
		ID    int64  `json:"id"`
		Title string `json:"title"`
	}

	// Note has a rule that keeps an ID out.
	Note struct {
		ID    int64  `json:"id"`
		Title string `json:"title"`
	}
)

func (Page) TableName() string { return "posts" }
func (Memo) TableName() string { return "posts" }
func (Note) TableName() string { return "posts" }

func (p *Page) Authorize(*web.Request) error { return nil }

func (p *Page) Rules() validation.Rules {
	return validation.For(p, rule.Field(&p.Title, rule.Required))
}

func (m *Memo) Rules() validation.Rules {
	return validation.For(m, rule.Field(&m.Title, rule.Required))
}

func (n *Note) Rules() validation.Rules {
	return validation.For(n, rule.Field(&n.ID, rule.Prohibited), rule.Field(&n.Title, rule.Required))
}
