// Package other holds a variable and forms of another package.
package other

import (
	"errors"

	"go.laravel.com/validation"
	"go.laravel.com/web"
)

// Last is the title that was sent last.
var Last validation.Sometimes[string]

var errTitle = errors.New("the title is missing")

// Asked refuses a request without the title.
type Asked struct {
	Title validation.Sometimes[string] `json:"title"`
}

// Authorize asks for the title.
func (a *Asked) Authorize(*web.Request) error {
	if !(a).Title.Present {
		return errTitle
	}
	return nil
}

// Defaulted gives the title a value of its own.
type Defaulted struct {
	Title validation.Sometimes[string] `json:"title"`
}

// Rules sets the title.
func (d *Defaulted) Rules(*web.Request) (validation.Rules, error) {
	d.Title.Value = "untitled"
	return validation.Rules{}, nil
}

// Page is a generic form.
type Page[T any] struct {
	Item validation.Sometimes[T] `json:"item"`
	Next *Page[T]                `json:"-"`
}

// Rules refuses a request without the item.
func (p *Page[T]) Rules(*web.Request) (validation.Rules, error) {
	if _, ok := p.Item.Get(); !ok {
		return validation.Rules{}, errTitle
	}
	return validation.Rules{}, nil
}

// Inner is in another form.
type Inner struct {
	Title validation.Sometimes[string] `json:"title"`
}

// Outer reads the title of the form in it.
type Outer struct {
	Inner Inner `json:"inner"`
}

// Authorize asks for the title.
func (o *Outer) Authorize(*web.Request) error {
	if !o.Inner.Title.Present {
		return errTitle
	}
	return nil
}

// Helped gives itself to a function that asks.
type Helped struct {
	Title validation.Sometimes[string] `json:"title"`
}

// Authorize asks for the title.
func (h *Helped) Authorize(*web.Request) error { return needsTitle(h) }

func needsTitle(h *Helped) error {
	if !h.Title.Present {
		return errTitle
	}
	return nil
}
