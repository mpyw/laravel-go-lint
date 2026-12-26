// Package models has the models of the tables that the migrations create.
package models

import (
	"context"

	"go.laravel.com/db"
	"go.laravel.com/model"
)

// Role has a name for its zero value, which leaving the field out may mean.
type Role int

const (
	Member Role = iota
	Admin
)

// Plan has a name for another value alone.
type Plan string

const Pro Plan = "pro"

// Price writes its zero value as another one.
type Price string

func (p Price) Value() (any, error) { return "free:" + string(p), nil }

// Kind has no constants.
type Kind int

type User struct {
	ID int64
	model.Model
	Name      string
	Active    bool
	State     string
	Quota     int
	Rate      float64
	Flagged   bool `db:"flagged"`
	Banned    bool
	Role      Role
	Plan      Plan
	Price     Price
	Kind      Kind
	Note      *string
	Locale    string
	Changed   bool
	Dropped   bool
	Renamed   bool
	Altered   bool
	Legacy    bool
	Redefined bool
	Tagged    bool   `db:",default"`
	Opted     string `db:"opted,default"`
	Untyped   string
}

// Hooked sets fields before the insert.
type Hooked struct {
	ID int64
	model.Model
	Name string
	Open bool
}

func (Hooked) TableName() string { return "teams" }

func (h *Hooked) Creating(context.Context) error {
	h.Open = true

	return nil
}

type Team struct {
	ID int64
	model.Model
	Name   string
	Open   bool
	Public bool
}

// Each of these has a table that something else changes, or that two migrations create.
type Moved struct {
	ID int64
	model.Model
	Name   string
	Active bool
}

type Removed struct {
	ID int64
	model.Model
	Name   string
	Active bool
}

type Doubled struct {
	ID int64
	model.Model
	Name   string
	Active bool
}

type Helped struct {
	ID int64
	model.Model
	Name   string
	Active bool
}

type Swapped struct {
	ID int64
	model.Model
	Name   string
	Active bool
	Late   bool
}

type Indirect struct {
	ID int64
	model.Model
	Name string
}

// Unsettled has a table that isn't known.
type Unsettled struct {
	ID int64
	model.Model
	Active bool
}

// Flag has a name for false.
type Flag bool

const Off Flag = false

// Odd has fields whose columns take no default that counts.
type Odd struct {
	ID     int64
	Name   string
	Signal complex64
	Mode   Flag
}

type Assigned struct {
	ID int64
	model.Model
	Name     string
	Assigned bool
	Held     bool
}

type Morph struct {
	ID int64
	model.Model
	Name string
	Open bool
}

var table = "users"

func (Unsettled) TableName() string { return table }

var _ = db.Raw
