package example1525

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

type OrderLine struct{ SKU string }

type StoreOrder struct{ Lines []OrderLine }

func (f *StoreOrder) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Lines, rule.Func(f.distinct)),
	)
}

func (f *StoreOrder) distinct(
	_ context.Context, field validation.Field,
) error {
	seen := map[string]bool{}
	for _, line := range f.Lines {
		if seen[line.SKU] {
			return field.Fail("Two lines have one SKU.")
		}
		seen[line.SKU] = true
	}

	return nil
}
