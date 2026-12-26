package example1461

import (
	"context"
	"database/sql/driver"
	"net/netip"
	"time"

	"go.laravel.com/date"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"
)

type StoreProduct struct {
	SKU string
}

type Tag struct {
	ID    int64
	Name  string
	Names string
}

// MustAgree is a rule of the validation page's own.
type MustAgree struct{}

func (MustAgree) Validate(context.Context, validation.Field) error { return nil }

func (*MustAgree) Implicit() bool { return true }

// KnownCode is one whose Bail validation doesn't find.
type KnownCode struct{}

func (KnownCode) Validate(context.Context, validation.Field) error { return nil }

func (*KnownCode) Bail() bool { return true }

var (
	pattern string
	_       context.Context
	_       driver.Value
	_       date.Date
	_       time.Time
	_       netip.Addr
	_       model.Model
	_       validation.Rules
	_       rule.Check
	_       *web.Request
)

type Code struct{ Value string }

func (c *Code) UnmarshalText(b []byte) error {
	c.Value = string(b)
	return nil
}

type StorePost struct {
	Code Code
}

func (f *StorePost) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Code, rule.Required),
	)
}

func _(ctx context.Context, r *web.Request) {
r.Validate[StorePost]()
}
